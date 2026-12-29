package accounts

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/services/plugins"
	"github.com/Anthonysu798/djl-stream/utils"
)

// A stranger must not be able to keep the owner of an account from signing in.
func TestStrangersCannotLockOutTheOwner(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.wrongDelay = wrongPasswordDelay
	s.create("victim")
	owner := s.signIn("victim")

	const flood = 14
	proof := s.proofs(flood + 1)
	// The free guesses of the login are used up from three addresses.
	for i := range freeGuesses {
		wantProblem(t, "a guess", s.wrong(requestFrom(fmt.Sprintf("198.51.100.%d:1", i)), "victim", nil), ErrWrongCredentials)
	}
	var guesses sync.WaitGroup
	for i := range flood {
		solution := proof()
		guesses.Go(func() {
			_ = s.wrong(requestFrom(fmt.Sprintf("203.0.113.%d:1", i)), "victim", &solution)
		})
	}
	time.Sleep(50 * time.Millisecond)

	// Even from an address that has none left.
	for range guessesPerAddress {
		s.guesses.Allow("192.0.2.77")
	}
	if _, err := s.SignIn(owner.from(requestFrom("192.0.2.77:1")), "victim", testPassword, nil); err != nil {
		t.Errorf("the owner, where they have signed in before: %v", err)
	}

	guesses.Wait()

	// Elsewhere they are a stranger too. While there is no room for another
	// guess, the answer comes at once, and the proof is good for the next attempt.
	take := func(address string) func() {
		leave, ok := s.lanes.enter("victim", address)
		if !ok {
			t.Fatal("the flood goes on")
		}
		return leave
	}
	solution := proof()
	elsewhere := requestFrom("192.0.2.78:1")
	leave := take("192.0.2.78")
	_, err := s.SignIn(elsewhere, "victim", testPassword, &solution)
	wantProblem(t, "while a guess from there is held up", err, ErrTooManyAttempts)
	leave()

	for i := range lanesPerLogin {
		leave = take(fmt.Sprintf("203.0.113.%d", i))
	}
	_, err = s.SignIn(elsewhere, "victim", testPassword, &solution)
	wantProblem(t, "while all the lanes are busy", err, ErrTooManyAttempts)
	leave()
	if _, err := s.SignIn(elsewhere, "victim", testPassword, &solution); err != nil {
		t.Errorf("while strangers hold up all lanes but one: %v", err)
	}
}

// Wrong passwords that take all the slots there are for strangers must not be in
// the way of anybody else.
func TestStrangersDoNotTakeAllTheSlots(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.create("alice")
	alice := s.signIn("alice")
	proof := s.proofs(1)
	for range strangersAtOnce {
		s.strangers <- struct{}{}
	}

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := s.SignIn(request().WithContext(ctx), "alice", testPassword, nil); err == nil {
		t.Error("the slots of strangers are not full")
	}
	if _, err := s.SignUp(request(), form("bob", proof())); err != nil {
		t.Errorf("a sign-up: %v", err)
	}
	if _, err := s.SignIn(alice.from(request()), "alice", testPassword, nil); err != nil {
		t.Errorf("a known browser: %v", err)
	}
	if _, err := s.ChangePassword(request(), alice.Account, testPassword, "a new password"); err != nil {
		t.Errorf("somebody who is signed in: %v", err)
	}
}

// Checking a right password takes as long as checking a wrong one, so nobody can
// have the server do that without end with an account of their own.
func TestRightPasswordsHaveAnEnd(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	account := s.create("mallory")
	browser := s.signIn("mallory")
	for range rightPasswords {
		s.right.Allow(account.ID)
	}

	for i := range guessesPerDevice + freeGuesses {
		if _, err := s.SignIn(browser.from(request()), "mallory", testPassword, nil); err != nil {
			t.Fatalf("sign-in %d: %v", i+1, err)
		}
	}
	_, err := s.SignIn(browser.from(request()), "mallory", testPassword, nil)
	wantProblem(t, "one more without a proof", err, ErrProofRequired)

	for i := range confirmations {
		if err := s.confirmPassword(t.Context(), account, testPassword); err != nil {
			t.Fatalf("confirmation %d: %v", i+1, err)
		}
	}
	wantProblem(t, "one more confirmation", s.confirmPassword(t.Context(), account, testPassword), ErrTooManyAttempts)
}

// Nobody can take all the slots for returning browsers with their own password.
func TestOneAccountTakesOneSlot(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	account := s.create("mallory")
	browser := s.signIn("mallory")
	hash, err := s.repository.PasswordHash(account.ID)
	if err != nil {
		t.Fatal(err)
	}
	first := s.recognize(browser.from(request()), account, hash)
	if first == nil {
		t.Fatal("the browser is not known")
	}
	if s.recognize(browser.from(request()), account, hash) != nil {
		t.Error("a second attempt at the same time")
	}
	wantProblem(t, "a confirmation at the same time", s.confirmPassword(t.Context(), account, testPassword), ErrTooManyAttempts)
	first.leave()
	if s.recognize(browser.from(request()), account, hash) == nil {
		t.Error("there is no room after the first")
	}
}

