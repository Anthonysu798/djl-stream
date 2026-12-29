package userrepository

import (
	"database/sql"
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

	const siteTime = 1000 * 24 * time.Hour
	r.mustExec(t, "UPDATE users SET used_at = ?", (siteTime - GuestUnusedAfter).Seconds())
	r.mustExec(t, "UPDATE users SET used_at = ? WHERE id = ?", (siteTime - GuestUnusedAfter + time.Minute).Seconds(), ids["recent"])

	if deleted, err := r.DeleteUnusedGuests(siteTime, 100); err != nil || deleted != 2 {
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
	const now = 1000 * 24 * time.Hour
	r.mustExec(t, "UPDATE site_clock SET seconds = ?", now.Seconds())
	used := func(ago time.Duration) {
		t.Helper()
		r.mustExec(t, "UPDATE users SET used_at = ? WHERE id = ?", (now - ago).Seconds(), id)
	}
	expect := func(when string, ago time.Duration) {
		t.Helper()
		var at sql.NullInt64
		if err := r.datastore.DB.QueryRow("SELECT used_at FROM users WHERE id = ?", id).Scan(&at); err != nil || now-time.Duration(at.Int64)*time.Second != ago {
			t.Errorf("%s: used at %v, not %v before %v, %v", when, at, ago, now, err)
		}
	}

	if r.GetUserByToken(token) == nil {
		t.Fatal("there is no guest")
	}
	expect("the first time", 0)
	// Not with every message.
	used(guestUseInterval - time.Hour)
	r.GetUserByToken(token)
	expect("soon after", guestUseInterval-time.Hour)
	used(GuestUnusedAfter + time.Hour)
	r.GetUserByToken(token)
	expect("long after", 0)
	if deleted, err := r.DeleteUnusedGuests(now, 100); err != nil || deleted != 0 {
		t.Errorf("deleted %d, %v", deleted, err)
	}

	// Nobody needs to know when the others were there.
	if err := r.SetUserAsAuthenticated(id); err != nil {
		t.Fatal(err)
	}
	used(GuestUnusedAfter)
	if err := r.UseGuests([]string{id}); err != nil || r.GetUserByToken(token) == nil {
		t.Errorf("the user is gone, %v", err)
	}
	expect("with an identity", GuestUnusedAfter)
}

func TestTheTimeOfAGuestStartsWhenNobodyKnowsIt(t *testing.T) {
	r := newTestRepo(t)
	r.datastore.DB.SetMaxOpenConns(1)
	r.guest(t, "one")
	r.guest(t, "two")
	other, _ := r.guest(t, "other")
	r.mustExec(t, "UPDATE site_clock SET seconds = 500")
	r.mustExec(t, "UPDATE users SET used_at = 7 WHERE id = ?", other)
	if deleted, err := r.DeleteUnusedGuests(GuestUnusedAfter, 100); err != nil || deleted != 0 {
		t.Errorf("deleted %d, %v", deleted, err)
	}
	for _, want := range []int{1, 1, 0} {
		if counted, err := r.CountGuestsFromNow(1); err != nil || counted != want {
			t.Errorf("counted %d and not %d, %v", counted, want, err)
		}
	}
	var times string
	if err := r.datastore.DB.QueryRow("SELECT group_concat(used_at) FROM (SELECT used_at FROM users ORDER BY used_at)").Scan(&times); err != nil || times != "7,500,500" {
		t.Errorf("they were there at %s, %v", times, err)
	}
}

// Looking through everybody for each part would hold the database for long.
func TestUnusedGuestsAreFoundWithTheIndex(t *testing.T) {
	r := newTestRepo(t)
	r.datastore.DB.SetMaxOpenConns(1)
	rows, err := r.datastore.DB.Query(`EXPLAIN QUERY PLAN SELECT guests.id FROM users AS guests INDEXED BY users_unused_guests
		WHERE guests.authenticated_at IS NULL AND guests.disabled_at IS NULL AND guests.scopes IS NULL AND guests.type = 'STANDARD'
		AND guests.used_at <= ? ORDER BY guests.used_at LIMIT ?`, 10, 10)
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
