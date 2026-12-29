package safety

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/safetyrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/mailer"
)

type site struct {
	*Service
	ds       *datastore.Datastore
	config   configrepository.ConfigRepository
	accounts *accountrepository.Repository
}

func newSite(t *testing.T) *site {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Each connection to a database in memory gets one of its own.
	ds.DB.SetMaxOpenConns(1)
	config, accounts := configrepository.New(ds), accountrepository.New(ds)
	return &site{ds: ds, config: config, accounts: accounts, Service: New(Deps{
		Repository:       safetyrepository.New(ds),
		Accounts:         accounts,
		ConfigRepository: config,
		Mailer:           mailer.New(mailer.Deps{ConfigRepository: config}),
	})}
}

func TestWhatCanBeBlocked(t *testing.T) {
	for typed, want := range map[string]string{
		"Example.COM":              "example.com",
		" @mail.example.com ":      "mail.example.com",
		"*.example.com":            "example.com",
		"somebody@example.com":     "example.com",
		"bücher.example":           "xn--bcher-kva.example",
		"203.0.113.7":              "203.0.113.7",
		"203.0.113.7/32":           "203.0.113.7",
		"203.0.113.7/24":           "203.0.113.0/24",
		"::ffff:203.0.113.7":       "203.0.113.7",
		"::ffff:203.0.113.0/120":   "203.0.113.0/24",
		"2001:DB8:1:2:3:4:5:6":     "2001:db8:1:2::/64",
		"2001:db8:1::/48":          "2001:db8:1::/48",
		"2001:db8:1:2:3:4:5:6/128": "2001:db8:1:2:3:4:5:6/128",
	} {
		if _, got, err := parseSource(typed); got != want || err != nil {
			t.Errorf("%q is %q, %v, not %q", typed, got, err, want)
		}
	}
	for typed, want := range map[string]error{
		"": ErrSource, "example": ErrSource, "203.0.113": ErrSource, "203.0.113.256": ErrSource, "203.0.113.0/33": ErrSource,
		"exa mple.com": ErrSource, "https://example.com/": ErrSource, "0.0.0.0/0": ErrSourceTooLarge, "10.0.0.0/7": ErrSourceTooLarge, "::/0": ErrSourceTooLarge,
	} {
		if _, got, err := parseSource(typed); !errors.Is(err, want) {
			t.Errorf("%q is %q, %v, not %v", typed, got, err, want)
		}
	}
}

func TestWhoIsKeptOut(t *testing.T) {
	s := newSite(t)
	for _, value := range []string{"spam.example", "203.0.113.0/24", "2001:db8:1:2::1"} {
		if _, err := s.Block(value, "a note"); err != nil {
			t.Fatal(err)
		}
	}
	s.hasProxy = func(network netip.Prefix) bool { return network.Contains(netip.MustParseAddr("172.30.99.3")) }
	if _, err := s.Block("172.30.99.0/24", ""); !errors.Is(err, ErrSourceIsProxy) {
		t.Errorf("blocked the proxy: %v", err)
	}
	if _, err := s.Block("SPAM.example", ""); !errors.Is(err, ErrAlreadyBlocked) {
		t.Errorf("blocked twice: %v", err)
	}
	const free = "a@example.org"
	for _, test := range []struct {
		email, address string
		want           bool
	}{
		{free, "198.51.100.1", true},
		{free, "", true},
		{free, "not an address", true},
		{"a@spam.example", "198.51.100.1", false},
		{"a@Mail.Spam.Example", "198.51.100.1", false},
		{"a@notspam.example", "198.51.100.1", true},
		{"a@spam.example.org", "198.51.100.1", true},
		{free, "203.0.113.99", false},
		{free, "::ffff:203.0.113.99", false},
		{free, "2001:db8:1:2:ffff::1", false},
		{free, "2001:db8:1:3::1", true},
	} {
		if got, err := s.MaySignUp(test.email, test.address); got != test.want || err != nil {
			t.Errorf("%s from %s: %t, %v", test.email, test.address, got, err)
		}
	}

	account, err := s.accounts.Create(accountrepository.NewAccount{Username: "ada", Email: "ada@spam.example", EmailKey: "ada@spam.example"})
	if err != nil {
		t.Fatal(err)
	}
	if allowed, err := s.MayGoLive(account.ID, "198.51.100.1"); allowed || err != nil {
		t.Errorf("may go live: %t, %v", allowed, err)
	}
	if _, err := s.MayGoLive("nobody", ""); err == nil {
		t.Error("nobody may go live")
	}

	blocked, err := s.Blocked()
	if err != nil || len(blocked) != 3 {
		t.Fatalf("blocked = %+v, %v", blocked, err)
	}
	for _, source := range blocked {
		if value, err := s.Unblock(source.ID); value != source.Value || err != nil {
			t.Errorf("unblocked %q, %v", value, err)
		}
	}
	if _, err := s.Unblock(blocked[0].ID); !errors.Is(err, ErrNotBlocked) {
		t.Errorf("unblocked twice: %v", err)
	}
	if allowed, err := s.MayGoLive(account.ID, "203.0.113.99"); !allowed || err != nil {
		t.Errorf("still kept out: %t, %v", allowed, err)
	}
}

