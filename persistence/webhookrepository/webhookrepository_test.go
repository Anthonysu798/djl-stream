package webhookrepository

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// The pool holds one connection. A failed call that keeps its transaction open
// would block every later use of the database.
func TestFailedCallsLeaveDatabaseUsable(t *testing.T) {
	tests := map[string]func(r WebhookRepository) error{
		"InsertWebhook": func(r WebhookRepository) error {
			_, err := r.InsertWebhook("https://example.com", []models.EventType{models.MessageSent}, "secret")
			return err
		},
		"DeleteWebhook":    func(r WebhookRepository) error { return r.DeleteWebhook(1) },
		"SetWebhookAsUsed": func(r WebhookRepository) error { return r.SetWebhookAsUsed(models.Webhook{ID: 1}) },
	}

	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = ds.DB.Close() })
			if _, err := ds.DB.Exec(`DROP TABLE webhooks`); err != nil {
				t.Fatal(err)
			}

			if err := call(New(ds)); err == nil {
				t.Fatal("the call reported success without a webhooks table")
			}

			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := ds.DB.PingContext(ctx); err != nil {
				t.Fatal("the database is unusable after the failed call:", err)
			}
		})
	}
}

func TestGetWebhooksForEventSurvivesDatabaseError(t *testing.T) {
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	if _, err := ds.DB.Exec(`DROP TABLE webhooks`); err != nil {
		t.Fatal(err)
	}

	if webhooks := New(ds).GetWebhooksForEvent(models.MessageSent); len(webhooks) != 0 {
		t.Errorf("got %d webhooks, want none", len(webhooks))
	}
}
