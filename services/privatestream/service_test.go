package privatestream

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/plugins"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	testPassword      = "a family password"
	testAdminPassword = "the admin password"
	visitorAddress    = "203.0.113.7:4000"
)

func pointer[T any](value T) *T { return &value }

func newRepository(t *testing.T) configrepository.ConfigRepository {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repository := configrepository.New(ds)
	if err := repository.SetAdminPassword(testAdminPassword); err != nil {
		t.Fatal(err)
	}
	return repository
}

func newService(t *testing.T, repository configrepository.ConfigRepository) *Service {
	t.Helper()
	s := New(Deps{ConfigRepository: repository, HasAdminSession: func(*http.Request) bool { return false }})
	s.delay = 0
	return s
}

func newPrivate(t *testing.T) *Service {
	t.Helper()
	s := newService(t, newRepository(t))
	if err := s.Update(Change{Enabled: pointer(true), Password: pointer(testPassword)}); err != nil {
		t.Fatal(err)
	}
	return s
}

func request(cookies ...*http.Cookie) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/hls/stream.m3u8", nil)
	r.RemoteAddr = visitorAddress
	for _, cookie := range cookies {
		r.AddCookie(cookie)
	}
	return r
}

func signIn(t *testing.T, a *Access, password string) []*http.Cookie {
	t.Helper()
	session, err := a.SignIn(request(), password)
	if err != nil {
		t.Fatal(err)
	}
	return cookiesOf(a, session, request(), false)
}

func cookiesOf(a *Access, session string, r *http.Request, embedded bool) []*http.Cookie {
	w := httptest.NewRecorder()
	a.Remember(w, r, session, embedded)
	return w.Result().Cookies()
}

func TestPublicStreamAdmitsEveryone(t *testing.T) {
	s := newService(t, newRepository(t))
	if s.Enabled() || !s.Access().Admits(request()) {
		t.Fatal("a new server is private")
	}
}

func TestPasswordIsNeededAndKeptAsHash(t *testing.T) {
	repository := newRepository(t)
	s := newService(t, repository)

	if err := s.Update(Change{Enabled: pointer(true)}); !errors.Is(err, ErrPasswordNeeded) {
		t.Fatalf("private without a password: %v", err)
	}
	for _, password := range []string{"", "short", "       x       ", strings.Repeat("x", maxPasswordLength+1)} {
		if err := s.Update(Change{Enabled: pointer(true), Password: &password}); !errors.Is(err, ErrPasswordLength) {
			t.Errorf("password %q: %v", password, err)
		}
	}
	if s.Enabled() {
		t.Fatal("a refused change was kept")
	}

	if err := s.Update(Change{Enabled: pointer(true), Password: pointer(testPassword)}); err != nil {
		t.Fatal(err)
	}
	saved, err := repository.GetPrivateStream()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(saved.PasswordHash, "$2") {
		t.Fatalf("saved %q, which is not a bcrypt hash", saved.PasswordHash)
	}
}

