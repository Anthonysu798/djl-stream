package cleanup

import (
	"errors"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
)

const day = 24 * time.Hour

// server is a site whose clock the test moves.
type server struct {
	*site
	clock time.Time
}

func newServer(t *testing.T) *server {
	t.Helper()
	s := &server{site: newSite(t), clock: time.Now().UTC().Truncate(time.Second)}
	s.pause = 0
	s.now = func() time.Time { return s.clock }
	return s
}

// start is for the first minutes after the server was started.
func (s *server) start() {
	s.t.Helper()
	s.looks = 0
	s.begin(s.t.Context())
	s.on(usualLook)
}

// on lets the server run for some time.
func (s *server) on(time time.Duration) {
	for range int(time / usualLook) {
		s.clock = s.clock.Add(usualLook)
		s.tick(s.t.Context())
	}
}

// guest was last there some time ago.
func (s *server) guest(name string, ago time.Duration) {
	s.t.Helper()
	s.exec("INSERT INTO users (id, display_name, display_color, last_used) VALUES (?, ?, 1, ?)", name, name, s.clock.Add(-ago))
}

func (s *server) lastUsed(name string) (at time.Time) {
	s.t.Helper()
	if err := s.ds.DB.QueryRow("SELECT last_used FROM users WHERE id = ?", name).Scan(&at); err != nil {
		s.t.Fatalf("%s: %v", name, err)
	}
	return at
}

func (s *server) confirmBy(name string) time.Time {
	s.t.Helper()
	account, err := s.accounts.ByUsername(name)
	if err != nil || account.ConfirmBy == nil {
		s.t.Fatalf("%s: %+v, %v", name, account, err)
	}
	return *account.ConfirmBy
}

func (s *server) expect(when string, guests, accounts int) {
	s.t.Helper()
	if gotGuests, gotAccounts := s.count("users WHERE authenticated_at IS NULL"), s.count("accounts"); gotGuests != guests || gotAccounts != accounts {
		s.t.Errorf("%s: there are %d guests and %d accounts, not %d and %d", when, gotGuests, gotAccounts, guests, accounts)
	}
}

func near(a, b time.Time) bool { return a.Sub(b).Abs() < time.Hour }

func TestFirstRunDeletesWhatIsDue(t *testing.T) {
	s := newServer(t)
	s.guest("old", 200*day)
	s.guest("recent", day)
	s.sampleAccount("late", s.clock.Add(-3*day))
	s.sampleAccount("waiting", s.clock.Add(3*day))
	s.looks = 0
	s.begin(t.Context())
	s.expect("right after the start", 2, 2)
	s.on(usualLook)
	s.expect("some minutes later", 1, 1)
	// After that once a day.
	s.guest("another", 200*day)
	s.on(day - usualLook)
	s.expect("before a day", 2, 1)
	s.on(usualLook)
	s.expect("after a day", 1, 1)
}

func TestTimeWithoutTheServerDoesNotCount(t *testing.T) {
	s := newServer(t)
	s.start()
	s.on(day)
	s.guest("early", 80*day)
	s.guest("late", 10*day)
	s.sampleAccount("early_one", s.clock.Add(2*day))
	s.sampleAccount("late_one", s.clock.Add(20*day))

	// Off for 40 days, or a backup from then.
	off := s.clock
	s.clock = s.clock.Add(40 * day)
	s.guest("new", 0)
	s.sampleAccount("new_one", s.clock.Add(30*day))
	s.start()
	s.expect("after the start", 3, 3)
	if got, want := s.lastUsed("early"), off.Add(-40*day); !near(got, want) {
		t.Errorf("early was there %v, not %v", got, want)
	}
	if got, want := s.confirmBy("early_one"), off.Add(42*day); !near(got, want) {
		t.Errorf("early_one has until %v, not %v", got, want)
	}
	// Nobody gets more than there is at the start.
	if s.lastUsed("new").After(s.clock) || !near(s.confirmBy("new_one"), off.Add(70*day)) {
		t.Errorf("new was there %v, and new_one has until %v", s.lastUsed("new"), s.confirmBy("new_one"))
	}
	s.on(day)
	s.expect("the day after", 3, 3)
	// What was left of their time still counts.
	s.on(3 * day)
	s.expect("after the rest of the 30 days", 3, 2)
	s.on(9 * day)
	s.expect("after the rest of the 90 days", 2, 2)
}

