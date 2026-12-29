package accountrepository

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

func newRepository(t *testing.T) *Repository {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Each connection to a database in memory gets one of its own.
	ds.DB.SetMaxOpenConns(1)
	return New(ds)
}

func create(t *testing.T, r *Repository, username string) *models.Account {
	t.Helper()
	email := username + "@example.org"
	account, err := r.Create(NewAccount{Username: username, Email: email, EmailKey: strings.ToLower(email), PasswordHash: "hash of " + username, Language: "de"})
	if err != nil {
		t.Fatal(err)
	}
	return account
}

func (r *Repository) mustExec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := r.datastore.DB.Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func TestCreateMakesEverythingAnAccountHas(t *testing.T) {
	r := newRepository(t)
	account := create(t, r, "Alice")

	user := userrepository.New(r.datastore).GetUserByID(account.UserID)
	if user == nil || user.DisplayName != "Alice" || !user.Authenticated || !user.IsEnabled() {
		t.Fatalf("the chat user is %+v", user)
	}
	channelID, err := r.ChannelID(account.ID)
	if err != nil {
		t.Fatal(err)
	}
	var key, keyHash, chatSettings string
	if err := r.datastore.DB.QueryRow("SELECT stream_key, stream_key_hash, chat_settings FROM channels WHERE id = ?", channelID).Scan(&key, &keyHash, &chatSettings); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^djl_[a-z0-9]{32}$`).MatchString(key) || keyHash != fmt.Sprintf("%x", sha256.Sum256([]byte(key))) {
		t.Errorf("the stream key is %q with hash %q", key, keyHash)
	}
	if !strings.Contains(chatSettings, `"protection":"medium"`) {
		t.Errorf("the chat settings are %s", chatSettings)
	}
	if _, err := r.datastore.GetQueries().GetAccountLevel(t.Context(), account.ID); err != nil {
		t.Errorf("there is no level: %v", err)
	}
}

func TestNamesAndAddressesAreUnique(t *testing.T) {
	r := newRepository(t)
	alice := create(t, r, "Alice")

	if _, err := r.Create(NewAccount{Username: "aLICE", Email: "other@example.org", EmailKey: "other@example.org"}); !errors.Is(err, ErrUsernameTaken) {
		t.Errorf("the same name in another case: %v", err)
	}
	if _, err := r.Create(NewAccount{Username: "bob", Email: "ALICE@example.org", EmailKey: "alice@example.org"}); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("the same address: %v", err)
	}
	var users int
	if err := r.datastore.DB.QueryRow("SELECT count(*) FROM users").Scan(&users); err != nil || users != 1 {
		t.Errorf("refused sign-ups left %d users, %v", users, err)
	}

	bob := create(t, r, "bob")
	if err := r.SetEmail(bob.ID, "alice@example.org", "alice@example.org", true); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("took the address of somebody else: %v", err)
	}
	if err := r.SetEmail(alice.ID, "Alice@Example.org", "alice@example.org", true); err != nil {
		t.Errorf("another case of the same address: %v", err)
	}

	// Somebody proved a name in the server's own chat, and somebody else did not.
	r.mustExec(t, "INSERT INTO users (id, display_name, display_color, authenticated_at) VALUES ('u1', 'Carol', 1, '2026-01-01'), ('u2', 'Dave', 1, NULL)")
	for name, want := range map[string]bool{"carol": true, "dave": false, "ALICE": true, "nobody": false} {
		if taken, err := r.UsernameTaken(name); err != nil || taken != want {
			t.Errorf("%s is taken: %v, %v", name, taken, err)
		}
	}
}

func TestLookups(t *testing.T) {
	r := newRepository(t)
	alice := create(t, r, "Alice")
	if err := r.SetProfile(alice.ID, "Hello", []models.SocialHandle{{Platform: "github", URL: "https://example.org"}}); err != nil {
		t.Fatal(err)
	}
	for name, find := range map[string]func(string) (*models.Account, error){
		alice.ID:            r.ByID,
		alice.UserID:        r.ByUserID,
		"aLiCe":             r.ByUsername,
		"alice@example.org": r.ByEmailKey,
	} {
		found, err := find(name)
		if err != nil || found.ID != alice.ID || found.Bio != "Hello" || len(found.Links) != 1 || found.Language != "de" {
			t.Errorf("%s: %+v, %v", name, found, err)
		}
		if _, err := find("nobody"); !errors.Is(err, models.ErrAccountNotFound) {
			t.Errorf("found nobody by the way to find %s: %v", name, err)
		}
	}
}

// An open report would leave a record, see TestWhichDeletionLeavesARecord.
func TestDeleteLeavesNothingBehind(t *testing.T) {
	r := newRepository(t)
	alice, bob := create(t, r, "alice"), create(t, r, "bob")
	aliceChannel, _ := r.ChannelID(alice.ID)
	bobChannel, _ := r.ChannelID(bob.ID)
	now := time.Now().UTC()

	for _, pair := range [][4]string{{alice.ID, aliceChannel, bob.ID, bobChannel}, {bob.ID, bobChannel, alice.ID, aliceChannel}} {
		account, channel, other, otherChannel := pair[0], pair[1], pair[2], pair[3]
		r.mustExec(t, "INSERT INTO channel_follows VALUES (?, ?, ?)", account, otherChannel, now)
		r.mustExec(t, "INSERT INTO channel_moderators VALUES (?, ?, ?)", channel, other, now)
		r.mustExec(t, "INSERT INTO channel_bans VALUES (?, ?, 'rude', ?, ?, NULL)", channel, other, account, now)
		r.mustExec(t, "INSERT INTO broadcasts (id, channel_id, started_at) VALUES (?, ?, ?)", "b"+account, channel, now)
		r.mustExec(t, "INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, created_at, resolved_at) VALUES (?, ?, ?, ?, 'spam', ?, ?)", "r"+account, otherChannel, other, account, now, now)
		r.mustExec(t, "INSERT INTO account_xp_days VALUES (?, '2026-01-01', 'watch', 10)", account)
		r.mustExec(t, "INSERT INTO messages (id, user_id, body, eventType, channel_id) VALUES (?, 'x', 'in the chat of a channel', 'CHAT', ?)", "m"+account, channel)
	}
	// Somebody whom Alice banned in a channel that she moderates.
	carol := create(t, r, "carol")
	r.mustExec(t, "INSERT INTO channel_bans VALUES (?, ?, '', ?, ?, NULL)", bobChannel, carol.ID, alice.ID, now)
	r.mustExec(t, "INSERT INTO messages (id, user_id, body, eventType, channel_id) VALUES ('main', ?, 'hello', 'CHAT', '')", alice.UserID)
	for _, account := range []*models.Account{alice, bob} {
		if _, err := r.CreateSession(models.AccountSession{AccountID: account.ID, CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(time.Hour)}, "token of "+account.Username, "hash of "+account.Username); err != nil {
			t.Fatal(err)
		}
		if err := r.SaveCode(Code{AccountID: account.ID, Purpose: CodeVerify, CreatedAt: now, ExpiresAt: now}, 0); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := r.SetAvatar(alice.ID, "avatar.png"); err != nil {
		t.Fatal(err)
	}
	if last, err := r.Delete(alice); err != nil || last.Avatar != "avatar.png" {
		t.Fatalf("deleted %+v, %v", last, err)
	}

	left := r.placesOf(t, alice.ID, aliceChannel, alice.UserID, "alice")
	if want := map[string]int{"users.id": 1, "messages.user_id": 1}; fmt.Sprint(left) != fmt.Sprint(want) {
		t.Errorf("what is left of the account: %v", left)
	}
	user := userrepository.New(r.datastore).GetUserByID(alice.UserID)
	if user == nil || user.IsEnabled() || user.DisplayName != retiredUserName {
		t.Errorf("the chat user is %+v", user)
	}

	// What belongs to others is still there.
	for table, want := range map[string]int{"accounts": 2, "channels": 2, "broadcasts": 1, "channel_bans": 1, "account_xp_days": 1, "account_sessions": 1, "messages": 2} {
		var count int
		if err := r.datastore.DB.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != want {
			t.Errorf("%s has %d rows, not %d, %v", table, count, want, err)
		}
	}
	// The name is free again.
	create(t, r, "alice")
	if _, err := r.Delete(alice); !errors.Is(err, models.ErrAccountNotFound) {
		t.Errorf("deleted twice: %v", err)
	}
	for name, set := range map[string]func(string, string) (string, error){"avatar": r.SetAvatar, "banner": r.SetBanner} {
		if _, err := set(alice.ID, "late.png"); !errors.Is(err, models.ErrAccountNotFound) {
			t.Errorf("the deleted account got an %s: %v", name, err)
		}
	}
}

// placesOf counts the rows of every table that have one of the values, by column.
func (r *Repository) placesOf(t *testing.T, values ...string) map[string]int {
	t.Helper()
	rows, err := r.datastore.DB.Query("SELECT m.name, c.name FROM sqlite_master m JOIN pragma_table_info(m.name) c WHERE m.type = 'table'")
	if err != nil {
		t.Fatal(err)
	}
	var columns [][2]string
	for rows.Next() {
		var column [2]string
		if err := rows.Scan(&column[0], &column[1]); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, column)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()

	places := map[string]int{}
	for _, column := range columns {
		for _, value := range values {
			var count int
			query := fmt.Sprintf(`SELECT count(*) FROM "%s" WHERE instr(lower(CAST("%s" AS TEXT)), ?) > 0`, column[0], column[1])
			if err := r.datastore.DB.QueryRow(query, strings.ToLower(value)).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count > 0 {
				places[column[0]+"."+column[1]] += count
			}
		}
	}
	return places
}

func TestSessions(t *testing.T) {
	r := newRepository(t)
	alice, bob := create(t, r, "alice"), create(t, r, "bob")
	now := time.Now().UTC()
	start := func(account *models.Account, token string, lastSeen, expires time.Time) *models.AccountSession {
		t.Helper()
		session, err := r.CreateSession(models.AccountSession{AccountID: account.ID, CreatedAt: now, LastSeenAt: lastSeen, ExpiresAt: expires}, token, "hash of "+account.Username)
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	users := userrepository.New(r.datastore)
	canChat := func(token string) bool {
		user := users.GetUserByToken(token)
		return user != nil && user.ID == alice.UserID
	}
	first := start(alice, "first", now.Add(-time.Minute), now.Add(time.Hour))
	second := start(alice, "second", now, now.Add(time.Hour))
	old := start(alice, "old", now.Add(-time.Hour), now.Add(-time.Second))
	start(bob, "bob", now, now.Add(time.Hour))

	sessions, err := r.Sessions(alice.ID)
	if err != nil || len(sessions) != 2 || sessions[0].ID != second.ID || sessions[1].ID != first.ID {
		t.Fatalf("sessions %+v, %v", sessions, err)
	}
	if first.ChatToken == second.ChatToken || !canChat(first.ChatToken) || !canChat(second.ChatToken) {
		t.Error("the browsers don't have a chat token each")
	}
	if ended, err := r.EndSession(bob, first.ID); !errors.Is(err, ErrSessionNotFound) || len(ended) != 0 || !canChat(first.ChatToken) {
		t.Errorf("ended a session of somebody else: %v", err)
	}
	if _, account, err := r.SessionByToken("first"); err != nil || account.ID != alice.ID {
		t.Errorf("found %+v, %v", account, err)
	}

	if ended, err := r.EndExpiredSessions(now); err != nil || fmt.Sprint(ended) != fmt.Sprint([]string{old.ChatToken}) || canChat(old.ChatToken) {
		t.Fatalf("ended %v, %v", ended, err)
	}
	if _, _, err := r.SessionByToken("old"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("an expired session is still there: %v", err)
	}

	third := start(alice, "third", now, now.Add(time.Hour))
	if ended, err := r.EndSession(alice, third.ID); err != nil || fmt.Sprint(ended) != fmt.Sprint([]string{third.ChatToken}) || canChat(third.ChatToken) {
		t.Errorf("ended %v, %v", ended, err)
	}
	fourth := start(alice, "fourth", now, now.Add(time.Hour))
	if ended, err := r.EndSessionByToken("fourth"); err != nil || fmt.Sprint(ended) != fmt.Sprint([]string{fourth.ChatToken}) || canChat(fourth.ChatToken) {
		t.Errorf("ended %v, %v", ended, err)
	}
	if ended, err := r.EndOtherSessions(alice, second.ID); err != nil || fmt.Sprint(ended) != fmt.Sprint([]string{first.ChatToken}) || canChat(first.ChatToken) {
		t.Errorf("ended %v, %v", ended, err)
	}
	if sessions, _ := r.Sessions(alice.ID); len(sessions) != 1 || sessions[0].ID != second.ID || !canChat(second.ChatToken) {
		t.Errorf("sessions %+v", sessions)
	}
	if _, _, err := r.SessionByToken("bob"); err != nil {
		t.Errorf("somebody else was signed out: %v", err)
	}

	if err := r.SetPassword(alice, "a new hash", false); err != nil {
		t.Fatal(err)
	}
	if sessions, _ := r.Sessions(alice.ID); len(sessions) != 0 || canChat(second.ChatToken) {
		t.Errorf("sessions after a new password: %+v", sessions)
	}
	if _, err := r.CreateSession(models.AccountSession{AccountID: alice.ID}, "late", "hash of alice"); !errors.Is(err, ErrPasswordChanged) {
		t.Errorf("the old password started a session: %v", err)
	}
}

func TestOnlySoManySessionsAreKept(t *testing.T) {
	r := newRepository(t)
	alice := create(t, r, "alice")
	now := time.Now().UTC()
	for i := range maxSessionsPerAccount + 3 {
		if _, err := r.CreateSession(models.AccountSession{AccountID: alice.ID, LastSeenAt: now.Add(time.Duration(i) * time.Second), ExpiresAt: now.Add(time.Hour)}, fmt.Sprint(i), "hash of alice"); err != nil {
			t.Fatal(err)
		}
	}
	if ended, err := r.EndSurplusSessions(alice.ID); err != nil || len(ended) != 3 {
		t.Errorf("ended %v, %v", ended, err)
	}
	if sessions, _ := r.Sessions(alice.ID); len(sessions) != maxSessionsPerAccount {
		t.Errorf("%d sessions", len(sessions))
	}
	if _, _, err := r.SessionByToken("0"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("the oldest is still there: %v", err)
	}
}

func TestCodes(t *testing.T) {
	r := newRepository(t)
	alice := create(t, r, "alice")
	now := time.Now().UTC()
	code := Code{AccountID: alice.ID, Purpose: CodeVerify, Hash: "first", Email: "a@example.org", CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
	if err := r.SaveCode(code, time.Minute); err != nil {
		t.Fatal(err)
	}
	next := code
	next.Hash, next.CreatedAt = "second", now.Add(59*time.Second)
	if err := r.SaveCode(next, time.Minute); !errors.Is(err, ErrCodeTooSoon) {
		t.Errorf("replaced a code too soon: %v", err)
	}

	for i := range 3 {
		if counted, err := r.CountCodeAttempt(&code, 2); err != nil || counted != (i < 2) {
			t.Errorf("attempt %d counted %v, %v", i, counted, err)
		}
	}
	next.CreatedAt = now.Add(time.Minute)
	if err := r.SaveCode(next, time.Minute); err != nil {
		t.Fatal(err)
	}
	if counted, _ := r.CountCodeAttempt(&code, 2); counted {
		t.Error("counted an attempt at a code that was replaced")
	}
	stored, err := r.Code(alice.ID, CodeVerify)
	if err != nil || stored.Hash != "second" || stored.Email != "a@example.org" || !stored.CreatedAt.Equal(next.CreatedAt) {
		t.Fatalf("stored %+v, %v", stored, err)
	}
	if counted, _ := r.CountCodeAttempt(stored, 2); !counted {
		t.Error("the attempts at the code before count for the new one")
	}

	for i, want := range []bool{true, false} {
		if used, err := r.UseCode(stored); err != nil || used != want {
			t.Errorf("use %d: %v, %v", i, used, err)
		}
	}
	if _, err := r.Code(alice.ID, CodeVerify); !errors.Is(err, ErrCodeNotFound) {
		t.Errorf("a used code is still there: %v", err)
	}
}

func TestList(t *testing.T) {
	r := newRepository(t)
	accounts := map[string]*models.Account{}
	for _, name := range []string{"anna", "ben_1", "benX1", "clara"} {
		accounts[name] = create(t, r, name)
		// The order is by time.
		r.mustExec(t, "UPDATE accounts SET created_at = ? WHERE id = ?", time.Date(2026, 1, len(accounts), 0, 0, 0, 0, time.UTC), accounts[name].ID)
	}
	clara, _ := r.ChannelID(accounts["clara"].ID)
	r.mustExec(t, "INSERT INTO channel_follows VALUES (?, ?, ?), (?, ?, ?)", accounts["anna"].ID, clara, time.Now(), accounts["ben_1"].ID, clara, time.Now())
	if err := r.Suspend(accounts["anna"], "spam"); err != nil {
		t.Fatal(err)
	}
	seen := time.Now().UTC()
	for i, at := range []time.Time{seen.Add(-time.Hour), seen, seen.Add(-time.Minute)} {
		if _, err := r.CreateSession(models.AccountSession{AccountID: accounts["clara"].ID, LastSeenAt: at, ExpiresAt: seen.Add(time.Hour)}, fmt.Sprint(i), "hash of clara"); err != nil {
			t.Fatal(err)
		}
	}

	for name, test := range map[string]struct {
		filter Filter
		names  string
		total  int
	}{
		"all":        {Filter{Limit: 10}, "clara benX1 ben_1 anna", 4},
		"a page":     {Filter{Limit: 2, Offset: 1}, "benX1 ben_1", 4},
		"by name":    {Filter{Limit: 10, Search: "BEN"}, "benX1 ben_1", 2},
		"underscore": {Filter{Limit: 10, Search: "n_1"}, "ben_1", 1},
		"by address": {Filter{Limit: 10, Search: "clara@"}, "clara", 1},
		"suspended":  {Filter{Limit: 10, OnlySuspended: true}, "anna", 1},
		"nobody":     {Filter{Limit: 10, Search: "%"}, "", 0},
	} {
		listed, total, err := r.List(test.filter)
		if err != nil {
			t.Fatal(err)
		}
		names := []string{}
		for _, one := range listed {
			names = append(names, one.Account.Username)
		}
		if strings.Join(names, " ") != test.names || total != test.total {
			t.Errorf("%s: %v of %d", name, names, total)
		}
	}

	live, err := r.OfChannels([]string{clara, "gone"})
	if err != nil || len(live) != 1 || live[0].FollowerCount != 2 || live[0].LastSeenAt == nil || !live[0].LastSeenAt.Equal(seen) {
		t.Errorf("live %+v, %v", live, err)
	}
	if err := r.Restore(accounts["anna"].ID); err != nil {
		t.Fatal(err)
	}
	if anna, _ := r.ByUsername("anna"); anna.SuspendedAt != nil || anna.SuspendedReason != "" {
		t.Errorf("still suspended: %+v", anna)
	}
	if err := r.Restore("nobody"); !errors.Is(err, models.ErrAccountNotFound) {
		t.Errorf("restored nobody: %v", err)
	}
}

func TestChatTokenOfASession(t *testing.T) {
	r := newRepository(t)
	alice := create(t, r, "alice")
	now := time.Now().UTC()
	session, err := r.CreateSession(models.AccountSession{AccountID: alice.ID, LastSeenAt: now, ExpiresAt: now.Add(time.Hour)}, "token", "hash of alice")
	if err != nil {
		t.Fatal(err)
	}
	if token, err := r.ChatToken(alice, session); err != nil || token != session.ChatToken || token == "" {
		t.Errorf("the token is %q, %v", token, err)
	}

	// The token went to somebody else.
	users := userrepository.New(r.datastore)
	if _, err := r.datastore.DB.Exec("UPDATE user_access_tokens SET user_id = 'somebody' WHERE token = ?", session.ChatToken); err != nil {
		t.Fatal(err)
	}
	token, err := r.ChatToken(alice, session)
	if err != nil || token == session.ChatToken {
		t.Fatalf("the token is %q, %v", token, err)
	}
	if user := users.GetUserByToken(token); user == nil || user.ID != alice.UserID {
		t.Errorf("the new token belongs to %+v", user)
	}
	if _, err := r.datastore.DB.Exec("UPDATE account_sessions SET expires_at = ?", now.Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if user := users.GetUserByToken(token); user != nil {
		t.Errorf("it still belongs to %+v after the session expired", user)
	}
	if ended, err := r.EndSessionByToken("token"); err != nil || len(ended) != 1 || ended[0] != token || users.GetUserByToken(token) != nil {
		t.Errorf("ended %v, %v", ended, err)
	}
}

// An account is entered with its password alone. An identity that was linked to
// its user would bring somebody back in after the password changed.
func TestAccountsHaveNoOtherWayIn(t *testing.T) {
	r := newRepository(t)
	alice := create(t, r, "alice")
	users := userrepository.New(r.datastore)
	visitor, visitorToken, err := users.CreateAnonymousUser("a visitor")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	session, err := r.CreateSession(models.AccountSession{AccountID: alice.ID, LastSeenAt: now, ExpiresAt: now.Add(time.Hour)}, "token", "hash of alice")
	if err != nil {
		t.Fatal(err)
	}

	for _, kind := range []models.AuthType{models.IndieAuth, models.Fediverse, models.PluginAuth} {
		if err := users.AddAuth(alice.UserID, "https://evil.example", kind, nil); !errors.Is(err, userrepository.ErrHasAccount) {
			t.Errorf("linking %s to an account: %v", kind, err)
		}
	}
	if err := users.SetAccessTokenToOwner(visitorToken, alice.UserID); !errors.Is(err, userrepository.ErrHasAccount) {
		t.Errorf("a token of a visitor for an account: %v", err)
	}
	if err := users.SetAccessTokenToOwner(session.ChatToken, visitor.ID); !errors.Is(err, userrepository.ErrHasAccount) {
		t.Errorf("the token of an account for a visitor: %v", err)
	}
	if err := users.AddAuth(visitor.ID, "https://visitor.example", models.IndieAuth, nil); err != nil {
		t.Errorf("linking an identity to a visitor: %v", err)
	}

	// Whatever got there in another way ends with the sessions.
	for name, end := range map[string]func() error{
		"a new password": func() error { return r.SetPassword(alice, "another hash", false) },
		"a suspension":   func() error { return r.Suspend(alice, "") },
	} {
		if _, err := r.datastore.DB.Exec("INSERT INTO auth(user_id, auth_key, type, provider) VALUES (?, 'evil', 'indieauth', 'indieauth')", alice.UserID); err != nil {
			t.Fatal(err)
		}
		if err := end(); err != nil {
			t.Fatal(err)
		}
		if user := users.GetUserByAuth("evil", models.IndieAuth); user != nil {
			t.Errorf("%s leaves the identity", name)
		}
	}
}

// A visitor of the server's own chat must not pass for somebody with an account.
func TestNamesOfAccountsAreTaken(t *testing.T) {
	r := newRepository(t)
	create(t, r, "real_streamer")
	users := userrepository.New(r.datastore)
	for name, want := range map[string]bool{"real_streamer": false, "REAL streamer": false, "real_streamer\u200b": false, "rеal_streamer": false, "somebody": true, "real_streamer_2": true} {
		if got, err := users.IsDisplayNameAvailable(name); err != nil || got != want {
			t.Errorf("%q can be had: %v, %v", name, got, err)
		}
	}
	visitor, _, err := users.CreateAnonymousUser("Real_Streamer")
	if err != nil || visitor.DisplayName == "Real_Streamer" {
		t.Errorf("a visitor is called %+v, %v", visitor, err)
	}
}

// What somebody wrote is gone while they are suspended, and back afterwards. A
// block by the operator is another thing.
func TestSuspensionDisablesTheUser(t *testing.T) {
	r := newRepository(t)
	users := userrepository.New(r.datastore)
	alice, bob := create(t, r, "alice"), create(t, r, "bob")
	if err := users.SetEnabled(bob.UserID, false, "blocked"); err != nil {
		t.Fatal(err)
	}
	for _, account := range []*models.Account{alice, bob} {
		if err := r.Suspend(account, "spam"); err != nil {
			t.Fatal(err)
		}
		if users.GetUserByID(account.UserID).IsEnabled() {
			t.Errorf("%s is enabled while suspended", account.Username)
		}
		if err := r.Restore(account.ID); err != nil {
			t.Fatal(err)
		}
	}
	if !users.GetUserByID(alice.UserID).IsEnabled() {
		t.Error("alice is still disabled")
	}
	if users.GetUserByID(bob.UserID).IsEnabled() {
		t.Error("the block of bob is gone")
	}
}

func TestDeviceSecretIsKept(t *testing.T) {
	r := newRepository(t)
	first, err := r.DeviceSecret()
	if err != nil || len(first) != deviceSecretBytes {
		t.Fatalf("%d bytes, %v", len(first), err)
	}
	if second, err := New(r.datastore).DeviceSecret(); err != nil || string(second) != string(first) {
		t.Errorf("another secret after a restart, %v", err)
	}
	if other, err := newRepository(t).DeviceSecret(); err != nil || string(other) == string(first) {
		t.Errorf("another server has the same secret, %v", err)
	}
}
