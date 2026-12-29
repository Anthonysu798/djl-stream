package cleanup

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"

	"github.com/Anthonysu798/djl-stream/models"
)

const (
	day = 24 * time.Hour
	// tests look less often, as they go through years.
	testLook = time.Hour
)

// server is a site that the test starts, stops and lets run.
type server struct {
	*site
	// wall is the time of day, and up how long the process has been running.
	wall time.Time
	up   time.Duration
	// on is for how long people could really use the site.
	on time.Duration
}

func newServer(t *testing.T) *server {
	t.Helper()
	s := &server{site: newSite(t), wall: time.Now()}
	s.pause, s.look = 0, testLook
	s.now = func() time.Time { return s.wall }
	s.uptime = func() time.Duration { return s.up }
	return s
}

func (s *server) run(howLong time.Duration) {
	for ; howLong >= testLook; howLong -= testLook {
		s.goOn(testLook)
		s.tick(s.t.Context())
	}
	s.goOn(howLong)
}

func (s *server) goOn(howLong time.Duration) {
	s.up, s.on, s.wall = s.up+howLong, s.on+howLong, s.wall.Add(howLong)
}

// restart stops the server, or it crashes, and starts it again after some time.
func (s *server) restart(crashes bool, off time.Duration) {
	if !crashes {
		s.end()
	}
	s.up, s.counted, s.warned, s.wall = 0, 0, false, s.wall.Add(off)
}

func (s *server) hasUser(id string) bool    { return s.users.GetUserByID(id) != nil }
func (s *server) hasAccount(id string) bool { _, err := s.accounts.ByID(id); return err == nil }

func (s *server) signUp(name string) *models.Account {
	s.t.Helper()
	account := s.sampleAccount(name, 0)
	s.exec("UPDATE accounts SET confirm_by = NULL, confirm_since = NULL WHERE id = ?", account.ID)
	s.sendCode(account)
	return account
}

func (s *server) sendCode(account *models.Account) {
	s.t.Helper()
	if err := s.accounts.StartTimeToConfirm(account, 30*day, 90*day); err != nil {
		s.t.Fatal(err)
	}
}

func (s *server) comeBy(token string) {
	s.t.Helper()
	if s.users.GetUserByToken(token) == nil {
		s.t.Error("a guest who came back is gone")
	}
}

func (s *server) newGuest(name string) (id, token string) {
	s.t.Helper()
	user, token, err := s.users.CreateAnonymousUser(name)
	if err != nil {
		s.t.Fatal(err)
	}
	s.comeBy(token)
	return user.ID, token
}

func TestPeopleGoAfterTheirTime(t *testing.T) {
	s := newServer(t)
	guest, _ := s.newGuest("guest")
	account := s.signUp("alice")
	s.run(30 * day)
	if !s.hasAccount(account.ID) {
		t.Error("alice is gone early")
	}
	s.run(2*day + testLook)
	if s.hasAccount(account.ID) {
		t.Error("alice is still there")
	}
	s.run(58*day - testLook)
	if !s.hasUser(guest) {
		t.Error("the guest is gone early")
	}
	s.run(3 * day)
	if s.hasUser(guest) {
		t.Error("the guest is still there")
	}
}

// Each of these took time from people with the time of day.
func TestOnlyTheTimeOfTheSiteCounts(t *testing.T) {
	for name, happens := range map[string]func(*server){
		"two hours off, again and again": func(s *server) {
			for range 200 {
				s.run(3 * time.Hour)
				s.restart(false, 2*time.Hour)
			}
			s.run(4 * day)
		},
		"47 hours off":   func(s *server) { s.restart(false, 47*time.Hour); s.run(28 * day) },
		"40 days off":    func(s *server) { s.restart(true, 40*day); s.run(28 * day) },
		"47 hours ahead": func(s *server) { s.wall = s.wall.Add(47 * time.Hour); s.run(28 * day) },
		"6 years ahead":  func(s *server) { s.wall = s.wall.Add(6 * 365 * day); s.run(28 * day) },
		"back and forth": func(s *server) {
			s.wall = s.wall.Add(-39 * time.Hour)
			s.run(day)
			s.wall = s.wall.Add(39 * time.Hour)
			s.run(27 * day)
		},
		"paused for long": func(s *server) { s.up += 40 * day; s.wall = s.wall.Add(40 * day); s.run(28 * day) },
	} {
		t.Run(name, func(t *testing.T) {
			s := newServer(t)
			s.run(70 * day)
			guest, _ := s.newGuest("guest")
			s.run(60 * day)
			account := s.signUp("alice")
			s.run(day)
			happens(s)
			if !s.hasUser(guest) || !s.hasAccount(account.ID) {
				t.Errorf("there is the guest: %v, and alice: %v", s.hasUser(guest), s.hasAccount(account.ID))
			}
			// Nobody stays for good because of it.
			s.run(5 * day)
			if s.hasUser(guest) || s.hasAccount(account.ID) {
				t.Errorf("later there is the guest: %v, and alice: %v", s.hasUser(guest), s.hasAccount(account.ID))
			}
		})
	}
}