func TestSignInLetsTheBrowserIn(t *testing.T) {
	s := newPrivate(t)
	a := s.Access()

	if a.Admits(request()) {
		t.Fatal("a visitor got in without the password")
	}
	if _, err := a.SignIn(request(), "wrong password"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	// A phone adds the space.
	cookies := signIn(t, a, testPassword+" ")
	if !a.Admits(request(cookies...)) {
		t.Fatal("the cookie does not let its browser in")
	}

	// The saved settings know it after a restart.
	restarted := newService(t, s.configRepository)
	if !restarted.Access().Admits(request(cookies...)) {
		t.Fatal("a restart signed everybody out")
	}
}

func TestForgedSessions(t *testing.T) {
	a := newPrivate(t).Access()
	in := time.Now().Add(time.Hour).Unix()

	for name, token := range map[string]string{
		"empty":           "",
		"garbage":         "a.b",
		"another key":     plugins.SignSession([]byte("another key"), PasswordSession, in),
		"no key":          plugins.SignSession(nil, PasswordSession, in),
		"expired":         plugins.SignSession(a.settings.SessionKey, PasswordSession, time.Now().Add(-time.Minute).Unix()),
		"another purpose": plugins.SignSession(a.settings.SessionKey, "someone", in),
		"no guest link":   plugins.SignSession(a.settings.SessionKey, models.PrivateStream{GuestKey: "x"}.GuestSession(), in),
	} {
		for _, cookie := range []string{sessionCookieName, embedCookieName, plugins.SessionCookieName} {
			if a.Admits(request(&http.Cookie{Name: cookie, Value: token})) {
				t.Errorf("%s in %s lets a visitor in", name, cookie)
			}
		}
	}
}

func TestWhatSignsEverybodyOut(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Service) error
		signOut bool
	}{
		{"a new password", func(s *Service) error { return s.Update(Change{Password: pointer("another password")}) }, true},
		{"the same password again", func(s *Service) error { return s.Update(Change{Password: pointer(testPassword)}) }, true},
		{"off and on", func(s *Service) error {
			return errors.Join(s.Update(Change{Enabled: pointer(false)}), s.Update(Change{Enabled: pointer(true)}))
		}, true},
		{"on while it is on", func(s *Service) error { return s.Update(Change{Enabled: pointer(true)}) }, false},
		{"showing the live state", func(s *Service) error { return s.Update(Change{ShowLiveState: pointer(true)}) }, false},
		{"a first guest link", func(s *Service) error { return s.MakeGuestLink() }, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newPrivate(t)
			before := s.Access()
			cookies := signIn(t, before, testPassword)

			if err := tc.change(s); err != nil {
				t.Fatal(err)
			}
			if got := !s.Access().Admits(request(cookies...)); got != tc.signOut {
				t.Errorf("signed out: %v, want %v", got, tc.signOut)
			}
			if got := before.Context().Err() != nil; got != tc.signOut {
				t.Errorf("connections ended: %v, want %v", got, tc.signOut)
			}
			if s.Access().Context().Err() != nil {
				t.Error("new connections end at once")
			}
		})
	}
}

func TestGoingPrivateEndsOpenConnections(t *testing.T) {
	s := newService(t, newRepository(t))
	public := s.Access()
	if err := s.Update(Change{Enabled: pointer(true), Password: pointer(testPassword)}); err != nil {
		t.Fatal(err)
	}
	if public.Context().Err() == nil {
		t.Fatal("whoever was connected still is")
	}
}

func TestEndConnectionsSignsNobodyOut(t *testing.T) {
	s := newPrivate(t)
	before := s.Access()
	cookies := signIn(t, before, testPassword)
	s.EndConnections()
	if before.Context().Err() == nil {
		t.Error("whoever was connected still is")
	}
	if s.Access().Context().Err() != nil || !s.Access().Admits(request(cookies...)) {
		t.Error("they can't come back")
	}
}

func TestGuestLink(t *testing.T) {
	s := newPrivate(t)
	if _, err := s.Access().SignInAsGuest(""); !errors.Is(err, ErrGuestLinkEnded) {
		t.Fatalf("an empty key without a link: %v", err)
	}
	if err := s.MakeGuestLink(); err != nil {
		t.Fatal(err)
	}

	family := signIn(t, s.Access(), testPassword)
	key := s.Settings().GuestKey
	session, err := s.Access().SignInAsGuest(key)
	if err != nil {
		t.Fatal(err)
	}
	guest := cookiesOf(s.Access(), session, request(), false)
	if !s.Access().Admits(request(guest...)) {
		t.Fatal("the guest link does not let anyone in")
	}
	if _, err := s.Access().SignIn(request(), key); !errors.Is(err, ErrWrongPassword) {
		t.Fatal("the key of the link works as the password")
	}

	// In this order: once there is no link, another one has no guests to end.
	for _, void := range []struct {
		name string
		do   func() error
	}{{"another link", s.MakeGuestLink}, {"no link", s.RemoveGuestLink}} {
		name := void.name
		connected := s.Access().Context()
		if err := void.do(); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Access().SignInAsGuest(key); !errors.Is(err, ErrGuestLinkEnded) {
			t.Errorf("%s: the link still works: %v", name, err)
		}
		if s.Access().Admits(request(guest...)) {
			t.Errorf("%s: a guest is still in", name)
		}
		if connected.Err() == nil {
			t.Errorf("%s: a guest is still connected", name)
		}
		if !s.Access().Admits(request(family...)) {
			t.Errorf("%s: signed out people who know the password", name)
		}
		key = s.Settings().GuestKey
	}

	if err := s.MakeGuestLink(); err != nil {
		t.Fatal(err)
	}
	if err := s.Update(Change{Password: pointer("another password")}); err != nil {
		t.Fatal(err)
	}
	if s.Settings().GuestKey != "" {
		t.Error("a new password keeps the guest link")
	}
}

