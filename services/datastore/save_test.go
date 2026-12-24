package datastore

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
)

// newDiskDatastore opens a datastore the way the server does: on disk, with a
// single connection in the pool.
func newDiskDatastore(t *testing.T) *Datastore {
	t.Helper()
	ds, err := SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	return ds
}

func TestFailedSaveLeavesDatabaseUsable(t *testing.T) {
	tests := map[string][]string{
		"statement cannot be prepared": {
			`ALTER TABLE datastore RENAME TO datastore_away`,
		},
		"statement fails": {
			`CREATE TRIGGER reject BEFORE INSERT ON datastore BEGIN SELECT RAISE(ABORT, 'rejected'); END`,
		},
		"commit fails": {
			`PRAGMA foreign_keys = ON`,
			`CREATE TABLE parent (id INTEGER PRIMARY KEY)`,
			`CREATE TABLE child (id INTEGER REFERENCES parent (id) DEFERRABLE INITIALLY DEFERRED)`,
			`CREATE TRIGGER reject AFTER INSERT ON datastore BEGIN INSERT INTO child VALUES (1); END`,
		},
	}

	for name, statements := range tests {
		t.Run(name, func(t *testing.T) {
			ds := newDiskDatastore(t)
			for _, statement := range statements {
				if _, err := ds.DB.Exec(statement); err != nil {
					t.Fatal(err)
				}
			}

			if err := ds.Save(models.ConfigEntry{Key: "key", Value: "value"}); err == nil {
				t.Fatal("Save reported success")
			}

			// The deadline only ends the test when the connection was never
			// given back.
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if _, err := ds.DB.ExecContext(ctx, `DROP TRIGGER IF EXISTS reject`); err != nil {
				t.Fatal("the database is unusable after a failed Save:", err)
			}
			if _, err := ds.GetCachedValue("key"); err == nil {
				t.Error("the value that failed to save was cached")
			}
		})
	}
}
