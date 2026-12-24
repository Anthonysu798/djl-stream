package chatmessagerepository

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// The pool holds one connection. A failed call that keeps its transaction open
// would block every later use of the database.
func TestFailedVisibilityChangeLeavesDatabaseUsable(t *testing.T) {
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	if _, err := ds.DB.Exec(`DROP TABLE messages`); err != nil {
		t.Fatal(err)
	}

	if err := New(ds).SetMessageVisibilityForMessageIDs([]string{"id"}, false); err == nil {
		t.Fatal("the call reported success without a messages table")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := ds.DB.PingContext(ctx); err != nil {
		t.Fatal("the database is unusable after the failed call:", err)
	}
}
