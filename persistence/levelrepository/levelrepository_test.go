package levelrepository

import (
	"fmt"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// Somebody can follow thousands of channels, and the copy of their data must not
// keep the only connection to the database from everybody else for long.
func TestGainsLookUpOneChannelEach(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ds.DB.SetMaxOpenConns(1)
	const channels = 5000
	for _, query := range []string{
		"INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash, created_at) SELECT 'a' || value, 'u' || value, 'name' || value, 'name' || value, value || '@example.org', value || '@example.org', '-', '2026-01-01' FROM generate",
		"INSERT INTO channels (id, account_id, stream_key, stream_key_hash, created_at) SELECT 'c' || value, 'a' || value, 'k' || value, 'h' || value, '2026-01-01' FROM generate",
		"INSERT INTO account_xp_days (account_id, day, source, xp) SELECT 'a1', '', 'follow:c' || value, 10 FROM generate",
	} {
		numbers := fmt.Sprintf("WITH RECURSIVE generate(value) AS (SELECT 1 UNION ALL SELECT value + 1 FROM generate WHERE value < %d) ", channels)
		if _, err := ds.DB.Exec(numbers + query); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ds.DB.Exec("UPDATE accounts SET suspended_at = '2026-01-01' WHERE id = 'a2'"); err != nil {
		t.Fatal(err)
	}

	began := time.Now()
	gains, err := New(ds).Gains("a1")
	if err != nil || len(gains) != channels {
		t.Fatalf("%d gains, %v", len(gains), err)
	}
	// Going through all channels for each of them took over a second.
	if took := time.Since(began); took > 500*time.Millisecond {
		t.Errorf("it took %v", took)
	}
	names := map[string]int{}
	for _, gain := range gains {
		if gain.Source != "follow" {
			t.Fatalf("the source is %q", gain.Source)
		}
		names[gain.Channel]++
	}
	if names["name1"] != 1 || names["name2"] != 0 || names[""] != 1 {
		t.Errorf("name1 is there %d times, the suspended one %d, and %d have no name", names["name1"], names["name2"], names[""])
	}
}
