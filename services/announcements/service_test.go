package announcements

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/announcementrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/mailer"
)

// mailbox takes emails, except those that answer has an error for.
type mailbox struct {
	sync.Mutex
	off    bool
	got    []string
	body   string
	answer func(to string) error
	// arrived gets every address, once per email.
	arrived chan string
}

func (m *mailbox) Enabled() bool { return !m.off }

func (m *mailbox) Send(to, _, body string) error {
	m.Lock()
	defer m.Unlock()
	var err error
	if m.answer != nil {
		err = m.answer(to)
	}
	if err == nil || errors.Is(err, mailer.ErrMayHaveArrived) {
		m.got = append(m.got, to)
		m.body = body
	}
	select {
	case m.arrived <- to:
	default:
	}
	return err
}

func (m *mailbox) addresses() []string {
	m.Lock()
	defer m.Unlock()
	return slices.Sorted(slices.Values(m.got))
}

type site struct{}

func (site) GetServerURL() string { return "https://live.example.com" }
func (site) GetPlatformSettings() models.PlatformSettings {
	return models.PlatformSettings{Operator: models.PlatformOperator{Name: "Example Inc.", Contact: "help@example.com"}}
}

type setup struct {
	accounts *accountrepository.Repository
	mail     *mailbox
	// idle is a service that was not started.
	idle  func() *Service
	start func() *Service
}

// newSetup has people "p0" and so on with a confirmed address, one without, and
// one who is suspended.
func newSetup(t *testing.T, people int) *setup {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ds.DB.SetMaxOpenConns(1)
	accounts := accountrepository.New(ds)
	add := func(name string, confirmed bool) *models.Account {
		email := name + "@example.org"
		account, err := accounts.Create(accountrepository.NewAccount{Username: name, Email: email, EmailKey: email, PasswordHash: "-"})
		if err == nil && confirmed {
			err = accounts.SetEmail(account.ID, email, email, true)
		}
		if err != nil {
			t.Fatal(err)
		}
		return account
	}
	for i := range people {
		add(fmt.Sprintf("p%d", i), true)
	}
	add("unconfirmed", false)
	if err := accounts.Suspend(add("suspended", true), "spam"); err != nil {
		t.Fatal(err)
	}

	mail := &mailbox{arrived: make(chan string, 100)}
	idle := func() *Service {
		s := New(Deps{Repository: announcementrepository.New(ds), Mailer: mail, Site: site{}, SiteName: func() string { return "Example" }})
		s.hour = time.Second
		return s
	}
	return &setup{accounts: accounts, mail: mail, idle: idle, start: func() *Service {
		s := idle()
		if err := s.Start(context.Background()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Stop(context.Background()) })
		return s
	}}
}

func draft(perHour int) announcementrepository.Draft {
	return announcementrepository.Draft{Subject: "New terms", Body: "They change on 1 March.", PerHour: perHour, PerDay: 1000}
}

