package siteclockrepository

import (
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/services/datastore"
)

func TestTheClockOnlyGoesOn(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Each connection to a database in memory gets one of its own.
	ds.DB.SetMaxOpenConns(1)
	r := New(ds)
	expect := func(by, wantNow, wantCleaned time.Duration) {
		t.Helper()
		if now, cleanedAt, err := r.Advance(by); err != nil || now != wantNow || cleanedAt != wantCleaned {
			t.Errorf("after %v it is %v, cleaned at %v, and not %v and %v, %v", by, now, cleanedAt, wantNow, wantCleaned, err)
		}
	}
	expect(time.Minute, time.Minute, -1)
	if err := r.SetCleaned(); err != nil {
		t.Fatal(err)
	}
	expect(90*time.Second, 150*time.Second, time.Minute)
	expect(-time.Hour, 150*time.Second, time.Minute)

	// Without the row it goes on from the latest time that is known.
	for _, change := range []string{
		"INSERT INTO users (id, display_name, display_color, used_at) VALUES ('a', 'a', 1, 100), ('b', 'b', 1, NULL)",
		"INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash, confirm_since, confirm_by) VALUES ('a', 'c', 'c', 'c', 'c', 'c', '', 140, 9999)",
		"DELETE FROM site_clock",
	} {
		if _, err := ds.DB.Exec(change); err != nil {
			t.Fatal(err)
		}
	}
	expect(time.Second, 141*time.Second, -1)
	expect(time.Second, 142*time.Second, -1)
}
