package webhooks

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/webhookrepository"
	"github.com/Anthonysu798/djl-stream/services/activitypub/persistence/followersrepository"
	"github.com/Anthonysu798/djl-stream/services/dispatcher"
)

const (
	// maxQueuedDeliveries bounds the memory a webhook that never answers can
	// take up. Deliveries beyond it are dropped.
	maxQueuedDeliveries = 1000

	// dropReportInterval is the least time between two log lines about
	// dropped deliveries.
	dropReportInterval = time.Minute
)

// Job bundles a single webhook destination + encoded event for a worker.
type Job struct {
	wg        *sync.WaitGroup
	eventType models.EventType
	body      []byte
	webhook   models.Webhook
}

// Service owns the webhook dispatcher: a bounded worker pool that
// fans events out to configured destinations.
//
// Most events also need the current stream status and follower details
// to build their payloads, so those collaborators are dependencies.
type Service struct {
	workerPoolSize int
	queue          chan Job
	workers        sync.WaitGroup

	// sendCtx is canceled when Stop runs out of time, to end the requests
	// that are still open.
	sendCtx     context.Context
	cancelSends context.CancelFunc

	// mu guards the fields below, and closing the queue.
	mu             sync.Mutex
	stopped        bool
	dropped        int
	lastDropReport time.Time

	// getStatus returns the current stream status for inclusion in
	// outbound event payloads. Supplied by main.go (the stream service).
	getStatus func() models.Status

	// followers is consulted by the fediverse-engagement builder to
	// resolve actor IRIs to display data.
	followers followersrepository.FollowersRepository

	// configRepository provides server metadata included in stream-status
	// event payloads.
	configRepository configrepository.ConfigRepository

	// webhookRepository stores configured webhook destinations and is
	// consulted when dispatching events as well as when marking a
	// destination as used after a successful send.
	webhookRepository webhookrepository.WebhookRepository

	// events is the shared dispatcher every event is published to, so
	// in-process consumers (the plugin host today, other subsystems later)
	// receive them without this service knowing who they are.
	events *dispatcher.Dispatcher
}

// Deps lists every collaborator a *Service needs at construction.
type Deps struct {
	GetStatus         func() models.Status
	Followers         followersrepository.FollowersRepository
	ConfigRepository  configrepository.ConfigRepository
	WebhookRepository webhookrepository.WebhookRepository
	Events            *dispatcher.Dispatcher
}

// New constructs an idle webhook Service. Call Start to launch the
// worker pool.
func New(deps Deps) *Service {
	sendCtx, cancelSends := context.WithCancel(context.Background()) //nolint:gosec // Stop cancels it.
	return &Service{
		workerPoolSize:    runtime.GOMAXPROCS(0),
		queue:             make(chan Job, maxQueuedDeliveries),
		sendCtx:           sendCtx,
		cancelSends:       cancelSends,
		getStatus:         deps.GetStatus,
		followers:         deps.Followers,
		configRepository:  deps.ConfigRepository,
		webhookRepository: deps.WebhookRepository,
		events:            deps.Events,
	}
}

// SetGetStatus wires the stream-status callback after construction.
// Exists because the composition root has a small cycle: webhooks
// needs stream.GetStatus, but stream needs *webhooks.Service. main.go
// constructs webhooks first with a nil callback, then fills it in once
// streamSvc exists. Must be called before Start.
func (s *Service) SetGetStatus(fn func() models.Status) {
	s.getStatus = fn
}

// Start launches the worker goroutines that drain the queue.
func (s *Service) Start() {
	for i := 1; i <= s.workerPoolSize; i++ {
		s.workers.Go(func() { s.worker(i) })
	}
}

// Stop refuses new events and waits for the queued ones to be delivered. When
// ctx ends first, the remaining deliveries are dropped.
func (s *Service) Stop(ctx context.Context) {
	s.mu.Lock()
	if !s.stopped {
		s.stopped = true
		close(s.queue)
	}
	s.mu.Unlock()

	defer context.AfterFunc(ctx, s.cancelSends)()
	s.workers.Wait()
	s.reportDropped(0)
}

// addToQueue hands a delivery to the workers. It never blocks: chat calls it
// while handling a message, so a full queue drops the delivery instead.
func (s *Service) addToQueue(job Job) {
	if !s.tryQueue(job) {
		s.drop(job)
		return
	}
	log.Tracef("Queued Event %s for Webhook %s", job.eventType, job.webhook.URL)
}

func (s *Service) tryQueue(job Job) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stopped {
		return false
	}
	select {
	case s.queue <- job:
		return true
	default:
		return false
	}
}

func (s *Service) drop(job Job) {
	s.mu.Lock()
	s.dropped++
	s.mu.Unlock()

	s.reportDropped(dropReportInterval)
	if job.wg != nil {
		job.wg.Done()
	}
}

// reportDropped logs how many deliveries were dropped since the last report,
// unless that report is more recent than minInterval.
func (s *Service) reportDropped(minInterval time.Duration) {
	s.mu.Lock()
	dropped := s.dropped
	if dropped == 0 || time.Since(s.lastDropReport) < minInterval {
		s.mu.Unlock()
		return
	}
	s.dropped = 0
	s.lastDropReport = time.Now()
	s.mu.Unlock()

	log.Errorf("Dropped %d webhook deliveries because earlier ones are still waiting for an answer. Check that every webhook address responds.", dropped)
}

func (s *Service) worker(workerID int) {
	log.Debugf("Started Webhook worker %d", workerID)

	for job := range s.queue {
		if s.sendCtx.Err() != nil {
			s.drop(job)
			continue
		}

		log.Debugf("Event %s sent to Webhook %s using worker %d", job.eventType, job.webhook.URL, workerID)

		if err := s.sendWebhook(job); err != nil {
			log.Errorf("Event: %s failed to send to webhook: %s Error: %s", job.eventType, job.webhook.URL, err)
		}
		log.Tracef("Done with Event %s to Webhook %s using worker %d", job.eventType, job.webhook.URL, workerID)
		s.reportDropped(dropReportInterval)
		if job.wg != nil {
			job.wg.Done()
		}
	}
}

func (s *Service) sendWebhook(job Job) error {
	req, err := http.NewRequestWithContext(s.sendCtx, http.MethodPost, job.webhook.URL, bytes.NewReader(job.body))
	if err != nil {
		return err
	}
	signature, err := s.generateSignature(job.body, job)
	if err != nil {
		return err
	}

	req.Header.Set("djl-stream-signature", signature)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("the address answered with status %s", resp.Status)
	}

	if err := s.webhookRepository.SetWebhookAsUsed(job.webhook); err != nil {
		log.Warnln(err)
	}

	return nil
}