func waitFor(t *testing.T, s *Service, id string, state announcementrepository.State) *announcementrepository.Announcement {
	t.Helper()
	for range 500 {
		announcement, err := s.Repository.ByID(id)
		if err != nil {
			t.Fatal(err)
		}
		if announcement.State == state {
			return announcement
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("it never was %s", state)
	return nil
}

func names(people int) []string {
	list := make([]string, 0, people)
	for i := range people {
		list = append(list, fmt.Sprintf("p%d@example.org", i))
	}
	slices.Sort(list)
	return list
}

func TestEverybodyGetsOneAcrossARestart(t *testing.T) {
	setup := newSetup(t, 12)
	s := setup.start()
	audience, err := s.Audience()
	if err != nil || audience != (announcementrepository.Audience{Active: 12, Suspended: 1, Unconfirmed: 1}) {
		t.Errorf("the audience is %+v, %v", audience, err)
	}

	announcement, err := s.Begin(draft(40))
	if err != nil || announcement.Waiting != 12 {
		t.Fatalf("got %+v, %v", announcement, err)
	}
	if _, err := s.Begin(draft(40)); !errors.Is(err, announcementrepository.ErrBusy) {
		t.Errorf("a second one at the same time: %v", err)
	}
	for range 4 {
		<-setup.mail.arrived
	}
	s.Stop(context.Background())
	before := len(setup.mail.addresses())
	time.Sleep(100 * time.Millisecond)
	if got := len(setup.mail.addresses()); got != before || got >= 12 {
		t.Errorf("%d emails after the end, %d before", got, before)
	}

	s = setup.start()
	done := waitFor(t, s, announcement.ID, announcementrepository.Done)
	if got := setup.mail.addresses(); !slices.Equal(got, names(12)) {
		t.Errorf("these got one: %v", got)
	}
	if done.Sent != 12 || done.Waiting+done.Failed+done.Unsure != 0 || done.EndedAt == nil {
		t.Errorf("at the end there is %+v", done)
	}
	for _, part := range []string{"They change on 1 March.", "Example https://live.example.com", "Example Inc.", "not advertising"} {
		if !strings.Contains(setup.mail.body, part) {
			t.Errorf("%q is not in %q", part, setup.mail.body)
		}
	}
}

func TestPaceIsKeptAcrossARestart(t *testing.T) {
	setup := newSetup(t, 3)
	s := setup.start()
	s.hour = 1000 * time.Hour
	if _, err := s.Begin(draft(1)); err != nil {
		t.Fatal(err)
	}
	<-setup.mail.arrived
	s.Stop(context.Background())
	s = New(s.Deps)
	if wait, busy := s.step(); !busy || wait < 59*time.Minute || len(setup.mail.addresses()) != 1 {
		t.Errorf("after a restart it waits for %v, %v, and %d got one", wait, busy, len(setup.mail.addresses()))
	}
}

func TestClockThatIsSetBackHoldsUpNothing(t *testing.T) {
	setup := newSetup(t, 2)
	clock := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	s := setup.idle()
	s.now = func() time.Time { return clock }
	if _, err := s.Begin(draft(1)); err != nil {
		t.Fatal(err)
	}
	s.step()
	clock = clock.Add(-48 * time.Hour)
	if s.step(); len(setup.mail.addresses()) != 2 {
		t.Errorf("%d got one after the clock was set back", len(setup.mail.addresses()))
	}
}

func TestLimitOfTheDay(t *testing.T) {
	setup := newSetup(t, 7)
	clock := time.Date(2026, 12, 31, 22, 0, 0, 0, time.UTC)
	restarted := func() *Service {
		s := setup.idle()
		s.now = func() time.Time { return clock }
		return s
	}
	// sendUntilItWaits returns how long it waits then.
	sendUntilItWaits := func(s *Service) time.Duration {
		t.Helper()
		for range 20 {
			wait, busy := s.step()
			if !busy {
				return 0
			}
			if wait > time.Second {
				return wait
			}
			clock = clock.Add(wait)
		}
		t.Fatal("it never waits")
		return 0
	}

	first := draft(3600)
	first.PerDay = 3
	announcement, err := restarted().Begin(first)
	if err != nil || announcement.PausedUntil != nil {
		t.Fatalf("got %+v, %v", announcement, err)
	}
	midnight := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for range 2 {
		s := restarted()
		if wait := sendUntilItWaits(s); wait != longestSleep || len(setup.mail.addresses()) != 3 {
			t.Errorf("it waits %v after %d", wait, len(setup.mail.addresses()))
		}
		latest, err := s.Latest()
		if err != nil || latest[0].PausedUntil == nil || !latest[0].PausedUntil.Equal(midnight) || latest[0].State != announcementrepository.Sending {
			t.Errorf("it says %+v, %v", latest[0], err)
		}
	}

	// Another one on the same day shares the limit.
	s := restarted()
	if _, err := s.Halt(announcement.ID); err != nil {
		t.Fatal(err)
	}
	second, err := s.Begin(first)
	if err != nil || second.PausedUntil == nil {
		t.Errorf("a second one says %+v, %v", second, err)
	}
	if _, err := s.Halt(second.ID); err != nil {
		t.Fatal(err)
	}
	// A higher limit counts at once, on top of what was sent already.
	if _, err := s.Resume(announcement.ID, 3600, 4); err != nil {
		t.Fatal(err)
	}
	if sendUntilItWaits(s); len(setup.mail.addresses()) != 4 {
		t.Errorf("%d got one with a limit of 4", len(setup.mail.addresses()))
	}

	clock = midnight
	if wait := sendUntilItWaits(restarted()); wait != 0 || !slices.Equal(setup.mail.addresses(), names(7)) {
		t.Errorf("on the next day it waits %v, and these got one: %v", wait, setup.mail.addresses())
	}
}

func TestListIsDeletedAndTheNumbersStay(t *testing.T) {
	setup := newSetup(t, 3)
	setup.mail.answer = func(to string) error {
		if to == "p1@example.org" {
			return errors.New("no")
		}
		return nil
	}
	s := setup.start()
	announcement, err := s.Begin(draft(3600))
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, s, announcement.ID, announcementrepository.Done)
	person, err := setup.accounts.ByUsername("p1")
	if err != nil {
		t.Fatal(err)
	}
	deliveries := func() []announcementrepository.Delivery {
		t.Helper()
		found, err := s.Deliveries(person.ID)
		if err != nil {
			t.Fatal(err)
		}
		return found
	}

	s.now = func() time.Time { return time.Now().Add(listKept - time.Hour) }
	s.clean()
	if got := deliveries(); len(got) != 1 || got[0].Outcome != announcementrepository.Failed || got[0].Subject != "New terms" {
		t.Errorf("before the end there is %+v", got)
	}
	s.now = func() time.Time { return time.Now().Add(listKept + time.Hour) }
	s.clean()
	s.clean()
	if got := deliveries(); len(got) != 0 {
		t.Errorf("after the end there is %+v", got)
	}
	old, err := s.Repository.ByID(announcement.ID)
	if err != nil || !old.Over || old.Sent != 2 || old.Failed != 1 || old.State != announcementrepository.Done || len(old.Failures) != 0 {
		t.Errorf("after the end it is %+v, %v", old, err)
	}
	if _, err := s.Resume(announcement.ID, 60, 60); !errors.Is(err, announcementrepository.ErrOver) {
		t.Errorf("going on after the end: %v", err)
	}
}

func TestSuspendedPeopleOnlyWhenAskedFor(t *testing.T) {
	setup := newSetup(t, 1)
	s := setup.start()
	all := draft(3600)
	all.IncludeSuspended = true
	announcement, err := s.Begin(all)
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, s, announcement.ID, announcementrepository.Done)
	if got := setup.mail.addresses(); !slices.Equal(got, []string{"p0@example.org", "suspended@example.org"}) {
		t.Errorf("these got one: %v", got)
	}
}

