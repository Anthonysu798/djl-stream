package webhooks

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/webhookrepository"
)

// fakeWebhookRepository sends every event to all of its addresses and counts how
// often a webhook was marked as used.
type fakeWebhookRepository struct {
	webhookrepository.WebhookRepository
	urls    []string
	used    atomic.Int32
	deleted atomic.Bool
}

func (r *fakeWebhookRepository) GetWebhooksForEvent(models.EventType) []models.Webhook {
	var webhooks []models.Webhook
	for i, url := range r.urls {
		webhooks = append(webhooks, models.Webhook{ID: i + 1, URL: url})
	}
	return webhooks
}

func (r *fakeWebhookRepository) SetWebhookAsUsed(models.Webhook) error {
	r.used.Add(1)
	return nil
}

func (r *fakeWebhookRepository) GetWebhookSecretByID(int) (string, error) {
	if r.deleted.Load() {
		return "", sql.ErrNoRows
	}
	return "secret", nil
}

func newTestService(urls ...string) (*Service, *fakeWebhookRepository) {
	repository := &fakeWebhookRepository{urls: urls}
	return New(Deps{WebhookRepository: repository}), repository
}

// newDeadServer accepts requests, announces them and never answers.
func newDeadServer(t *testing.T) (url string, requests chan struct{}) {
	t.Helper()
	requests = make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		// Reading the request lets the server notice when it is canceled.
		_, _ = io.Copy(io.Discard, r.Body)
		requests <- struct{}{}
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	return server.URL, requests
}

// stopNow stops the service without giving it any time.
func stopNow(svc *Service) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc.Stop(ctx)
}

// waitingFor returns how many deliveries wait for a webhook, and whether it has
// a worker.
func (s *Service) waitingFor(webhookID int) (waiting int, hasWorker bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	jobs, ok := s.queues[webhookID]
	return len(jobs), ok
}

func droppedMessages(hook *logtest.Hook) []string {
	var messages []string
	for _, entry := range hook.AllEntries() {
		if strings.HasPrefix(entry.Message, "Dropped") {
			messages = append(messages, entry.Message)
		}
	}
	return messages
}

func numberedEvent(number int) WebhookEvent {
	return WebhookEvent{Type: models.MessageSent, EventData: number}
}

// Chat sends its events while it handles a message, so an address that never
// answers must not hold up the sender.
func TestSendNeverBlocksOnUnresponsiveWebhook(t *testing.T) {
	hook := logtest.NewGlobal()
	defer log.StandardLogger().ReplaceHooks(make(log.LevelHooks))

	deadURL, requests := newDeadServer(t)
	svc, _ := newTestService(deadURL)
	svc.Start()

	svc.SendEventToWebhooks(numberedEvent(0))
	<-requests // The worker is waiting for an answer from here on.

	const tooMany = 5
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		for i := range maxQueuedPerWebhook + tooMany {
			svc.SendEventToWebhooks(numberedEvent(i))
		}
	}()
	select {
	case <-sent:
	case <-time.After(20 * time.Second):
		t.Fatal("sending events is blocked by a webhook that does not answer")
	}

	if waiting, _ := svc.waitingFor(1); waiting != maxQueuedPerWebhook {
		t.Errorf("waiting deliveries = %d, want %d", waiting, maxQueuedPerWebhook)
	}
	if messages := droppedMessages(hook); len(messages) != 1 {
		t.Errorf("%d dropped deliveries were logged with %d lines, want 1: %v", tooMany, len(messages), messages)
	}

	// Out of time: the open request ends and the queue is given up. Only the
	// deliveries that found it full are blamed on the address.
	stopNow(svc)

	messages := droppedMessages(hook)
	if want := "Dropped 4 webhook deliveries"; len(messages) != 2 || !strings.HasPrefix(messages[1], want) {
		t.Errorf("log after stopping = %q, want a second line starting with %q", messages, want)
	}
	if last, want := hook.LastEntry().Message, "1000 webhook deliveries were still waiting when the server stopped"; !strings.HasPrefix(last, want) {
		t.Errorf("last line = %q, want it to start with %q", last, want)
	}

	svc.SendEventToWebhooks(numberedEvent(0))
	if messages := droppedMessages(hook); len(messages) != 2 {
		t.Errorf("an event after stopping was blamed on the address: %q", messages)
	}
}

func TestDeadWebhookDoesNotAffectHealthyOne(t *testing.T) {
	const count = maxQueuedPerWebhook + 100

	received := make(chan int, count)
	healthy := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var event struct {
			EventData int `json:"eventData"`
		}
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			t.Error(err)
		}
		received <- event.EventData
	}))
	defer healthy.Close()

	deadURL, requests := newDeadServer(t)
	svc, _ := newTestService(deadURL, healthy.URL)
	svc.Start()
	defer stopNow(svc)

	// More events than wait for the dead address, one at a time so that the
	// healthy one keeps up.
	for i := range count {
		svc.SendEventToWebhooks(numberedEvent(i))
		select {
		case number := <-received:
			if number != i {
				t.Fatalf("event %d arrived in the place of event %d", number, i)
			}
		case <-time.After(20 * time.Second):
			t.Fatalf("event %d did not arrive while another address is dead", i)
		}
	}
	<-requests
}