func TestActionsAreKeptForAYear(t *testing.T) {
	s := newSite(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	for i, at := range []time.Time{now.AddDate(-1, 0, -1), now.AddDate(0, -11, 0), now} {
		s.now = func() time.Time { return at }
		s.Note(models.AdminAction{Action: models.ActionSuspended, Target: string(rune('a' + i)), Note: "line one\nline\u202e two\x00", IPAddress: "192.0.2.1"})
	}
	if actions, total, err := s.Actions(1, 1); total != 3 || len(actions) != 1 || actions[0].Target != "b" || actions[0].Note != "line one line two" || err != nil {
		t.Errorf("the second page: %d, %+v, %v", total, actions, err)
	}
	s.clean()
	if actions, total, _ := s.Actions(0, 10); total != 2 || actions[0].Target != "c" {
		t.Errorf("after a year: %+v", actions)
	}
}

func TestOldReportsAndAddressesAreForgotten(t *testing.T) {
	s := newSite(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := s.ds.DB.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	const report = "INSERT INTO channel_reports (id, channel_id, reporter_id, reason, created_at, resolved_at) VALUES (?, 'c', '', 'spam', ?, ?)"
	exec(report, "open", now.AddDate(-3, 0, 0), nil)
	exec(report, "handled", now.AddDate(-3, 0, 0), now.AddDate(0, -11, 0))
	exec(report, "handled long ago", now.AddDate(-3, 0, 0), now.AddDate(-1, 0, -1))
	const broadcast = "INSERT INTO broadcasts (id, channel_id, started_at, ended_at, ip_address) VALUES (?, 'c', ?, ?, '203.0.113.7')"
	exec(broadcast, "live", now.AddDate(0, 0, -100), nil)
	exec(broadcast, "recent", now.AddDate(0, 0, -100), now.AddDate(0, 0, -89))
	exec(broadcast, "old", now.AddDate(0, 0, -100), now.AddDate(0, 0, -91))
	s.clean()
	for query, want := range map[string]string{
		"SELECT group_concat(id) FROM (SELECT id FROM channel_reports ORDER BY id)":                   "handled,open",
		"SELECT group_concat(id) FROM (SELECT id FROM broadcasts WHERE ip_address <> '' ORDER BY id)": "live,recent",
		"SELECT count(*) FROM broadcasts": "3",
	} {
		var got string
		if err := s.ds.DB.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Errorf("%s: %q, not %q, %v", query, got, want, err)
		}
	}
}

// mailbox is an SMTP server that takes everything.
type mailbox struct {
	mu     sync.Mutex
	emails []string
}

func (m *mailbox) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.emails)
}

func (s *site) openMailbox(t *testing.T, contact string) *mailbox {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	m := &mailbox{}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go m.converse(conn)
		}
	}()
	settings := models.DefaultPlatformSettings()
	settings.SMTP = models.SMTPSettings{Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, From: "hello@example.com", Security: models.SMTPSecurityNone}
	settings.Operator.Contact = contact
	if err := s.config.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	return m
}

