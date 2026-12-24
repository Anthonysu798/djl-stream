package webhooks

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/webhookrepository"
)

// fakeWebhookRepository sends every event to one address and counts how often
// that webhook was marked as used.
type fakeWebhookRepository struct {
	webhookrepository.WebhookRepository
	url  string
	used atomic.Int32
}

func (r *fakeWebhookRepository) GetWebhooksForEvent(models.EventType) []models.Webhook {
	return []models.Webhook{{ID: 1, URL: r.url}}
}

func (r *fakeWebhookRepository) SetWebhookAsUsed(models.Webhook) error {
	r.used.Add(1)
	return nil
}

func (r *fakeWebhookRepository) GetWebhookSecretByID(int) (string, error) { return "secret", nil }

func newTestService(url string, workers int) (*Service, *fakeWebhookRepository) {
	repository := &fakeWebhookRepository{url: url}
	svc := New(Deps{WebhookRepository: repository})
	svc.workerPoolSize = workers
	return svc, repository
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

	requests := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		requests <- struct{}{}
		// Reading the request lets the server notice when it is canceled.
		_, _ = r.Body.Read(make([]byte, 1024))
		<-r.Context().Done()
	}))
	defer server.Close()

	svc, _ := newTestService(server.URL, 1)
	svc.Start()

	svc.SendEventToWebhooks(numberedEvent(0))
	<-requests // The only worker is waiting for an answer from here on.

	const tooMany = 5
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		for i := range maxQueuedDeliveries + tooMany {
			svc.SendEventToWebhooks(numberedEvent(i))
		}
	}()
	select {
	case <-sent:
	case <-time.After(20 * time.Second):
		t.Fatal("sending events is blocked by a webhook that does not answer")
	}

	if queued := len(svc.queue); queued != maxQueuedDeliveries {
		t.Errorf("queued deliveries = %d, want %d", queued, maxQueuedDeliveries)
	}
	if messages := droppedMessages(hook); len(messages) != 1 {
		t.Errorf("%d dropped deliveries were logged with %d lines, want 1: %v", tooMany, len(messages), messages)
	}

	// Out of time: the open request ends and the queue is given up.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc.Stop(ctx)

	messages := droppedMessages(hook)
	if want := "Dropped 1004 webhook deliveries"; len(messages) != 2 || !strings.HasPrefix(messages[1], want) {
		t.Errorf("log after stopping = %q, want a second line starting with %q", messages, want)
	}
}

func TestDroppedDeliveriesAreLoggedOncePerInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hook := logtest.NewGlobal()
		defer log.StandardLogger().ReplaceHooks(make(log.LevelHooks))

		// Never started, so nothing leaves the queue.
		svc, _ := newTestService("http://webhook.test", 1)
		for i := range maxQueuedDeliveries + 100 {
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

	// Events can be sent before the workers start. One worker makes the order
	// of the queue visible.
	svc, repository := newTestService(server.URL, 1)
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

			svc, repository := newTestService(server.URL, 1)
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
