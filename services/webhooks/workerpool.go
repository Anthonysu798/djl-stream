package webhooks

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/webhookrepository"
	"github.com/Anthonysu798/djl-stream/services/activitypub/persistence/followersrepository"
	"github.com/Anthonysu798/djl-stream/services/dispatcher"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// maxQueuedPerWebhook bounds how many deliveries wait for a webhook that
	// doesn't answer. Further ones are dropped.
	maxQueuedPerWebhook = 1000

	// maxQueuedDeliveries bounds how many wait for all webhooks together.
	maxQueuedDeliveries = 10_000

	// dropReportInterval is the least time between two log lines about
	// dropped deliveries.
	dropReportInterval = time.Minute
)

var errWebhookDeleted = errors.New("the webhook was deleted")

// Job bundles a single webhook destination + encoded event for a worker.
type Job struct {
	wg        *sync.WaitGroup
	eventType models.EventType
	body      []byte
	webhook   models.Webhook
}

func (j Job) done() {
	if j.wg != nil {
		j.wg.Done()
	}
}

// Service owns the webhook dispatcher: it fans events out to configured
// destinations. Each destination has its own bounded queue and one worker, so
// it gets its events in order and can't hold up the others.
//
// Most events also need the current stream status and follower details
// to build their payloads, so those collaborators are dependencies.
type Service struct {
	workers sync.WaitGroup

	// sendCtx is canceled when Stop runs out of time, to end the requests
	// that are still open.
	sendCtx     context.Context
	cancelSends context.CancelFunc

	// mu guards the fields below.
	mu      sync.Mutex
	started bool
	stopped bool

	// queues holds the waiting deliveries by webhook ID. A webhook has an entry
	// for as long as its worker runs. queued counts them all.
	queues map[int][]Job
	queued int

	// dropped counts the deliveries that found their queue full since
	// lastDropReport, unsent those that Stop had no time for.
	dropped        int
	lastDropReport time.Time
	unsent         int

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

// New constructs an idle webhook Service. Call Start to begin delivering.
func New(deps Deps) *Service {
	sendCtx, cancelSends := context.WithCancel(context.Background()) //nolint:gosec // Stop cancels it.
	return &Service{
		queues:            make(map[int][]Job),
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

// Start begins delivering, first the events that were sent before it.
func (s *Service) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.started = true
	for webhookID := range s.queues {
		s.startWorker(webhookID)
	}
}

// Stop refuses new events and waits for the queued ones to be delivered. When
// ctx ends first, the remaining deliveries are dropped.
func (s *Service) Stop(ctx context.Context) {
	s.mu.Lock()
	s.stopped = true
	s.mu.Unlock()

	defer context.AfterFunc(ctx, s.cancelSends)()
	s.workers.Wait()
	s.reportDropped(0)

	s.mu.Lock()
	unsent := s.unsent
	s.unsent = 0
	s.mu.Unlock()
	if unsent > 0 {
		log.Warnf("%d webhook deliveries were still waiting when the server stopped and were not sent.", unsent)
	}
}

// addToQueue hands a delivery to the worker of its webhook, and starts that
// worker if none is running. It never blocks: chat calls it while handling a
// message, so a full queue drops the delivery instead.
func (s *Service) addToQueue(job Job) {
	s.mu.Lock()
	jobs, running := s.queues[job.webhook.ID]
	// An address with nothing waiting always has room, however many
	// deliveries wait for others.
	isFull := len(jobs) >= maxQueuedPerWebhook || (len(jobs) > 0 && s.queued >= maxQueuedDeliveries)
	accepted := !s.stopped && !isFull
	switch {
	case accepted:
		s.queues[job.webhook.ID] = append(jobs, job)
		s.queued++
		if s.started && !running {
			s.startWorker(job.webhook.ID)
		}
	case !s.stopped:
		s.dropped++
	}
	s.mu.Unlock()

	if !accepted {
		s.reportDropped(dropReportInterval)
		job.done()
		return
	}
	log.Tracef("Queued Event %s for Webhook %s", job.eventType, job.webhook.URL)
}

func (s *Service) startWorker(webhookID int) {
	s.workers.Go(func() { s.worker(webhookID) })
}

// reportDropped logs how many deliveries found their queue full since the last
// report, unless that report is more recent than minInterval.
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

// worker delivers the events of one webhook in order, and ends when none is
// left.
func (s *Service) worker(webhookID int) {
	log.Debugf("Started worker for Webhook %d", webhookID)

	for {
		job, ok := s.nextJob(webhookID)
		if !ok {
			return
		}

		err := s.sendWebhook(job)
		switch {
		case errors.Is(err, errWebhookDeleted):
			log.Debugf("Webhook %s was deleted. Discarded %d deliveries for it.", job.webhook.URL, 1+s.discardQueue(webhookID))
		case err != nil:
			log.Errorf("Event: %s failed to send to webhook: %s Error: %s", job.eventType, job.webhook.URL, err)
		}
		log.Tracef("Done with Event %s to Webhook %s", job.eventType, job.webhook.URL)
		s.reportDropped(dropReportInterval)
		job.done()

		if s.sendCtx.Err() != nil {
			unsent := s.discardQueue(webhookID)
			s.mu.Lock()
			s.unsent += unsent
			s.mu.Unlock()
		}
	}
}

// nextJob takes the next delivery of a webhook from its queue. An empty queue is
// removed, which tells addToQueue that the worker has ended.
func (s *Service) nextJob(webhookID int) (Job, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	jobs := s.queues[webhookID]
	if len(jobs) == 0 {
		delete(s.queues, webhookID)
		return Job{}, false
	}
	job := jobs[0]
	jobs[0] = Job{} // Release the event while the rest of the queue lives on.
	s.queues[webhookID] = jobs[1:]
	s.queued--
	return job, true
}

// discardQueue empties the queue of a webhook and returns how many deliveries
// it held.
func (s *Service) discardQueue(webhookID int) int {
	s.mu.Lock()
	jobs := s.queues[webhookID]
	s.queues[webhookID] = nil
	s.queued -= len(jobs)
	s.mu.Unlock()

	for _, job := range jobs {
		job.done()
	}
	return len(jobs)
}

func (s *Service) sendWebhook(job Job) error {
	req, err := http.NewRequestWithContext(s.sendCtx, http.MethodPost, job.webhook.URL, bytes.NewReader(job.body))
	if err != nil {
		return err
	}
	signature, err := s.generateSignature(job.body, job)
	if errors.Is(err, sql.ErrNoRows) {
		return errWebhookDeleted
	}
	if err != nil {
		return err
	}

	req.Header.Set("djl-stream-signature", signature)
	req.Header.Set("Content-Type", "application/json")

	client := utils.GetOperatorHTTPClient(30 * time.Second)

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