func TestAllQueuesTogetherAreBounded(t *testing.T) {
	// Never started, so nothing leaves the queues.
	webhooks := maxQueuedDeliveries/maxQueuedPerWebhook + 2
	svc, _ := newTestService(make([]string, webhooks)...)
	for i := range maxQueuedPerWebhook {
		svc.SendEventToWebhooks(numberedEvent(i))
	}
	if svc.queued != maxQueuedDeliveries {
		t.Errorf("waiting deliveries = %d, want %d", svc.queued, maxQueuedDeliveries)
	}

	// An address that keeps up still gets its events.
	svc.addToQueue(Job{webhook: models.Webhook{ID: webhooks + 1}})
	if waiting, _ := svc.waitingFor(webhooks + 1); waiting != 1 {
		t.Error("an address with an empty queue was refused because the others are full")
	}
}

func TestWorkerEndsWhenIdleAndStartsAgain(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	svc, repository := newTestService(server.URL)
	svc.Start()

	for i := range 3 {
		svc.SendEventToWebhooks(numberedEvent(i))
		svc.workers.Wait()
		if _, hasWorker := svc.waitingFor(1); hasWorker {
			t.Error("a webhook without events still has a worker")
		}
	}
	if used := repository.used.Load(); used != 3 {
		t.Errorf("delivered %d events, want 3", used)
	}
}

func TestDeletedWebhookLosesItsQueue(t *testing.T) {
	hook := logtest.NewGlobal()
	defer log.StandardLogger().ReplaceHooks(make(log.LevelHooks))

	svc, repository := newTestService("http://webhook.test")
	var wg sync.WaitGroup
	for i := range 50 {
		svc.sendEventToWebhooks(numberedEvent(i), &wg)
	}
	repository.deleted.Store(true)
	svc.Start()
	wg.Wait()
	svc.Stop(context.Background())

	if len(svc.queues) != 0 || svc.queued != 0 {
		t.Errorf("%d queues with %d deliveries are left", len(svc.queues), svc.queued)
	}
	if entries := hook.AllEntries(); len(entries) != 0 {
		t.Errorf("deleting a webhook logged %d lines, the first is %q", len(entries), entries[0].Message)
	}
}

func TestDroppedDeliveriesAreLoggedOncePerInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hook := logtest.NewGlobal()
		defer log.StandardLogger().ReplaceHooks(make(log.LevelHooks))

		// Never started, so nothing leaves the queue.
		svc, _ := newTestService("http://webhook.test")
		for i := range maxQueuedPerWebhook + 100 {
			svc.SendEventToWebhooks(numberedEvent(i))
		}
		if messages := droppedMessages(hook); len(messages) != 1 {
			t.Fatalf("logged %q, want one line", messages)
		}

		time.Sleep(dropReportInterval)
		svc.SendEventToWebhooks(numberedEvent(0))

		messages := droppedMessages(hook)
		if want := "Dropped 100 webhook deliveries"; len(messages) != 2 || !strings.HasPrefix(messages[1], want) {
			t.Errorf("logged %q, want a second line starting with %q", messages, want)
		}
	})
}

func TestStopDeliversQueuedEventsInOrder(t *testing.T) {
	const count = 20
	var received []int
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var event struct {
			EventData int `json:"eventData"`
		}
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			t.Error(err)
		}
		received = append(received, event.EventData)
	}))
	defer server.Close()

	// Events can be sent before Start.
	svc, repository := newTestService(server.URL)
	for i := range count {
		svc.SendEventToWebhooks(numberedEvent(i))
	}
	svc.Start()
	svc.Stop(context.Background())

	if len(received) != count {
		t.Fatalf("received %d events, want %d", len(received), count)
	}
	for i, number := range received {
		if number != i {
			t.Fatalf("events arrived in the order %v", received)
		}
	}
	if used := repository.used.Load(); used != count {
		t.Errorf("marked as used %d times, want %d", used, count)
	}

	// Sending after Stop is harmless.
	svc.SendEventToWebhooks(numberedEvent(0))
}

func TestErrorStatusIsNotADelivery(t *testing.T) {
	for status, wantDelivered := range map[int]bool{
		http.StatusOK:                  true,
		http.StatusNoContent:           true,
		http.StatusNotModified:         false,
		http.StatusNotFound:            false,
		http.StatusInternalServerError: false,
	} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
			}))
			defer server.Close()

			svc, repository := newTestService(server.URL)
			err := svc.sendWebhook(Job{body: []byte("{}"), webhook: models.Webhook{ID: 1, URL: server.URL}})

			if delivered := err == nil; delivered != wantDelivered {
				t.Errorf("error = %v, want delivered = %t", err, wantDelivered)
			}
			if used := repository.used.Load() == 1; used != wantDelivered {
				t.Errorf("marked as used = %t, want %t", used, wantDelivered)
			}
		})
	}
}