func TestWhoLeavesInTheMeantimeGetsNone(t *testing.T) {
	setup := newSetup(t, 3)
	s := setup.idle()
	announcement, err := s.Repository.Add(draft(3600))
	if err != nil {
		t.Fatal(err)
	}
	suspended, _ := setup.accounts.ByUsername("p0")
	deleted, _ := setup.accounts.ByUsername("p1")
	if err := setup.accounts.Suspend(suspended, "spam"); err != nil {
		t.Fatal(err)
	}
	if _, err := setup.accounts.Delete(deleted); err != nil {
		t.Fatal(err)
	}
	s = setup.start()
	done := waitFor(t, s, announcement.ID, announcementrepository.Done)
	if got := setup.mail.addresses(); !slices.Equal(got, []string{"p2@example.org"}) || done.Sent != 1 || done.Waiting != 0 {
		t.Errorf("these got one: %v, and there is %+v", got, done)
	}
}

func TestOnlySureFailuresAreTriedAgain(t *testing.T) {
	setup := newSetup(t, 4)
	setup.mail.answer = func(to string) error {
		switch to {
		case "p1@example.org":
			return errors.New("the SMTP server answered 550: no")
		case "p2@example.org":
			return mailer.ErrMayHaveArrived
		}
		return nil
	}
	s := setup.start()
	announcement, err := s.Begin(draft(3600))
	if err != nil {
		t.Fatal(err)
	}
	done := waitFor(t, s, announcement.ID, announcementrepository.Done)
	if done.Sent != 2 || done.Failed != 1 || done.Unsure != 1 || len(done.Failures) != 2 {
		t.Errorf("there is %+v", done)
	}

	setup.mail.Lock()
	setup.mail.answer = nil
	setup.mail.Unlock()
	if _, err := s.Resume(announcement.ID, 3600, 1000); err != nil {
		t.Fatal(err)
	}
	done = waitFor(t, s, announcement.ID, announcementrepository.Done)
	if got := setup.mail.addresses(); !slices.Equal(got, names(4)) || done.Sent != 3 || done.Unsure != 1 || done.Failed != 0 {
		t.Errorf("these got one: %v, and there is %+v", got, done)
	}
}