func (m *mailbox) converse(conn net.Conn) {
	defer conn.Close()
	lines := bufio.NewScanner(conn)
	say := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
	say("220 ready")
	for lines.Scan() {
		switch lines.Text() {
		case "DATA":
			say("354 go on")
			var data strings.Builder
			for lines.Scan() && lines.Text() != "." {
				data.WriteString(lines.Text() + "\n")
			}
			m.mu.Lock()
			m.emails = append(m.emails, data.String())
			m.mu.Unlock()
			say("250 ok")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

func eventually(t *testing.T, what string, isSo func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !isSo(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("never happened:", what)
		}
	}
}

// alarmClock stands in for the clock of the alarm. Time only passes when the test
// says so.
type alarmClock struct {
	now   time.Time
	waits []time.Duration
	next  *time.Timer
}

func (s *site) setAlarmClock() *alarmClock {
	c := &alarmClock{now: time.Now()}
	s.now = func() time.Time { return c.now }
	s.alarm.after = func(wait time.Duration, send func()) *time.Timer {
		c.waits = append(c.waits, wait)
		c.next = time.AfterFunc(time.Hour, send)
		return c.next
	}
	return c
}

// ring lets the time pass until the email that waits is sent.
func (c *alarmClock) ring(s *site) {
	s.alarm.mu.Lock()
	defer s.alarm.mu.Unlock()
	c.now = c.now.Add(c.waits[len(c.waits)-1])
	c.next.Reset(0)
}

func TestUrgentReportsAreAnnounced(t *testing.T) {
	s := newSite(t)
	clock := s.setAlarmClock()
	mail := s.openMailbox(t, "operator@example.com")
	if err := s.config.SetServerURL("https://stream.example"); err != nil {
		t.Fatal(err)
	}
	expectWaits := func(what string, want ...time.Duration) {
		t.Helper()
		if !slices.Equal(clock.waits, want) {
			t.Errorf("%s: emails were planned after %v, want %v", what, clock.waits, want)
		}
	}

	s.UrgentReport(true)
	expectWaits("the first report", 0)
	clock.ring(s)
	eventually(t, "the first email", func() bool { return mail.count() == 1 })
	if text := mail.emails[0]; !strings.Contains(text, "operator@example.com") || !strings.Contains(text, "https://stream.example/admin/platform/reports/") {
		t.Errorf("the email: %s", text)
	}

	clock.now = clock.now.Add(time.Minute)
	for range 5 {
		s.UrgentReport(true)
	}
	expectWaits("five more a minute later", 0, alarmPause-time.Minute)
	clock.ring(s)
	eventually(t, "one email for the rest", func() bool { return mail.count() == 2 })

	clock.now = clock.now.Add(alarmPause + time.Minute)
	s.UrgentReport(true)
	expectWaits("a later report", 0, alarmPause-time.Minute, 0)
	clock.ring(s)
	eventually(t, "an email about a later report", func() bool { return mail.count() == 3 })

	s.UrgentReport(true)
	s.alarm.stop()
	if clock.next.Stop() {
		t.Error("an email still waits after the end")
	}
	s.UrgentReport(true)
	expectWaits("a report after the end", 0, alarmPause-time.Minute, 0, alarmPause)
	if got := mail.count(); got != 3 {
		t.Errorf("%d emails in the end", got)
	}
}

// Anybody can make many accounts without a confirmed address.
func TestAFloodDoesNotUseUpTheEmails(t *testing.T) {
	s := newSite(t)
	clock := s.setAlarmClock()
	mail := s.openMailbox(t, "operator@example.com")
	expectWaits := func(what string, want ...time.Duration) {
		t.Helper()
		if !slices.Equal(clock.waits, want) {
			t.Errorf("%s: emails were planned after %v, want %v", what, clock.waits, want)
		}
	}
	s.UrgentReport(false)
	clock.ring(s)
	eventually(t, "the first email", func() bool { return mail.count() == 1 })
	for range 5 {
		s.UrgentReport(false)
	}
	expectWaits("a flood", 0, unconfirmedPause)
	// The real one is not kept waiting with it, and is not announced twice.
	clock.now = clock.now.Add(2 * time.Minute)
	first := clock.next
	s.UrgentReport(true)
	s.UrgentReport(false)
	s.UrgentReport(true)
	expectWaits("a report with a confirmed address", 0, unconfirmedPause, alarmPause-2*time.Minute)
	if first.Stop() {
		t.Error("two emails wait")
	}
	clock.ring(s)
	eventually(t, "an email about it", func() bool { return mail.count() == 2 })
	s.UrgentReport(false)
	expectWaits("the flood goes on", 0, unconfirmedPause, alarmPause-2*time.Minute, unconfirmedPause)
}

func TestNoEmailWithoutAnAddress(t *testing.T) {
	s := newSite(t)
	s.UrgentReport(true)
	for _, contact := range []string{"", "https://example.com/contact"} {
		mail := s.openMailbox(t, contact)
		s.UrgentReport(true)
		time.Sleep(50 * time.Millisecond)
		if mail.count() != 0 || s.alarm.next != nil {
			t.Errorf("an email to %q", contact)
		}
	}
}

func TestCopyrightNoticesAreAnnounced(t *testing.T) {
	s := newSite(t)
	mail := s.openMailbox(t, "operator@example.com")
	if err := s.config.SetServerURL("https://stream.example"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		s.NewCopyrightNotice()
	}
	eventually(t, "an email", func() bool { return mail.count() == 1 })
	if text := mail.emails[0]; !strings.Contains(text, "https://stream.example/admin/platform/copyright/") {
		t.Errorf("the email: %s", text)
	}
	// These have a pause of their own.
	s.UrgentReport(true)
	eventually(t, "an email about a report", func() bool { return mail.count() == 2 })
	s.NewCopyrightNotice()
	time.Sleep(100 * time.Millisecond)
	if got := mail.count(); got != 2 {
		t.Errorf("%d emails within the pause", got)
	}
	s.notices.stop()
}