// person is somebody in the random test.
type person struct {
	name, token string
	account     *models.Account
	// since is what on said when they were last there, or got a code.
	since time.Duration
	// waited is for how long they had codes for other addresses.
	waited time.Duration
	// hasNoCode is set when the mail server refused the last one.
	hasNoCode bool
}

// due is how much time they have.
func (p *person) due() time.Duration {
	if p.account == nil {
		return 90 * day
	}
	return max(0, min(30*day, 90*day-p.waited))
}

func (s *server) hasPerson(id string, p *person) bool {
	if p.account == nil {
		return s.hasUser(id)
	}
	return s.hasAccount(id)
}

func TestNobodyGoesBeforeTheirTime(t *testing.T) {
	for seed := range uint64(12) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			random := rand.New(rand.NewPCG(seed, 16))
			upTo := func(most time.Duration) time.Duration { return time.Duration(random.Int64N(int64(most))) }
			s := newServer(t)
			people := map[string]*person{}
			gone := 0
			look := func(what string) {
				for id, p := range people {
					if s.hasPerson(id, p) {
						continue
					}
					if had := s.on - p.since; p.hasNoCode || had < p.due() {
						t.Fatalf("%s went after %v and not %v, after %s", p.name, had, p.due(), what)
					}
					delete(people, id)
					gone++
				}
			}

			for step := range 400 {
				what := "running"
				switch random.IntN(9) {
				case 0:
					what = "a stop"
					s.restart(false, upTo([]time.Duration{time.Hour, 60 * time.Hour, 60 * day}[random.IntN(3)]))
				case 1:
					what = "a crash"
					s.restart(true, upTo([]time.Duration{time.Hour, 60 * time.Hour, 60 * day}[random.IntN(3)]))
				case 2:
					what = "a clock that was set"
					s.wall = s.wall.Add(upTo([]time.Duration{4 * time.Hour, 4 * day, 800 * day}[random.IntN(3)]) * time.Duration(1-2*random.IntN(2)))
				case 3:
					what = "a pause"
					off := upTo(50 * day)
					s.up, s.wall = s.up+off, s.wall.Add(off)
				case 4:
					name := fmt.Sprintf("guest%d", step)
					id, token := s.newGuest(name)
					people[id] = &person{name: name, token: token, since: s.on}
				case 5:
					name := fmt.Sprintf("account%d", step)
					account := s.signUp(name)
					people[account.ID] = &person{name: name, account: account, since: s.on}
				case 6, 7:
					for id, p := range people {
						// The order of a map is random, and not from the seed. That is fine.
						if p.account == nil {
							s.comeBy(p.token)
						} else {
							email := fmt.Sprintf("%s-%d", p.name, step)
							if err := s.accounts.SetEmail(id, email, email, false); err != nil {
								t.Fatal(err)
							}
							p.account.Email = email
							if !p.hasNoCode {
								p.waited += s.on - p.since
							}
							p.hasNoCode = random.IntN(3) == 0
							if p.hasNoCode {
								if err := s.accounts.StopTimeToConfirm(p.account); err != nil {
									t.Fatal(err)
								}
							} else {
								s.sendCode(p.account)
							}
						}
						p.since = s.on
						break
					}
				}
				s.run(upTo(3 * day))
				look(what)
			}
			if gone == 0 {
				t.Error("nobody went, so this says nothing")
			}
			for _, p := range people {
				if p.hasNoCode {
					s.sendCode(p.account)
					p.since, p.hasNoCode = s.on, false
				}
			}
			s.run(100 * day)
			look("a long time")
			if len(people) > 0 {
				t.Errorf("%d people are left after 100 days", len(people))
			}
		})
	}
}