// However somebody writes an address, their guesses count for the same login.
func TestSpellingsOfAnAddressShareTheirGuesses(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.create("alice")
	for i, login := range []string{"alice@example.org", "ALICE@Example.org", " alice@EXAMPLE.ORG "} {
		wantProblem(t, login, s.wrong(requestFrom(fmt.Sprintf("198.51.100.%d:1", i)), login, nil), ErrWrongCredentials)
	}
	wantProblem(t, "a fourth guess", s.wrong(requestFrom("198.51.100.9:1"), "alice@example.org", nil), ErrProofRequired)
}

func TestWrongPasswordsTakeNoSlotWhileTheyWait(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	waiting, goOn := make(chan struct{}), make(chan struct{})
	s.sleep = func(time.Duration) {
		close(waiting)
		<-goOn
	}
	solution := s.proofs(1)()
	for range freeGuesses {
		s.freeAttempts.Allow("login alice")
	}
	busyLanes := func() int {
		s.lanes.mu.Lock()
		defer s.lanes.mu.Unlock()
		return len(s.lanes.busy)
	}

	answered := make(chan error, 1)
	go func() { answered <- s.wrong(request(), "alice", &solution) }()
	select {
	case err := <-answered:
		t.Fatalf("answered %v and never waited", err)
	case <-waiting:
	}
	if lanes, slots := busyLanes(), len(s.strangers); lanes != 1 || slots != 0 {
		t.Errorf("a wrong password that waits has %d lanes and %d slots, want a lane alone", lanes, slots)
	}
	close(goOn)
	wantProblem(t, "the guess", <-answered, ErrWrongCredentials)
	if busyLanes() != 0 {
		t.Error("the lane stays closed")
	}
}

func TestKnownBrowsers(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	alice := s.create("alice")
	s.create("bob")
	browser := s.signIn("alice")
	isKnown := func(s *Service, login string, signedIn *SignedIn) bool {
		account, hash, err := s.findLogin(login)
		if err != nil {
			t.Fatal(err)
		}
		return s.deviceOf(cookiesOf(signedIn.from(request()), deviceCookie), account, hash) != ""
	}

	if !isKnown(s.Service, "alice", browser) || !isKnown(s.Service, "alice@example.org", browser) {
		t.Error("the browser is a stranger")
	}
	if isKnown(s.Service, "bob", browser) {
		t.Error("the browser is known to somebody else")
	}
	forged := *browser
	for _, value := range []string{"", ".", "..", alice.ID, alice.ID + "..", strings.Replace(browser.device, ".", ".x", 1), browser.device + "0", alice.ID + ".x." + strings.Repeat("0", 64)} {
		forged.device = value
		if isKnown(s.Service, "alice", &forged) {
			t.Errorf("%q is a known browser", value)
		}
	}

	// It is still known after a restart.
	restarted := New(Deps{Repository: accountrepository.New(s.ds), ConfigRepository: s.config, Guard: s.guard, Mailer: s.mailer, Media: s.media})
	if !isKnown(restarted, "alice", browser) {
		t.Error("a restart made the browser a stranger")
	}

	// Its wrong passwords don't count for others, and are limited.
	for range guessesPerDevice {
		wantProblem(t, "a guess of a known browser", s.wrong(browser.from(request()), "alice", nil), ErrWrongCredentials)
	}
	for range freeGuesses {
		wantProblem(t, "a guess after that", s.wrong(browser.from(request()), "alice", nil), ErrWrongCredentials)
	}
	wantProblem(t, "too many guesses", s.wrong(browser.from(request()), "alice", nil), ErrProofRequired)

	// A new password makes it a stranger, except here.
	changed, err := s.ChangePassword(request(browser.Token), alice, testPassword, "a new password")
	if err != nil {
		t.Fatal(err)
	}
	if isKnown(s.Service, "alice", browser) || !isKnown(s.Service, "alice", changed) {
		t.Error("the browsers known are the same as before the new password")
	}
}