func TestCookies(t *testing.T) {
	a := newPrivate(t).Access()
	overTLS := request()
	overTLS.Header.Set("X-Forwarded-Proto", "https")

	tests := []struct {
		name     string
		r        *http.Request
		embedded bool
		want     map[string]http.SameSite
		secure   bool
	}{
		{"http", request(), false, map[string]http.SameSite{sessionCookieName: http.SameSiteLaxMode}, false},
		{"http, embedded", request(), true, map[string]http.SameSite{sessionCookieName: http.SameSiteLaxMode}, false},
		{"https", overTLS, false, map[string]http.SameSite{sessionCookieName: http.SameSiteLaxMode}, true},
		{"https, embedded", overTLS, true, map[string]http.SameSite{
			sessionCookieName: http.SameSiteLaxMode, embedCookieName: http.SameSiteNoneMode,
		}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cookies := cookiesOf(a, PasswordSession, tc.r, tc.embedded)
			if len(cookies) != len(tc.want) {
				t.Fatalf("got %d cookies, want %d", len(cookies), len(tc.want))
			}
			for _, cookie := range cookies {
				if !cookie.HttpOnly || cookie.Path != "/" || cookie.Domain != "" || cookie.Secure != tc.secure || cookie.SameSite != tc.want[cookie.Name] {
					t.Errorf("cookie %s", cookie)
				}
				if cookie.Partitioned != (cookie.Name == embedCookieName) {
					t.Errorf("partitioned: %s", cookie)
				}
				if !a.Admits(request(cookie)) {
					t.Errorf("%s does not let its browser in", cookie.Name)
				}
			}
		})
	}
}

func TestBasicAuth(t *testing.T) {
	a := newPrivate(t).Access()
	for _, tc := range []struct {
		user, password string
		want           bool
	}{
		{"viewer", testPassword, true},
		{"", testPassword, true},
		{"admin", testAdminPassword, true},
		{"admin", testPassword, true},
		{"viewer", testAdminPassword, false},
		{"viewer", "", false},
	} {
		// Twice, as the second time takes the short way.
		for range 2 {
			r := request()
			r.SetBasicAuth(tc.user, tc.password)
			if got := a.Admits(r); got != tc.want {
				t.Errorf("%q with %q gets in: %v, want %v", tc.user, tc.password, got, tc.want)
			}
		}
	}
}

func TestGuessesAreLimitedAndRightPasswordsAreNot(t *testing.T) {
	a := newPrivate(t).Access()
	from := func(address string) *http.Request {
		r := request()
		r.RemoteAddr = address
		return r
	}

	// A class behind one address signs in at the same moment.
	var class sync.WaitGroup
	for range 2 * wrongPasswordsPerAddress {
		class.Go(func() {
			if _, err := a.SignIn(from(visitorAddress), testPassword); err != nil {
				t.Errorf("the right password: %v", err)
			}
		})
	}
	class.Wait()

	for i := range wrongPasswordsPerAddress {
		if _, err := a.SignIn(from(visitorAddress), "wrong password"); !errors.Is(err, ErrWrongPassword) {
			t.Fatalf("guess %d: %v", i, err)
		}
	}
	// From here on not even the right password gets an answer, on any way in: it
	// would tell a guesser that it is right.
	if _, err := a.SignIn(from(visitorAddress), testPassword); !errors.Is(err, ErrTooManyGuesses) {
		t.Errorf("over the limit: %v", err)
	}
	player := from(visitorAddress)
	player.SetBasicAuth("viewer", testPassword)
	if a.Admits(player) {
		t.Error("Basic Auth is a way around the limit")
	}
	if _, err := a.SignIn(from("198.51.100.4:4000"), testPassword); err != nil {
		t.Errorf("another address: %v", err)
	}
}

func TestAdminGetsIn(t *testing.T) {
	s := newPrivate(t)
	s.hasAdminSession = func(*http.Request) bool { return true }
	if !s.Access().Admits(request()) {
		t.Fatal("the admin needs the password")
	}
}

type brokenRepository struct {
	configrepository.ConfigRepository
}

func (brokenRepository) GetPrivateStream() (models.PrivateStream, error) {
	return models.PrivateStream{}, errors.New("the disk is broken")
}