func TestAShortBreakIsNothingSpecial(t *testing.T) {
	s := newServer(t)
	s.start()
	s.guest("old", 200*day)
	s.clock = s.clock.Add(longestGap - usualLook)
	s.start()
	s.expect("after a short break", 0, 0)
}

func TestAClockThatIsAhead(t *testing.T) {
	s := newServer(t)
	s.start()
	s.guest("guest", 50*day)
	s.sampleAccount("waiting", s.clock.Add(10*day))
	right := s.clock

	// The server starts with a wrong clock and goes on for some days.
	s.clock = right.Add(400 * day)
	s.start()
	s.on(3 * day)
	s.expect("with a wrong clock", 1, 1)

	// Somebody corrects it.
	s.clock = right.Add(3 * day)
	s.on(usualLook)
	if s.lastUsed("guest").After(s.clock) || s.confirmBy("waiting").After(s.clock.Add(30*day)) {
		t.Errorf("the guest was there %v, and the account has until %v", s.lastUsed("guest"), s.confirmBy("waiting"))
	}
	s.on(20 * day)
	s.expect("with the right clock", 1, 1)
	// And nothing stays for good because of it.
	s.on(75 * day)
	s.expect("much later", 0, 0)
}

// Some computers don't know the time until they are connected.
func TestAClockThatIsBehind(t *testing.T) {
	s := newServer(t)
	s.start()
	s.guest("old", 50*day)
	right := s.clock

	s.clock = right.Add(-6 * 365 * day)
	s.begin(t.Context())
	s.guest("came meanwhile", 0)
	s.sampleAccount("signed_up", s.clock.Add(30*day))
	s.clock = right
	s.start()
	s.expect("after the clock was set", 2, 1)
	s.on(day)
	s.expect("the day after", 2, 1)
	if !near(s.confirmBy("signed_up"), right.Add(30*day)) {
		t.Errorf("signed_up has until %v", s.confirmBy("signed_up"))
	}

	// Some seconds are no reason to doubt.
	s.guest("gone", 200*day)
	s.clock = s.clock.Add(-time.Minute)
	s.start()
	s.expect("after some seconds", 2, 1)
}

// forgetful can't tell when the server was last on.
type forgetful struct{ Memory }

func (forgetful) GetCleanupSeen() (time.Time, error) { return time.Time{}, errors.New("no") }

type stuck struct{ userrepository.UserRepository }

func (stuck) MoveGuestsOn(time.Duration, time.Time, string, int) (string, error) {
	return "", errors.New("no")
}

func TestNothingIsDeletedInDoubt(t *testing.T) {
	s := newServer(t)
	s.guest("old", 200*day)
	memory := s.Memory
	s.Memory = forgetful{memory}
	s.start()
	s.expect("without a memory", 1, 0)

	// When giving back the time fails, it is done with the next look.
	s.Memory = memory
	s.begin(t.Context())
	s.exec("UPDATE users SET last_used = ?", s.clock.Add(-80*day))
	s.clock = s.clock.Add(40 * day)
	s.Guests = stuck{s.users}
	s.start()
	s.on(day)
	s.expect("without the time back", 1, 0)
	s.Guests = s.users
	s.on(day)
	s.expect("with the time back", 1, 0)
	if ago := s.clock.Sub(s.lastUsed("old")); ago > 82*day || ago < 78*day {
		t.Errorf("the guest was there %v ago", ago)
	}
}
