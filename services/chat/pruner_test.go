package chat

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// The pool holds one connection. A failed prune that keeps its transaction open
// would block every later use of the database.
func TestFailedPruneLeavesDatabaseUsable(t *testing.T) {
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	if _, err := ds.DB.Exec(`DROP TABLE messages`); err != nil {
		t.Fatal(err)
	}

	New(Deps{Datastore: ds}).runPruner()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := ds.DB.PingContext(ctx); err != nil {
		t.Fatal("the database is unusable after a failed prune:", err)
	}
}
