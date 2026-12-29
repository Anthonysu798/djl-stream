package userrepository

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
)

func (r *SqlUserRepository) mustExec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := r.datastore.DB.Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func (r *SqlUserRepository) guest(t *testing.T, name string) (id, token string) {
	t.Helper()
	user, token, err := r.CreateAnonymousUser(name)
	if err != nil {
		t.Fatal(err)
	}
	return user.ID, token
}

func TestOnlyUnusedGuestsAreDeleted(t *testing.T) {
	r := newTestRepo(t)
	r.datastore.DB.SetMaxOpenConns(1)
	// They are off on a server, and what refers to a guest has to go first.
	r.mustExec(t, "PRAGMA foreign_keys = ON")
	now := time.Now()
	soon, past := now.Add(time.Hour), now.Add(-time.Hour)

	ids, tokens := map[string]string{}, map[string]string{}
	for _, name := range []string{"unused", "timeout is over", "recent", "authenticated", "moderator", "blocked", "timed out", "wrote", "identity", "account"} {
		ids[name], tokens[name] = r.guest(t, name)
	}
	if err := r.InsertExternalAPIUser("bot-token", "bot", 0, nil); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		r.SetTimeout(ids["timeout is over"], &past),
		r.SetUserAsAuthenticated(ids["authenticated"]),
		r.SetModerator(ids["moderator"], true),
		r.SetEnabled(ids["blocked"], false, "spam"),
		r.SetTimeout(ids["timed out"], &soon),
		r.AddAuth(ids["identity"], "https://example.com", models.IndieAuth, nil),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	r.mustExec(t, "INSERT INTO messages (id, user_id, body, eventType, hidden_at, timestamp) VALUES ('m', ?, 'hello', 'CHAT', ?, ?)", ids["wrote"], now, now)
	r.mustExec(t, "INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash) VALUES ('a', ?, 'a', 'a', 'a', 'a', '')", ids["account"])

	r.mustExec(t, "UPDATE users SET last_used = ?", now.UTC().Add(-GuestUnusedAfter-time.Minute))
	r.mustExec(t, "UPDATE users SET last_used = ? WHERE id = ?", now.UTC().Add(-GuestUnusedAfter+time.Minute), ids["recent"])

	if deleted, err := r.DeleteUnusedGuests(now, 100); err != nil || deleted != 2 {
		t.Fatalf("deleted %d, %v", deleted, err)
	}
	var gone []string
	for name, id := range ids {
		hasUser, hasToken := r.GetUserByID(id) != nil, r.GetUserByToken(tokens[name]) != nil
		if hasUser != hasToken {
			t.Errorf("%s: there is a user: %v, and a token: %v", name, hasUser, hasToken)
		}
		if !hasUser {
			gone = append(gone, name)
		}
	}
	slices.Sort(gone)
	if strings.Join(gone, ",") != "timeout is over,unused" {
		t.Errorf("%v are gone", gone)
	}
	if r.GetUserByToken("bot-token") == nil {
		t.Error("the bot is gone")
	}
	var left int
	if err := r.datastore.DB.QueryRow("SELECT count(*) FROM user_access_tokens WHERE user_id NOT IN (SELECT id FROM users)").Scan(&left); err != nil || left != 0 {
		t.Errorf("%d tokens are nobody's, %v", left, err)
	}
}

func TestATokenKeepsItsGuest(t *testing.T) {
	r := newTestRepo(t)
	r.datastore.DB.SetMaxOpenConns(1)
	id, token := r.guest(t, "guest")
	lastUsed := func() time.Time {
		t.Helper()
		var at time.Time
		if err := r.datastore.DB.QueryRow("SELECT last_used FROM users WHERE id = ?", id).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}

	// Not with every message.
	recent := time.Now().UTC().Add(-guestUseInterval + time.Hour).Truncate(time.Second)
	r.mustExec(t, "UPDATE users SET last_used = ? WHERE id = ?", recent, id)
	if r.GetUserByToken(token) == nil || !lastUsed().Equal(recent) {
		t.Errorf("last used %v, not %v", lastUsed(), recent)
	}
	r.mustExec(t, "UPDATE users SET last_used = ? WHERE id = ?", time.Now().UTC().Add(-GuestUnusedAfter-time.Hour), id)
	if r.GetUserByToken(token) == nil || time.Since(lastUsed()) > time.Minute {
		t.Errorf("last used %v", lastUsed())
	}
	if deleted, err := r.DeleteUnusedGuests(time.Now(), 100); err != nil || deleted != 0 {
		t.Errorf("deleted %d, %v", deleted, err)
	}

	// Nobody needs to know when the others were there.
	if err := r.SetUserAsAuthenticated(id); err != nil {
		t.Fatal(err)
	}
	r.mustExec(t, "UPDATE users SET last_used = ? WHERE id = ?", recent.AddDate(-1, 0, 0), id)
	if err := r.UseGuests([]string{id}, time.Now()); err != nil || r.GetUserByToken(token) == nil || !lastUsed().Equal(recent.AddDate(-1, 0, 0)) {
		t.Errorf("last used %v, %v", lastUsed(), err)
	}
}

// Looking through everybody for each part would hold the database for long.
func TestUnusedGuestsAreFoundWithTheIndex(t *testing.T) {
	r := newTestRepo(t)
	r.datastore.DB.SetMaxOpenConns(1)
	rows, err := r.datastore.DB.Query(`EXPLAIN QUERY PLAN SELECT guests.id FROM users AS guests INDEXED BY users_unused_guests
		WHERE guests.authenticated_at IS NULL AND guests.disabled_at IS NULL AND guests.scopes IS NULL AND guests.type = 'STANDARD'
		AND guests.last_used <= ? ORDER BY guests.last_used LIMIT ?`, time.Now().UTC(), 10)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan += detail + "\n"
	}
	if rows.Err() != nil || !strings.Contains(plan, "users_unused_guests") || strings.Contains(plan, "TEMP B-TREE") {
		t.Errorf("the plan is %s, %v", plan, rows.Err())
	}
}
