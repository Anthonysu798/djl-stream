package accounts

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/utils"
)

func TestSignIn(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	alice := s.create("Alice")

	tokens := map[string]bool{}
	for _, login := range []string{"Alice", " aLICE ", "ALICE@example.org"} {
		signedIn := s.signIn(login)
		if signedIn.Account.ID != alice.ID || tokens[signedIn.Token] {
			t.Errorf("signed in with %q as %+v", login, signedIn)
		}
		tokens[signedIn.Token] = true
	}
	var stored string
	if err := s.ds.DB.QueryRow("SELECT group_concat(token_hash) FROM account_sessions").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	for token := range tokens {
		if stored == "" || len(token) < 26 || strings.Contains(stored, token) {
			t.Error("the database has a token and not its hash")
		}
	}

	if err := s.Suspend(alice, "spam"); err != nil {
		t.Fatal(err)
	}
	_, err := s.SignIn(request(), "alice", testPassword, nil)
	wantProblem(t, "while suspended", err, ErrSuspended)
	_, err = s.SignIn(request(), "alice", "wrong password", nil)
	wantProblem(t, "a wrong password while suspended", err, ErrWrongCredentials)
	if err := s.Restore(alice.ID); err != nil {
		t.Fatal(err)
	}
	s.signIn("alice")
}

func TestWrongPasswordsTakeAProof(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.create("alice")
	proof := s.proofs(4)

	// The answers are the same whether or not there is an account.
	for i, login := range []string{"alice", "nobody", "nobody@example.org"} {
		from := requestFrom("192.0.2." + strconv.Itoa(10+i) + ":1")
		for range freeGuesses {
			_, err := s.SignIn(from, login, "wrong password", nil)
			wantProblem(t, login, err, ErrWrongCredentials)
		}
		_, err := s.SignIn(from, login, testPassword, nil)
		wantProblem(t, login+" after wrong passwords", err, ErrProofRequired)
		_, err = s.SignIn(from, login, testPassword, &botguard.Solution{Number: 1})
		wantProblem(t, login+" with a made-up proof", err, ErrProofInvalid)
	}

	// From anywhere else too, but the owner gets in.
	owner := requestFrom("198.51.100.1:1")
	_, err := s.SignIn(owner, "alice", testPassword, nil)
	wantProblem(t, "from another address", err, ErrProofRequired)
	solution := proof()
	if _, err := s.SignIn(owner, "alice", testPassword, &solution); err != nil {
		t.Errorf("the owner is locked out: %v", err)
	}
	_, err = s.SignIn(owner, "alice", testPassword, &solution)
	wantProblem(t, "with a proof that was used", err, ErrProofInvalid)

	// An address that guessed needs one for every login.
	s.create("bob")
	_, err = s.SignIn(requestFrom("192.0.2.10:1"), "bob", testPassword, nil)
	wantProblem(t, "another login from an address that guessed", err, ErrProofRequired)
	if _, err := s.SignIn(owner, "bob", testPassword, nil); err != nil {
		t.Errorf("another login from another address: %v", err)
	}
}

func TestRightPasswordsDoNotCount(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.create("alice")
	for range freeGuesses + 2 {
		s.signIn("alice")
	}
}

func TestGuessesSentAtOnceDoNotGetPastTheLimit(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.create("alice")

	var lock sync.Mutex
	answers := map[string]int{}
	var guesses sync.WaitGroup
	for range 20 {
		guesses.Go(func() {
			_, err := s.SignIn(request(), "alice", "wrong password", nil)
			var problem *Problem
			errors.As(err, &problem)
			lock.Lock()
			defer lock.Unlock()
			answers[problem.Code]++
		})
	}
	guesses.Wait()
	// On a busy machine, a guess can be sent away before it is compared.
	compared, sentAway := answers[ErrWrongCredentials.Code], answers[ErrTooManyAttempts.Code]
	if compared > freeGuesses || compared+sentAway < freeGuesses || compared+sentAway+answers[ErrProofRequired.Code] != 20 {
		t.Errorf("the answers were %v", answers)
	}
}

func TestAnAddressThatGoesOnHasToWait(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.guesses = utils.NewRateLimiter(freeGuesses+1, 0, time.Hour)
	s.create("alice")
	proof := s.proofs(3)

	for i := range freeGuesses {
		_, err := s.SignIn(request(), "somebody"+strconv.Itoa(i), "wrong password", nil)
		wantProblem(t, "a guess", err, ErrWrongCredentials)
	}
	solution := proof()
	_, err := s.SignIn(request(), "alice", "wrong password", &solution)
	wantProblem(t, "a guess with a proof", err, ErrWrongCredentials)
	solution = proof()
	_, err = s.SignIn(request(), "alice", testPassword, &solution)
	wantProblem(t, "too many guesses", err, ErrTooManyAttempts)
	if _, err := s.SignIn(requestFrom("198.51.100.1:1"), "alice", testPassword, nil); err != nil {
		t.Errorf("the owner is locked out: %v", err)
	}
}