func TestInterruptedEmailIsNotSentAgain(t *testing.T) {
	setup := newSetup(t, 3)
	s := setup.idle()
	announcement, err := s.Repository.Add(draft(3600))
	if err != nil {
		t.Fatal(err)
	}
	// The server was killed right after this.
	interrupted, err := s.Repository.Next(announcement.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	s = setup.start()
	done := waitFor(t, s, announcement.ID, announcementrepository.Done)
	if got := setup.mail.addresses(); len(got) != 2 || slices.Contains(got, interrupted.Email) {
		t.Errorf("these got one: %v, without %s", got, interrupted.Email)
	}
	if done.Sent != 2 || done.Unsure != 1 || !done.Failures[0].Unsure {
		t.Errorf("there is %+v", done)
	}
}

func TestStopsWhenTheMailServerFails(t *testing.T) {
	setup := newSetup(t, 12)
	setup.mail.answer = func(string) error { return errors.New("the SMTP server answered 451: daily limit") }
	s := setup.start()
	announcement, err := s.Begin(draft(3600))
	if err != nil {
		t.Fatal(err)
	}
	stopped := waitFor(t, s, announcement.ID, announcementrepository.Stopped)
	if stopped.Failed != failuresInARow || stopped.Waiting != 12-failuresInARow || !strings.Contains(stopped.Problem, "daily limit") {
		t.Errorf("there is %+v", stopped)
	}

	setup.mail.Lock()
	setup.mail.answer = nil
	setup.mail.Unlock()
	if _, err := s.Resume(announcement.ID, 3600, 1000); err != nil {
		t.Fatal(err)
	}
	waitFor(t, s, announcement.ID, announcementrepository.Done)
	if got := setup.mail.addresses(); !slices.Equal(got, names(12)) {
		t.Errorf("these got one: %v", got)
	}
}

func TestOperatorStops(t *testing.T) {
	setup := newSetup(t, 5)
	s := setup.start()
	announcement, err := s.Begin(draft(2))
	if err != nil {
		t.Fatal(err)
	}
	<-setup.mail.arrived
	halted, err := s.Halt(announcement.ID)
	if err != nil || halted.State != announcementrepository.Stopped || halted.Problem != "" {
		t.Errorf("after stopping there is %+v, %v", halted, err)
	}
	time.Sleep(700 * time.Millisecond)
	if got := setup.mail.addresses(); len(got) != 1 {
		t.Errorf("these got one: %v", got)
	}
}

func TestBadDrafts(t *testing.T) {
	setup := newSetup(t, 1)
	s := setup.start()
	for field, change := range map[string]func(*announcementrepository.Draft){
		"subject": func(d *announcementrepository.Draft) { d.Subject = "a\nBcc: b@example.org" },
		"body":    func(d *announcementrepository.Draft) { d.Body = " \n" },
		"perHour": func(d *announcementrepository.Draft) { d.PerHour = 0 },
		"perDay":  func(d *announcementrepository.Draft) { d.PerDay = 0 },
	} {
		bad := draft(60)
		change(&bad)
		var problem *Problem
		if _, err := s.Begin(bad); !errors.As(err, &problem) || problem.Field != field {
			t.Errorf("%s: %v", field, err)
		}
	}
	setup.mail.off = true
	if _, err := s.Begin(draft(60)); !errors.Is(err, mailer.ErrNotConfigured) {
		t.Errorf("without a mail server: %v", err)
	}
	if _, err := s.Resume("nothing", 60, 60); !errors.Is(err, mailer.ErrNotConfigured) {
		t.Errorf("resuming without a mail server: %v", err)
	}
}
