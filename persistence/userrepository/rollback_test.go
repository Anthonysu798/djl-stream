package userrepository

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// The pool holds one connection. A failed call that keeps its transaction open
// would block every later use of the database.
func TestFailedCallsLeaveDatabaseUsable(t *testing.T) {
	tests := map[string]func(r UserRepository) error{
		"InsertExternalAPIUser": func(r UserRepository) error {
			return r.InsertExternalAPIUser("token", "name", 0, nil)
		},
		"DeleteExternalAPIUser": func(r UserRepository) error { return r.DeleteExternalAPIUser("token") },
		"SetExternalAPIUserAccessTokenAsUsed": func(r UserRepository) error {
			return r.SetExternalAPIUserAccessTokenAsUsed("token")
		},
		"CreateAnonymousUser": func(r UserRepository) error {
			_, _, err := r.CreateAnonymousUser("name")
			return err
		},
	}

	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = ds.DB.Close() })
			if _, err := ds.DB.Exec(`ALTER TABLE users RENAME TO users_away`); err != nil {
				t.Fatal(err)
			}

			if err := call(New(ds)); err == nil {
				t.Fatal("the call reported success without a users table")
			}

			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := ds.DB.PingContext(ctx); err != nil {
				t.Fatal("the database is unusable after the failed call:", err)
			}
		})
	}
}