// Visitors that come from a private address which nobody named as a proxy can
// write any address into X-Forwarded-For.
func TestMadeUpAddressesHaveLimitsTogether(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	from := func(i int) *http.Request {
		r := requestFrom("172.17.0.1:40000")
		r.Header.Set("X-Forwarded-For", fmt.Sprintf("203.0.%d.%d", i/250, i%250))
		return r
	}

	signups, questions := 0, 0
	for i := range sharedSignupsPerHour + 20 {
		if allowAll(s.signups, utils.RateLimitKeys(from(i))) {
			signups++
		}
	}
	for i := range sharedQuestionsPerMinute + 20 {
		if s.MayAsk(from(i)) {
			questions++
		}
	}
	if signups != sharedSignupsPerHour || questions != sharedQuestionsPerMinute {
		t.Errorf("%d sign-ups and %d questions were allowed", signups, questions)
	}

	for i := range sharedFreeGuesses {
		if _, err := s.admit(from(i), fmt.Sprintf("somebody%d", i), nil); err != nil {
			t.Fatalf("guess %d: %v", i, err)
		}
	}
	_, err := s.admit(from(9999), "somebody else", nil)
	wantProblem(t, "one more guess", err, ErrProofRequired)
	_, err = s.admit(requestFrom("127.0.0.1:1"), "somebody else", nil)
	wantProblem(t, "somebody else who can't be told apart", err, ErrProofRequired)

	// Nobody is refused for good, and nobody with an address of their own is
	// concerned.
	solution := s.proofs(1)()
	if _, err := s.admit(from(9999), "somebody else", &solution); err != nil {
		t.Errorf("with a proof: %v", err)
	}
	if _, err := s.admit(requestFrom("198.51.100.1:1"), "yet another", nil); err != nil {
		t.Errorf("from a public address: %v", err)
	}
	if !s.MayAsk(requestFrom("198.51.100.1:1")) || !allowAll(s.signups, utils.RateLimitKeys(requestFrom("198.51.100.1:1"))) {
		t.Error("a public address has to do with the limits of others")
	}
}

// Over http another website of the same domain can add its own session to the one
// of a browser. Nobody must end up in the account of somebody else.
func TestPlantedSessions(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.create("alice")
	s.create("mallory")
	alice, again, mallory := s.signIn("alice"), s.signIn("alice"), s.signIn("mallory")
	for name, test := range map[string]struct {
		tokens []string
		want   string
	}{
		"one":              {[]string{alice.Token}, "alice"},
		"a planted one":    {[]string{mallory.Token, alice.Token}, ""},
		"the other way":    {[]string{alice.Token, mallory.Token}, ""},
		"behind junk":      {append(slices.Repeat([]string{"junk"}, 50), alice.Token), "alice"},
		"two of the same":  {[]string{alice.Token, again.Token}, "alice"},
		"nothing but junk": {[]string{"junk"}, ""},
	} {
		got := ""
		if account, _ := s.Authenticate(request(test.tokens...)); account != nil {
			got = account.Username
		}
		if got != test.want {
			t.Errorf("%s: signed in as %q, want %q", name, got, test.want)
		}
	}
}

func TestCookiesOverHTTPS(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.create("alice")
	signedIn := s.signIn("alice")
	overHTTPS := func(names ...string) *http.Request {
		r := requestFrom(testAddress)
		r.Header.Set("X-Forwarded-Proto", "https")
		for _, name := range names {
			r.AddCookie(&http.Cookie{Name: name, Value: signedIn.Token})
		}
		return r
	}

	for _, name := range []string{SessionCookie, hostPrefix + SessionCookie} {
		if name == plugins.SessionCookieName {
			t.Errorf("the sign-in of plugins has the cookie %s too", name)
		}
	}

	w := httptest.NewRecorder()
	signedIn.SetCookies(w, overHTTPS())
	names := map[string]bool{}
	for _, cookie := range w.Result().Cookies() {
		names[cookie.Name] = true
		if !cookie.Secure || !cookie.HttpOnly || cookie.Path != "/" || cookie.Domain != "" || cookie.SameSite != http.SameSiteLaxMode {
			t.Errorf("the cookie is %+v", cookie)
		}
	}
	if len(names) != 2 || !names["__Host-djl_stream_account"] || !names["__Host-djl_stream_device"] {
		t.Errorf("the cookies are %v", names)
	}

	if account, _ := s.Authenticate(overHTTPS("__Host-djl_stream_account")); account == nil {
		t.Error("signed out over https")
	}
	if account, _ := s.Authenticate(overHTTPS("djl_stream_account")); account != nil {
		t.Error("a cookie that anybody on the way could set counts over https")
	}
	overHTTP := request()
	overHTTP.AddCookie(&http.Cookie{Name: "__Host-djl_stream_account", Value: signedIn.Token})
	if account, _ := s.Authenticate(overHTTP); account != nil {
		t.Error("the cookie for https counts over http")
	}
	if account, _ := s.Authenticate(request(signedIn.Token)); account == nil {
		t.Error("signed out over http")
	}

	w = httptest.NewRecorder()
	s.SignOut(w, overHTTPS("__Host-djl_stream_account"))
	if account, _ := s.Authenticate(request(signedIn.Token)); account != nil {
		t.Error("still signed in after signing out")
	}
	for _, cookie := range w.Result().Cookies() {
		if cookie.MaxAge >= 0 || strings.Contains(cookie.Name, "device") {
			t.Errorf("signing out sets %+v", cookie)
		}
	}
}
