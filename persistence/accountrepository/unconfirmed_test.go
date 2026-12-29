package accountrepository

import (
	"testing"
	"time"
)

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
