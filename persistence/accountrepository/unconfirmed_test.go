package accountrepository

import (
	"testing"
	"time"
)

// A table that refers to accounts, and that nobody thought of, could lose what it is
// about, or keep an account that cannot be deleted. Whoever adds one decides whether
// its rows are a reason to keep an unconfirmed account, in GetAccountsToDelete, or go
// with it, in Repository.Delete, and writes that down here.
func TestEveryTableWithAccountsIsKnownToTheCleanup(t *testing.T) {
	const keeps, goes = "keeps the account", "goes with the account"
	known := map[string]string{
		"account_codes.account_id":           goes,
		"account_levels.account_id":          goes,
		"account_records.account_id":         keeps,
		"account_sessions.account_id":        goes,
		"account_xp_days.account_id":         goes,
		"announcement_recipients.account_id": goes,
		"channel_bans.account_id":            goes,
		"channel_bans.created_by":            goes,
		"channel_follows.account_id":         goes,
		"channel_moderators.account_id":      keeps,
		"channel_reports.account_id":         keeps,
		"channel_reports.reporter_id":        keeps,
		"channels.account_id":                goes,
		"copyright_notices.account_id":       keeps,
	}
	r := newRepository(t)
	rows, err := r.datastore.DB.Query(`SELECT tables.name || '.' || columns.name FROM sqlite_master AS tables, pragma_table_info(tables.name) AS columns
		WHERE tables.type = 'table' AND (columns.name LIKE '%account%' OR columns.name IN ('reporter_id', 'created_by') OR columns.name IN
			(SELECT "from" FROM pragma_foreign_key_list(tables.name) WHERE "table" = 'accounts'))`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			t.Fatal(err)
		}
		if known[column] == "" {
			t.Errorf("%s is new. Does it keep an unconfirmed account, or go with it? See GetAccountsToDelete in db/cleanup.sql", column)
		}
		delete(known, column)
	}
	if rows.Err() != nil || len(known) != 0 {
		t.Errorf("these are not there anymore: %v, %v", known, rows.Err())
	}
}

func TestRetiredUsersGoAfterTheirMessages(t *testing.T) {
	r := newRepository(t)
	alice, bob, carol := create(t, r, "alice"), create(t, r, "bob"), create(t, r, "carol")
	now := time.Now().UTC()
	r.mustExec(t, "INSERT INTO messages (id, user_id, body, eventType, timestamp) VALUES ('m', ?, 'hello', 'CHAT', ?)", bob.UserID, now)
	if err := r.Suspend(carol, "spam"); err != nil {
		t.Fatal(err)
	}
	r.mustExec(t, "INSERT INTO users (id, display_name, display_color, disabled_at, disabled_reason, previous_names) VALUES ('guest', 'Deleted user', 1, ?, 'The account was deleted.', 'Deleted user')", now)
	for _, account := range []string{"alice", "bob"} {
		found, err := r.ByUsername(account)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.Delete(found); err != nil {
			t.Fatal(err)
		}
	}

	if deleted, err := r.DeleteRetiredUsers(now.Add(-time.Hour), 100); err != nil || deleted != 0 {
		t.Errorf("deleted %d of just now, %v", deleted, err)
	}
	later := now.Add(time.Hour)
	if deleted, err := r.DeleteRetiredUsers(later, 100); err != nil || deleted != 1 {
		t.Errorf("deleted %d, %v", deleted, err)
	}
	r.mustExec(t, "DELETE FROM messages")
	if deleted, err := r.DeleteRetiredUsers(later, 100); err != nil || deleted != 1 {
		t.Errorf("deleted %d without messages, %v", deleted, err)
	}
	var left string
	if err := r.datastore.DB.QueryRow("SELECT group_concat(id) FROM (SELECT id FROM users ORDER BY id = 'guest')").Scan(&left); err != nil || left != carol.UserID+",guest" {
		t.Errorf("%s are left, %v, and alice was %s", left, err, alice.UserID)
	}
}
