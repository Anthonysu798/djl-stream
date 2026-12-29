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
	wall := time.Unix(1_800_000_000, 0)
	expect := func(by, wantNow, wantCleaned time.Duration) {
		t.Helper()
		wall = wall.Add(by)
		if now, cleanedAt, err := r.Advance(by, wall); err != nil || now != wantNow || cleanedAt != wantCleaned {
			t.Errorf("after %v it is %v, cleaned at %v, and not %v and %v, %v", by, now, cleanedAt, wantNow, wantCleaned, err)
		}
	}
	expect(time.Minute, time.Minute, -1)
	if err := r.SetCleaned(); err != nil {
		t.Fatal(err)
	}
	expect(90*time.Second, 150*time.Second, time.Minute)
	expect(-time.Hour, 150*time.Second, time.Minute)

	// Not more than went by, and a clock that is set back costs one look.
	for _, look := range []struct{ by, wentBy, want time.Duration }{
		{time.Minute, 30 * time.Second, 30 * time.Second},
		{time.Minute, time.Hour, time.Minute},
		{time.Minute, 1000 * time.Hour, time.Minute},
		{time.Minute, -999 * time.Hour, 0},
		{time.Minute, time.Minute, time.Minute},
		// Rounding is no loss.
		{time.Minute, 61 * time.Second, time.Minute},
		{time.Minute, 59 * time.Second, time.Minute},
	} {
		before, _, _ := r.Advance(0, wall)
		wall = wall.Add(look.wentBy)
		if now, _, err := r.Advance(look.by, wall); err != nil || now-before != look.want {
			t.Errorf("%+v added %v, %v", look, now-before, err)
		}
	}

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
	expect(time.Second, 141*time.Second, 140*time.Second)
	expect(time.Second, 142*time.Second, 140*time.Second)
}

func TestAClockThatIsTooFarAheadIsSetBack(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ds.DB.SetMaxOpenConns(1)
	r := New(ds)
	for _, change := range []string{
		"UPDATE site_clock SET seconds = 9000, cleaned_at = 50",
		"INSERT INTO users (id, display_name, display_color, used_at) VALUES ('a', 'a', 1, 70), ('b', 'b', 1, 9000)",
		`INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash, confirm_since, confirm_by, confirm_waited) VALUES
			('a', 'a', 'a', 'a', 'a', 'a', '', 70, 100, 0), ('b', 'b', 'b', 'b', 'b', 'b', '', 9000, 9030, 5), ('c', 'c', 'c', 'c', 'c', 'c', '', 9000, 9000, 8900)`,
	} {
		if _, err := ds.DB.Exec(change); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.SetBack(80 * time.Second); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := ds.DB.QueryRow(`SELECT (SELECT seconds FROM site_clock) || ' ' || (SELECT group_concat(used_at) FROM users) || ' ' ||
		(SELECT group_concat(COALESCE(confirm_since, '-') || '/' || COALESCE(confirm_by, '-') || '/' || confirm_waited) FROM accounts)`).Scan(&got); err != nil || got != "80 70,80 70/100/0,80/110/5,-/-/0" {
		t.Errorf("after that it is %s, %v", got, err)
	}
	// Later than now it does nothing.
	if err := r.SetBack(time.Hour); err != nil {
		t.Fatal(err)
	}
	if now, _, err := r.Advance(0, time.Now()); err != nil || now != 80*time.Second {
		t.Errorf("it is %v, %v", now, err)
	}
}