func TestUnreadableSettingsKeepEverybodyOut(t *testing.T) {
	a := newService(t, brokenRepository{newRepository(t)}).Access()
	if !a.Private() || a.Admits(request()) {
		t.Fatal("a stream with unreadable settings is public")
	}
	r := request(&http.Cookie{Name: sessionCookieName, Value: plugins.SignSession(nil, PasswordSession, time.Now().Add(time.Hour).Unix())})
	if a.Admits(r) {
		t.Fatal("a session signed with an empty key gets in")
	}
	if _, err := a.SignIn(request(), ""); err == nil {
		t.Fatal("an empty password gets in")
	}
}

// A sibling domain can set a cookie of the same name for this one, and a browser
// may send it first.
func TestAnotherCookieOfTheSameNameHidesNothing(t *testing.T) {
	a := newPrivate(t).Access()
	real := signIn(t, a, testPassword)[0]
	for _, name := range []string{sessionCookieName, embedCookieName} {
		planted := &http.Cookie{Name: name, Value: "planted"}
		session := &http.Cookie{Name: name, Value: real.Value}
		if !a.Admits(request(planted, planted, session)) {
			t.Errorf("a planted %s signs its browser out", name)
		}
		if a.Admits(request(planted, planted)) {
			t.Errorf("a planted %s lets its browser in", name)
		}
	}
}

// Docker Desktop and rootless containers make every visitor come from a private
// address. Without a proxy, each of them can write any other in the header.
func TestMadeUpAddressesDoNotBringMoreGuesses(t *testing.T) {
	for _, peer := range []string{"172.17.0.1:4000", "127.0.0.1:4000", "[fd00::1]:4000"} {
		t.Run(peer, func(t *testing.T) {
			a := newPrivate(t).Access()
			signIn(t, a, testPassword)
			answered := 0
			for i := range 2 * wrongPasswordsShared {
				r := request()
				r.RemoteAddr = peer
				r.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.%d.%d", i/250, i%250+1))
				if _, err := a.SignIn(r, "guess "+strconv.Itoa(i)); errors.Is(err, ErrWrongPassword) {
					answered++
				}
			}
			if answered != wrongPasswordsShared {
				t.Errorf("%d guesses were answered, want %d", answered, wrongPasswordsShared)
			}
		})
	}
}

// A player sends the password with every segment, while somebody guesses with
// all the processing power there is for that.
func TestProvenPasswordDoesNotWaitBehindGuesses(t *testing.T) {
	s := newPrivate(t)
	a := s.Access()
	player := request()
	player.SetBasicAuth("viewer", testPassword)
	if !a.Admits(player) {
		t.Fatal("the player does not get in")
	}

	for range checksAtOnce {
		s.checks <- struct{}{}
	}
	admitted := make(chan bool, 1)
	go func() { admitted <- a.Admits(player) }()
	select {
	case ok := <-admitted:
		if !ok {
			t.Error("the player was turned away")
		}
	case <-time.After(20 * time.Second):
		t.Error("the player waits")
	}
}

// The short way for a proven password must not answer guesses before they count.
func TestGuessesSentAtOnceAreCounted(t *testing.T) {
	for _, user := range []string{"viewer", adminUser} {
		t.Run(user, func(t *testing.T) {
			s := newPrivate(t)
			a := s.Access()
			signIn(t, a, testPassword)

			var answered atomic.Int32
			var guesses sync.WaitGroup
			for i := range 4 * wrongPasswordsPerAddress {
				guesses.Go(func() {
					r := request()
					r.SetBasicAuth(user, "guess "+strconv.Itoa(i))
					hashes := []string{a.settings.PasswordHash}
					if user == adminUser {
						hashes = append(hashes, s.configRepository.GetAdminPassword())
					}
					if errors.Is(s.checkPassword(r, "guess "+strconv.Itoa(i), hashes...), ErrWrongPassword) {
						answered.Add(1)
					}
				})
			}
			guesses.Wait()
			if got := answered.Load(); got > wrongPasswordsPerAddress {
				t.Errorf("%d guesses were answered, want at most %d", got, wrongPasswordsPerAddress)
			}
		})
	}
}

// The admin password is not known yet when the other one is.
func TestRightPasswordsNeverCount(t *testing.T) {
	a := newPrivate(t).Access()
	signIn(t, a, testPassword)
	for range wrongPasswordsPerAddress + 5 {
		r := request()
		r.SetBasicAuth(adminUser, testAdminPassword)
		if !a.Admits(r) {
			t.Fatal("the admin was turned away")
		}
	}
	if a.service.guesses.Exhausted(utils.RateLimitKey(request())) {
		t.Error("right passwords used up the limit")
	}
}