func TestSessionsEnd(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	alice := s.create("alice")
	isIn := func(token string) bool {
		account, _ := s.Authenticate(request(token))
		return account != nil
	}

	for _, r := range []*http.Request{request(), request(""), request("made up"), request("a", "b", "c", "d", "e", "f")} {
		if account, session := s.Authenticate(r); account != nil || session != nil {
			t.Errorf("a guest is %+v", account)
		}
	}
	// Another site on the same domain can add cookies of the same name.
	first := s.signIn("alice")
	if account, _ := s.Authenticate(request("made up", first.Token)); account == nil {
		t.Error("a cookie from elsewhere signed somebody out")
	}

	// Signing in again in the same browser replaces its session.
	second, err := s.SignIn(request(first.Token), "alice", testPassword, nil)
	if err != nil || isIn(first.Token) || !isIn(second.Token) {
		t.Errorf("after signing in again: %v", err)
	}

	w := httptest.NewRecorder()
	s.SignOut(w, request(second.Token))
	if isIn(second.Token) {
		t.Error("still signed in after signing out")
	}
	cleared := map[string]bool{}
	for _, cookie := range w.Result().Cookies() {
		cleared[cookie.Name] = cookie.MaxAge < 0
	}
	if !cleared[SessionCookie] || !cleared[utils.ChatAccessTokenCookieName] {
		t.Errorf("the browser keeps %v", w.Result().Cookies())
	}

	if closed := strings.Join(s.chats.tokens, " "); closed != first.Session.ChatToken+" "+second.Session.ChatToken {
		t.Errorf("the chats of %q were closed", closed)
	}
	s.chats.tokens = nil

	third, fourth := s.signIn("alice"), s.signIn("alice")
	if err := s.EndSession(alice, third.Session.ID); err != nil || isIn(third.Token) || !isIn(fourth.Token) {
		t.Errorf("after ending one session: %v", err)
	}
	wantProblem(t, "a session that is over", s.EndSession(alice, third.Session.ID), ErrSessionNotFound)

	fifth := s.signIn("alice")
	if err := s.EndOtherSessions(alice, fifth.Session); err != nil || isIn(fourth.Token) || !isIn(fifth.Token) {
		t.Errorf("after ending the others: %v", err)
	}
	if closed := strings.Join(s.chats.tokens, " "); closed != third.Session.ChatToken+" "+fourth.Session.ChatToken {
		t.Errorf("the chats of %q were closed", closed)
	}
	if token, err := s.ChatAccessToken(alice, fifth.Session); err != nil || token != fifth.Session.ChatToken {
		t.Errorf("the chat token here is another one, %v", err)
	}
	if err := s.Suspend(alice, "spam"); err != nil || isIn(fifth.Token) {
		t.Errorf("after a suspension: %v", err)
	}
}

func TestSessionsLastAsLongAsTheyAreUsed(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.create("alice")
	signedIn := s.signIn("alice")
	now := time.Now().UTC()

	// Nothing is written while the last visit was a moment ago.
	s.exec("UPDATE account_sessions SET last_seen_at = ?, expires_at = ?", now.Add(-time.Minute), now.Add(time.Hour))
	if _, session := s.Authenticate(requestFrom("198.51.100.1:1", signedIn.Token)); session == nil || session.IPAddress != "192.0.2.1" || session.ExpiresAt.After(now.Add(2*time.Hour)) {
		t.Errorf("the session is %+v", session)
	}

	s.exec("UPDATE account_sessions SET last_seen_at = ?", now.Add(-time.Hour))
	s.Authenticate(requestFrom("198.51.100.1:1", signedIn.Token))
	sessions, err := s.Sessions(signedIn.Account)
	if err != nil || len(sessions) != 1 || sessions[0].IPAddress != "198.51.100.1" || sessions[0].ExpiresAt.Before(now.Add(sessionLifetime-time.Minute)) {
		t.Errorf("the sessions are %+v, %v", sessions, err)
	}

	w := httptest.NewRecorder()
	if account, _ := s.Renew(w, request(signedIn.Token)); account == nil {
		t.Fatal("signed out")
	}
	cookie := w.Result().Cookies()[0]
	if cookie.Value != signedIn.Token || cookie.MaxAge != 30*24*60*60 || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Secure {
		t.Errorf("the cookie is %+v", cookie)
	}
	s.exec("UPDATE account_sessions SET expires_at = ?", now.Add(-time.Second))
	if account, _ := s.Authenticate(request(signedIn.Token)); account != nil {
		t.Error("an expired session still works")
	}
	s.chats.tokens = nil
	if err := s.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(s.chats.tokens) != 1 || s.chats.tokens[0] != signedIn.Session.ChatToken || s.users.GetUserByToken(signedIn.Session.ChatToken) != nil {
		t.Errorf("the chat of an expired session goes on, closed were %v", s.chats.tokens)
	}
	var left int
	if err := s.ds.DB.QueryRow("SELECT count(*) FROM account_sessions").Scan(&left); err != nil || left != 0 {
		t.Errorf("%d expired sessions are left, %v", left, err)
	}
}