func TestCleaningIsRemembered(t *testing.T) {
	logged := logtest.NewLocal(log.StandardLogger())
	defer log.StandardLogger().ReplaceHooks(log.LevelHooks{})
	s := newServer(t)
	s.look = lookInterval
	cleaned := func() (at int) {
		if err := s.ds.DB.QueryRow("SELECT COALESCE(cleaned_at, -1) FROM site_clock").Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	on := func(howLong time.Duration) {
		for ; howLong > 0; howLong -= lookInterval {
			s.goOn(lookInterval)
			s.tick(t.Context())
		}
	}
	on(firstWait - lookInterval)
	if cleaned() != -1 {
		t.Error("it did not wait after the start")
	}
	on(lookInterval)
	first := cleaned()
	if first != int(firstWait.Seconds()) {
		t.Errorf("cleaned at %d", first)
	}
	s.restart(false, 0)
	on(day - 2*firstWait)
	if cleaned() != first {
		t.Error("cleaned again on the same day")
	}
	on(2 * firstWait)
	if cleaned() != first+int(day.Seconds()) {
		t.Errorf("cleaned at %d after a day", cleaned())
	}

	// Always started again too soon. The time counts all the same.
	warnings := func() (count int) {
		for _, entry := range logged.AllEntries() {
			if entry.Level == log.WarnLevel && strings.Contains(entry.Message, "not cleaned up for 7 days") {
				count++
			}
		}
		return count
	}
	last := cleaned()
	for range int(7*day/(5*time.Minute)) - 1 {
		s.restart(false, 0)
		on(5 * time.Minute)
	}
	if cleaned() != last || warnings() != 0 {
		t.Errorf("cleaned at %d, and there are %d warnings", cleaned(), warnings())
	}
	s.restart(false, 0)
	on(5 * time.Minute)
	if warnings() != 1 {
		t.Errorf("there are %d warnings", warnings())
	}
	on(5 * time.Minute)
	if cleaned() == last || warnings() != 1 {
		t.Errorf("cleaned at %d, and there are %d warnings", cleaned(), warnings())
	}
}

// Seconds that are lost with every look would add up.
func TestTheClockKeepsUp(t *testing.T) {
	s := newServer(t)
	s.look = lookInterval
	for range 1000 {
		s.goOn(lookInterval + 900*time.Millisecond)
		if _, _, err := s.Service.count(); err != nil {
			t.Fatal(err)
		}
	}
	siteTime, err := s.accounts.SiteTime()
	if behind := s.on - siteTime; err != nil || behind < 0 || behind > 5*time.Second {
		t.Errorf("the clock is %v behind, %v", behind, err)
	}
}

// By mistake a second one can be started on the same data.
func TestTwoServersAreNoFasterThanOne(t *testing.T) {
	s := newServer(t)
	s.look = lookInterval
	other := New(s.Deps)
	// Its clock of the day is a bit ahead.
	other.now = func() time.Time { return s.wall.Add(20 * time.Second) }
	other.uptime = func() time.Duration { return s.up }
	before := s.on
	for range 60 {
		for _, part := range []struct {
			service *Service
			after   time.Duration
		}{{s.Service, 25 * time.Second}, {other, 35 * time.Second}} {
			s.goOn(part.after)
			if _, _, err := part.service.count(); err != nil {
				t.Fatal(err)
			}
		}
	}
	siteTime, err := s.accounts.SiteTime()
	if most := s.on - before + 20*time.Second; err != nil || siteTime > most || siteTime < most/2 {
		t.Errorf("after %v the clock says %v, %v", s.on-before, siteTime, err)
	}
}

func TestAClockThatIsFarAheadDeletesNobody(t *testing.T) {
	s := newServer(t)
	s.run(100 * day)
	guest, _ := s.newGuest("guest")
	account := s.signUp("alice")
	s.run(day)
	s.exec("UPDATE site_clock SET seconds = seconds + ?", (1000 * day).Seconds())
	// These come before anybody notices.
	late, _ := s.newGuest("late")
	bob := s.signUp("bob")
	s.run(26 * day)
	for name, isThere := range map[string]bool{"guest": s.hasUser(guest), "alice": s.hasAccount(account.ID), "late": s.hasUser(late), "bob": s.hasAccount(bob.ID)} {
		if !isThere {
			t.Errorf("%s is gone", name)
		}
	}
	s.run(68 * day)
	if s.hasUser(guest) || s.hasUser(late) || s.hasAccount(account.ID) || s.hasAccount(bob.ID) {
		t.Error("somebody stays for good")
	}
}

func TestAClockAtItsEndCleansNothing(t *testing.T) {
	logged := logtest.NewLocal(log.StandardLogger())
	defer log.StandardLogger().ReplaceHooks(log.LevelHooks{})
	s := newServer(t)
	guest, _ := s.newGuest("guest")
	s.exec("UPDATE site_clock SET seconds = 3000000000")
	s.run(3 * day)
	if !s.hasUser(guest) {
		t.Error("the guest is gone")
	}
	if entries := logged.AllEntries(); len(entries) != 1 || entries[0].Level != log.ErrorLevel {
		t.Errorf("logged %v", entries)
	}
}
