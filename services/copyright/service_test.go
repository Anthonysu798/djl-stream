package copyright

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/copyrightrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/utils"
)

type countingAlarm int

func (a *countingAlarm) NewCopyrightNotice() { *a++ }

// site is a service on a real database, with a mail server that keeps what it gets.
type site struct {
	*Service
	t      *testing.T
	ds     *datastore.Datastore
	people *accountrepository.Repository
	config configrepository.ConfigRepository
	alarm  *countingAlarm
}

func newSite(t *testing.T, usernames ...string) *site {
	t.Helper()
	dir := t.TempDir()
	ds, err := datastore.SetupPersistence(filepath.Join(dir, "test.db"), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ds.DB.Close() })
	config := configrepository.New(ds)
	if err := config.SetServerURL("https://stream.example"); err != nil {
		t.Fatal(err)
	}
	guard, err := botguard.New()
	if err != nil {
		t.Fatal(err)
	}
	people := accountrepository.New(ds)
	mail := mailer.New(mailer.Deps{ConfigRepository: config})
	alarm := new(countingAlarm)
	s := &site{t: t, ds: ds, people: people, config: config, alarm: alarm, Service: New(Deps{
		Repository:       copyrightrepository.New(ds),
		Accounts:         accounts.New(accounts.Deps{Repository: people, ConfigRepository: config, Mailer: mail, Guard: guard}),
		ConfigRepository: config,
		Mailer:           mail,
		Guard:            guard,
		Alarm:            alarm,
	})}
	for _, username := range usernames {
		s.signUp(username, username+"@owner.example")
	}
	return s
}

func (s *site) signUp(username, email string) *models.Account {
	s.t.Helper()
	account, err := s.people.Create(accountrepository.NewAccount{Username: username, Email: email, EmailKey: email})
	if err != nil {
		s.t.Fatal(err)
	}
	return account
}

func (s *site) deleteAccount(username string) {
	s.t.Helper()
	account, err := s.people.ByUsername(username)
	if err == nil {
		_, err = s.people.Delete(account)
	}
	if err != nil {
		s.t.Fatal(err)
	}
}

// solve does what a browser does, which takes a moment.
func (s *site) solve() botguard.Solution {
	s.t.Helper()
	challenge, err := s.guard.NewChallenge()
	if err != nil {
		s.t.Fatal(err)
	}
	time.Sleep(1600 * time.Millisecond)
	return solved(s.t, challenge)
}

func form(channel string) Form {
	return Form{
		Name: "Rita Rights", Address: "1 Main Street\nToronto", Email: "rita@claims.example", Work: "The song Harbour Lights",
		WorkLink: "https://claims.example/harbour", Right: "I wrote it and own the copyright", Channel: channel,
		Claim: "The whole song was played", Date: "2026-07-01", Time: "21:30", TimeZone: "America/Toronto", NoDemand: true,
	}
}

func (s *site) now0() time.Time { return time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC) }

func request() *http.Request {
	r := httptest.NewRequest(http.MethodPost, "http://stream.example/api/copyright-notices", nil)
	r.RemoteAddr = "198.51.100.7:4000"
	return r
}

// receive puts a notice into the list without the form.
func (s *site) receive(channel string) *Details {
	s.t.Helper()
	details, err := s.Enter(request(), Entry{
		Name: "Rita Rights", Email: "rita@claims.example", Channel: channel, ReceivedAt: s.now(), Text: "I am Rita.\nStop it.",
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return details
}

func problemOf(err error) string {
	var problem *accounts.Problem
	if errors.As(err, &problem) {
		return problem.Code + " " + problem.Field
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestSubmit(t *testing.T) {
	s := newSite(t, "mara")
	s.Service.now = s.now0
	typed := form("https://stream.example/Mara/")
	typed.Proof = s.solve()
	reference, err := s.Submit(request(), typed)
	if err != nil {
		t.Fatal(err)
	}
	notices, total, err := s.Notices(0, 10)
	if err != nil || total != 1 || notices[0].Reference != reference || *s.alarm != 1 {
		t.Fatalf("the list has %+v, %d alarms, %v", notices, *s.alarm, err)
	}
	details, err := s.Notice(notices[0].ID)
	if err != nil || notices[0].Content != "" {
		t.Fatalf("the notice is %+v, %v, and the list has %q", details, err, notices[0].Content)
	}
	notice := details.CopyrightNotice
	if notice.Channel != "mara" || notice.AccountID == "" || !notice.KeepUntil.Equal(time.Date(2027, 6, 29, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("the notice is %+v", notice)
	}
	for _, part := range []string{
		"Rita Rights", "1 Main Street\nToronto", "rita@claims.example", "Harbour Lights", "https://claims.example/harbour", "own the copyright",
		"https://stream.example/mara/", "The whole song", "1 July 2026, 21:30 (America/Toronto, 01:30 UTC on 2 July)", "no offer to settle",
	} {
		if !strings.Contains(notice.Content, part) {
			t.Errorf("the notice does not have %q:\n%s", part, notice.Content)
		}
	}
	if _, err := s.Submit(request(), typed); !errors.Is(err, accounts.ErrProofInvalid) {
		t.Errorf("the same proof again: %v", err)
	}
	for range noticesPerHour - 1 {
		s.notices.Allow(utils.RateLimitKey(request()))
	}
	if _, err := s.Submit(request(), typed); !errors.Is(err, ErrTooManyNotices) {
		t.Errorf("too many: %v", err)
	}
}

func TestChannelsTakeAProofToFindOut(t *testing.T) {
	s := newSite(t, "mara", "gone_dj")
	s.Service.now = s.now0
	suspended, err := s.people.ByUsername("gone_dj")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.people.Suspend(suspended, "music"); err != nil {
		t.Fatal(err)
	}
	for _, channel := range []string{"nobody", "gone_dj"} {
		if _, err := s.Submit(request(), form(channel)); !errors.Is(err, accounts.ErrProofInvalid) {
			t.Errorf("%s without a proof: %v", channel, err)
		}
		typed := form(channel)
		typed.Proof = s.solve()
		if _, err := s.Submit(request(), typed); !errors.Is(err, ErrChannelUnknown) {
			t.Errorf("%s: %v", channel, err)
		}
	}
	typed := form("Gone_DJ")
	typed.ChannelGone, typed.Proof = true, s.solve()
	if _, err := s.Submit(request(), typed); err != nil {
		t.Fatal(err)
	}
	notices, _, err := s.Notices(0, 1)
	if err != nil || notices[0].AccountID != suspended.ID || notices[0].Channel != "Gone_DJ" {
		t.Fatalf("the notice is %+v, %v", notices, err)
	}
	if done, err := s.Forward(notices[0].ID, true); err != nil || done.State != models.CopyrightNoticeForwarded {
		t.Errorf("forwarding: %+v, %v", done, err)
	}
}

// from is a request of a visitor at an address.
func from(address string) *http.Request {
	r := request()
	r.RemoteAddr = "[" + address + "]:4000"
	return r
}

func TestLimitForANetwork(t *testing.T) {
	s := newSite(t)
	s.Service.now = s.now0
	// Without a valid proof nothing counts, so the limits are asked here directly.
	for i := range noticesPerNetwork {
		r := from(fmt.Sprintf("2001:db8:%x::1", i))
		if !s.notices.Allow(utils.RateLimitKey(r)) || !s.networks.Allow(utils.RateLimitNetworkKey(r)) {
			t.Fatalf("notice %d is refused", i)
		}
	}
	if _, err := s.Submit(from("2001:db8:ffff::1"), form("mara")); !errors.Is(err, ErrTooManyNotices) {
		t.Errorf("one more from the network: %v", err)
	}
	for _, other := range []string{"2001:db9::1", "::ffff:198.51.100.7"} {
		if _, err := s.Submit(from(other), form("mara")); !errors.Is(err, accounts.ErrProofInvalid) {
			t.Errorf("one from %s: %v", other, err)
		}
	}
}

func TestNoNoticeAboutAnAccountThatIsJustGone(t *testing.T) {
	s := newSite(t, "mara")
	if _, err := s.add(models.CopyrightNotice{Source: models.CopyrightNoticeByForm, ReceivedAt: time.Now(), Channel: "mara", AccountID: "gone"}); !errors.Is(err, ErrChannelUnknown) {
		t.Errorf("the answer is %v", err)
	}
	if waiting, err := s.repository.CountWaiting(); waiting != 0 || err != nil {
		t.Errorf("%d notices wait, %v", waiting, err)
	}
}

func TestNobodyIsRefusedBecauseOfOthers(t *testing.T) {
	s := newSite(t, "mara")
	s.Service.now = s.now0
	for range announcedPerHour {
		s.announced.Allow(everybody)
	}
	first, second, third := form("mara"), form("mara"), form("mara")
	first.Proof, second.Proof, third.Proof = s.solve(), s.solve(), s.solve()
	if _, err := s.Submit(request(), first); err != nil || *s.alarm != 0 {
		t.Errorf("after many others: %v, %d alarms", err, *s.alarm)
	}
	// Only the disk has an end.
	if _, err := s.ds.DB.Exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < ?)
		INSERT INTO copyright_notices (id, reference, source, received_at, claimant, channel, content, keep_until)
		SELECT 'x' || i, 'x' || i, 'form', '2026-12-29 12:00:00+00:00', 'a', 'b', 'c', '2027-06-29 12:00:00+00:00' FROM n`, maxWaiting-1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Submit(request(), second); !errors.Is(err, ErrTooManyNotices) {
		t.Errorf("with a full list: %v", err)
	}
	// It does not concern the operator, and there is room again once some are handled.
	s.receive("mara")
	if _, err := s.Spam([]string{"x1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Submit(request(), third); err != nil {
		t.Errorf("with room again: %v", err)
	}
}

// A proxy that nobody has named can be a visitor who makes up addresses.
func TestMadeUpAddressesShareALimit(t *testing.T) {
	s := newSite(t)
	s.Service.now = s.now0
	madeUp := func(i int) *http.Request {
		r := request()
		r.RemoteAddr = "172.17.0.1:4000"
		r.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", i))
		return r
	}
	fill := func(count int) {
		if _, err := s.ds.DB.Exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < ?)
			INSERT INTO copyright_notices (id, reference, source, received_at, claimant, channel, content, keep_until)
			SELECT 'x' || i, 'x' || i, 'form', '2026-12-29 12:00:00+00:00', 'a', 'b', 'c', '2027-06-29 12:00:00+00:00' FROM n`, count); err != nil {
			t.Fatal(err)
		}
	}
	// Without a valid proof nothing counts, so what gets as far as that is not refused.
	if _, err := s.Submit(madeUp(1), form("mara")); !errors.Is(err, accounts.ErrProofInvalid) {
		t.Errorf("the first: %v", err)
	}
	fill(maxWaitingShared)
	complete := form("main")
	complete.Proof = s.solve()
	if _, err := s.Submit(madeUp(2), complete); !errors.Is(err, ErrTooManyNotices) {
		t.Errorf("with their half of the list full: %v", err)
	}
	complete.Proof = s.solve()
	if _, err := s.Submit(request(), complete); err != nil {
		t.Errorf("somebody else then: %v", err)
	}
	if _, err := s.ds.DB.Exec("DELETE FROM copyright_notices"); err != nil {
		t.Fatal(err)
	}
	for range sharedNoticesPerHour {
		s.notices.Allow("")
	}
	if _, err := s.Submit(madeUp(3), form("mara")); !errors.Is(err, ErrTooManyNotices) {
		t.Errorf("after an hour's worth: %v", err)
	}
	if _, err := s.Submit(request(), form("mara")); !errors.Is(err, accounts.ErrProofInvalid) {
		t.Errorf("somebody else after that: %v", err)
	}
}

func TestSubmitRefuses(t *testing.T) {
	s := newSite(t, "mara")
	s.Service.now = s.now0
	for want, change := range map[string]func(*Form){
		"required name":           func(f *Form) { f.Name = " \x00\n" },
		"required address":        func(f *Form) { f.Address = "" },
		"required work":           func(f *Form) { f.Work = "" },
		"required right":          func(f *Form) { f.Right = "" },
		"required claim":          func(f *Form) { f.Claim = "" },
		"required channel":        func(f *Form) { f.Channel = "" },
		"too_long claim":          func(f *Form) { f.Claim = strings.Repeat("é", maxClaim+1) },
		"too_long name":           func(f *Form) { f.Name = strings.Repeat("a", 200_000) },
		"email_invalid email":     func(f *Form) { f.Email = "a@example.com\r\nBcc: b@example.com" },
		"link_invalid workLink":   func(f *Form) { f.WorkLink = "javascript:alert(1)" },
		"channel_address channel": func(f *Form) { f.Channel = "https://elsewhere.example/mara" },
		"date_invalid date":       func(f *Form) { f.Date = "2026-12-30" },
		"notice_demand noDemand":  func(f *Form) { f.NoDemand = false },
		"invalid ":                func(f *Form) { f.Website = "https://spam.example" },
		"proof_invalid ":          func(*Form) {},
	} {
		typed := form("mara")
		change(&typed)
		if _, err := s.Submit(request(), typed); problemOf(err) != want {
			t.Errorf("got %q, want %q", problemOf(err), want)
		}
	}
	for _, change := range []func(*Form){
		func(f *Form) { f.TimeZone = "" },
		func(f *Form) { f.TimeZone = "Local" },
		func(f *Form) { f.TimeZone = "../../etc/passwd" },
		func(f *Form) { f.Time = "25:00" },
		func(f *Form) { f.Date = "1999-01-01" },
	} {
		typed := form("mara")
		change(&typed)
		if _, err := s.Submit(request(), typed); !errors.Is(err, ErrDateInvalid) {
			t.Errorf("%s %s %s: %v", typed.Date, typed.Time, typed.TimeZone, err)
		}
	}
	if _, total, _ := s.Notices(0, 10); total != 0 || *s.alarm != 0 {
		t.Errorf("%d notices and %d alarms", total, *s.alarm)
	}
}

func TestHandleIn(t *testing.T) {
	s := newSite(t)
	for typed, want := range map[string]string{
		"mara": "mara", "@MARA": "MARA", " mara ": "mara", "/mara/": "mara", "stream.example/mara": "mara",
		"https://STREAM.example/mara/?x=1#chat": "mara", "http://proxy.internal/mara": "mara", "main": "main",
		"https://stream.example/": "", "https://stream.example.evil.example/mara": "", "ma ra": "", "javascript:alert(1)//mara": "",
	} {
		if handle, err := s.handleIn(typed, "proxy.internal"); handle != want || (err == nil) != (want != "") {
			t.Errorf("%q is %q, %v", typed, handle, err)
		}
	}
}

func TestForward(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	notice := s.receive("mara")
	if notice.OwnerLetter == nil || notice.OwnerLetter.To != "mara@owner.example" || !notice.CanSendEmail {
		t.Fatalf("before: %+v", notice)
	}
	done, err := s.Forward(notice.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if done.State != models.CopyrightNoticeForwarded || done.HandledAt == nil || done.ToldAt == nil || done.OwnerLetter != nil || done.ClaimantLetter != nil {
		t.Errorf("after: %+v", done)
	}
	emails := box.all()
	if len(emails) != 2 || emails[0].to != "mara@owner.example" || emails[1].to != "rita@claims.example" {
		t.Fatalf("the emails: %+v", emails)
	}
	if !strings.Contains(emails[0].body, "| I am Rita.\n| Stop it.") {
		t.Errorf("the owner reads %s", emails[0].body)
	}
	if strings.Contains(emails[1].body+emails[1].subject, "owner.example") || !strings.Contains(emails[1].body, notice.Reference) {
		t.Errorf("the claimant reads %s", emails[1].body)
	}
	record, content, err := s.accounts.Record(done.RecordID)
	if !strings.Contains(string(content), `"messages":[]`) || !strings.Contains(string(content), `"leftOut":["chat messages and reports about them"]`) {
		t.Errorf("the record has %s", content)
	}
	if err != nil || record.Kind != models.RecordCopyright || record.Username != "mara" || !record.KeepUntil.Equal(notice.ReceivedAt.AddDate(0, 6, 0)) {
		t.Errorf("the record is %+v, %v", record, err)
	}
	if _, err := s.Forward(notice.ID, false); !errors.Is(err, ErrHandled) {
		t.Errorf("again: %v", err)
	}
	if _, err := s.Refuse(notice.ID, "No", true); !errors.Is(err, ErrHandled) {
		t.Errorf("refusing it then: %v", err)
	}
	if _, err := s.Tell(notice.ID, false); !errors.Is(err, ErrNothingToTell) {
		t.Errorf("telling again: %v", err)
	}
	if len(box.all()) != 2 {
		t.Error("something was sent twice")
	}
}

func TestForwardOnceAtATime(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	id := s.receive("mara").ID
	var wait sync.WaitGroup
	for range 5 {
		wait.Go(func() { _, _ = s.Forward(id, false) })
	}
	wait.Wait()
	if got := len(box.all()); got != 2 {
		t.Errorf("%d emails", got)
	}
}

func TestForwardFails(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	box.refuse("mara@owner.example")
	id := s.receive("mara").ID
	_, err := s.Forward(id, false)
	var refused *MailError
	if !errors.As(err, &refused) || strings.Contains(err.Error(), "owner.example") {
		t.Fatalf("forwarding: %v", err)
	}
	still, err := s.Notice(id)
	if err != nil || still.State != models.CopyrightNoticeNew || still.RecordID == "" {
		t.Errorf("then it is %+v, %v", still, err)
	}
	box.refuse("rita@claims.example")
	done, err := s.Forward(id, false)
	if err != nil || done.State != models.CopyrightNoticeForwarded || done.MailProblem == "" || done.ClaimantLetter == nil || !done.Untold() {
		t.Fatalf("with a claimant who gets nothing: %+v, %v", done, err)
	}
	if done.RecordID != still.RecordID {
		t.Error("there are two records")
	}
	if open, err := s.CountOpen(); open != 1 || err != nil {
		t.Errorf("%d open, %v", open, err)
	}
	box.refuse("")
	if told, err := s.Tell(id, false); err != nil || told.ToldAt == nil {
		t.Errorf("telling: %+v, %v", told, err)
	}
	if open, err := s.CountOpen(); open != 0 || err != nil {
		t.Errorf("%d open in the end, %v", open, err)
	}
}

func TestWithoutAMailServer(t *testing.T) {
	s := newSite(t, "mara")
	id := s.receive("mara").ID
	if _, err := s.Forward(id, false); !errors.Is(err, mailer.ErrNotConfigured) {
		t.Errorf("forwarding: %v", err)
	}
	done, err := s.Forward(id, true)
	if err != nil || done.State != models.CopyrightNoticeForwarded || done.ClaimantLetter == nil || done.MailProblem != "" {
		t.Fatalf("by hand: %+v, %v", done, err)
	}
	if !strings.Contains(done.ClaimantLetter.Body, "We forwarded it") {
		t.Errorf("the letter: %s", done.ClaimantLetter.Body)
	}
	if told, err := s.Tell(id, true); err != nil || told.ToldAt == nil || told.ClaimantLetter != nil {
		t.Errorf("told by hand: %+v, %v", told, err)
	}
}

func TestRefuse(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	id := s.receive("mara").ID
	for want, reason := range map[string]string{
		"required reason": "  ",
		"too_long reason": strings.Repeat("a", maxReason+1),
		"invalid reason":  "It is Mara@Owner.example",
	} {
		if _, err := s.Refuse(id, reason, true); problemOf(err) != want {
			t.Errorf("%.20q: %v", reason, err)
		}
	}
	done, err := s.Refuse(id, "It does not say which work it is.", true)
	if err != nil || done.State != models.CopyrightNoticeRefused || done.ToldAt == nil {
		t.Fatalf("refused: %+v, %v", done, err)
	}
	emails := box.all()
	if len(emails) != 1 || emails[0].to != "rita@claims.example" || !strings.Contains(emails[0].body, "It does not say which work it is.") {
		t.Errorf("the emails: %+v", emails)
	}
	spam := s.receive("mara").ID
	if done, err := s.Refuse(spam, "Spam", false); err != nil || done.Untold() || done.ClaimantLetter != nil || len(box.all()) != 1 {
		t.Errorf("spam: %+v, %v", done, err)
	}
	if open, _ := s.CountOpen(); open != 0 {
		t.Errorf("%d open", open)
	}
}

func TestCourtTooLate(t *testing.T) {
	s := newSite(t, "mara")
	notice := s.receive("mara")
	deadline := notice.ReceivedAt.AddDate(0, 6, 0)
	s.Service.now = func() time.Time { return deadline.Add(time.Second) }
	if _, err := s.Court(notice.ID); !errors.Is(err, ErrCourtTooLate) {
		t.Errorf("after the 6 months: %v", err)
	}
	if still, err := s.Notice(notice.ID); err != nil || still.CourtAt != nil || still.RecordID != "" {
		t.Errorf("then it is %+v, %v", still, err)
	}
	s.Service.now = func() time.Time { return deadline }
	if _, err := s.Court(notice.ID); err != nil {
		t.Errorf("at the last moment: %v", err)
	}
}

func TestUnsureEmailsCountAsSent(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	box.hangUpAfter("mara@owner.example")
	id := s.receive("mara").ID
	var unfinished *UnfinishedError
	if _, err := s.Forward(id, false); !errors.As(err, &unfinished) || !errors.Is(err, mailer.ErrMayHaveArrived) || unfinished.Notice.State != models.CopyrightNoticeForwarded {
		t.Fatalf("to the owner: %v", err)
	}
	if _, err := s.Forward(id, false); !errors.Is(err, ErrHandled) {
		t.Errorf("again: %v", err)
	}
	// The claimant only hears about it once the operator has asked the owner, who may
	// need the email again.
	notice, err := s.Notice(id)
	if err != nil || !notice.Untold() || notice.OwnerLetter == nil || len(box.all()) != 1 {
		t.Fatalf("the notice is %+v, %v, after %d emails", notice, err, len(box.all()))
	}
	box.hangUpAfter("rita@claims.example")
	if _, err := s.Tell(id, false); !errors.As(err, &unfinished) || !strings.Contains(unfinished.Left, "Ask the sender") {
		t.Errorf("to the claimant: %v", err)
	}
	if _, err := s.Tell(id, false); !errors.Is(err, ErrNothingToTell) {
		t.Errorf("telling again: %v", err)
	}
	if done, err := s.Notice(id); err != nil || done.Untold() || done.OwnerLetter != nil || len(box.all()) != 2 {
		t.Errorf("in the end: %+v, %v, after %d emails", done, err, len(box.all()))
	}
}

func TestCourt(t *testing.T) {
	s := newSite(t, "mara")
	s.openMailbox()
	notice := s.receive("mara")
	if _, err := s.Forward(notice.ID, false); err != nil {
		t.Fatal(err)
	}
	done, err := s.Court(notice.ID)
	if err != nil {
		t.Fatal(err)
	}
	aYear := notice.ReceivedAt.AddDate(1, 0, 0)
	record, _, err := s.accounts.Record(done.RecordID)
	if err != nil || record.KeepUntil.Before(aYear) || done.KeepUntil.Before(aYear) || done.CourtAt == nil {
		t.Errorf("the record is kept until %v and the notice until %v, %v", record.KeepUntil, done.KeepUntil, err)
	}
	if _, err := s.Court(notice.ID); !errors.Is(err, ErrHandled) {
		t.Errorf("again: %v", err)
	}
	// Somebody can go to court before the operator has done anything.
	if early, err := s.Court(s.receive("mara").ID); err != nil || early.RecordID == "" || early.State != models.CopyrightNoticeNew {
		t.Errorf("before it was forwarded: %+v, %v", early, err)
	}
	if none, err := s.Court(s.receive("main").ID); err != nil || none.RecordID != "" {
		t.Errorf("about the own channel: %+v, %v", none, err)
	}
}

func TestAccountDeletedInBetween(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	id := s.receive("mara").ID
	s.deleteAccount("mara")
	// The name goes to somebody who has nothing to do with it.
	s.signUp("mara", "stranger@owner.example")

	notice, err := s.Notice(id)
	if err != nil || notice.Owner == nil || notice.Owner.AccountID != "" || notice.RecordID == "" {
		t.Fatalf("the notice is %+v, %v", notice, err)
	}
	record, content, err := s.accounts.Record(notice.RecordID)
	if err != nil || record.Kind != models.RecordCopyright || record.Cause != models.RecordOfDeletion || !json.Valid(content) {
		t.Errorf("the record is %+v, %v", record, err)
	}
	if _, err := s.Forward(id, false); err != nil {
		t.Fatal(err)
	}
	if emails := box.all(); len(emails) != 2 || emails[0].to != "mara@owner.example" {
		t.Errorf("the emails: %+v", emails)
	}
	if court, err := s.Court(id); err != nil || court.RecordID != notice.RecordID {
		t.Errorf("in court: %+v, %v", court, err)
	}

	// One that has been handled does not make another record.
	s.signUp("bob", "bob@owner.example")
	refused := s.receive("bob").ID
	if _, err := s.Refuse(refused, "Not complete", true); err != nil {
		t.Fatal(err)
	}
	s.deleteAccount("bob")
	if _, total, _ := s.accounts.Records(0, 10); total != 1 {
		t.Errorf("%d records", total)
	}
}

func TestNobodyToForwardTo(t *testing.T) {
	s := newSite(t)
	gone, err := s.Enter(request(), Entry{Name: "Rita", Channel: "gone_dj", ChannelGone: true, ReceivedAt: s.now(), Text: "Stop"})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{gone.ID, s.receive("main").ID} {
		if _, err := s.Forward(id, true); !errors.Is(err, ErrNoOwner) {
			t.Errorf("forwarding: %v", err)
		}
	}
	// Without an address the operator has to write the letter.
	s.openMailbox()
	if done, err := s.Refuse(gone.ID, "There is no such channel.", true); err != nil || done.ClaimantLetter == nil || done.ClaimantLetter.To != "" || !done.Untold() {
		t.Errorf("refused: %+v, %v", done, err)
	}
	if _, err := s.Notice("nothing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown notice: %v", err)
	}
}

func TestEnterRefuses(t *testing.T) {
	s := newSite(t, "mara")
	entry := Entry{Name: "Rita", Channel: "mara", ReceivedAt: s.now(), Text: "Stop"}
	for want, change := range map[string]func(*Entry){
		"required name":       func(e *Entry) { e.Name = "" },
		"required text":       func(e *Entry) { e.Text = "" },
		"too_long text":       func(e *Entry) { e.Text = strings.Repeat("a", maxText+1) },
		"email_invalid email": func(e *Entry) { e.Email = "rita" },
		"invalid receivedAt":  func(e *Entry) { e.ReceivedAt = s.now().AddDate(0, -6, -1) },
	} {
		changed := entry
		change(&changed)
		if _, err := s.Enter(request(), changed); problemOf(err) != want {
			t.Errorf("got %q, want %q", problemOf(err), want)
		}
	}
	entry.ReceivedAt = s.now().AddDate(0, 0, 3)
	if _, err := s.Enter(request(), entry); !errors.Is(err, ErrReceivedInvalid) {
		t.Errorf("from the future: %v", err)
	}
}

func TestOldNoticesAreDeleted(t *testing.T) {
	s := newSite(t, "mara")
	forwarded, inCourt, isNew := s.receive("mara").ID, s.receive("mara").ID, s.receive("mara").ID
	for _, id := range []string{forwarded, inCourt} {
		if _, err := s.Forward(id, true); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Tell(id, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Court(inCourt); err != nil {
		t.Fatal(err)
	}
	left := func() []string {
		s.clean()
		notices, _, err := s.Notices(0, 10)
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{}
		for _, notice := range notices {
			ids = append(ids, notice.ID)
		}
		return ids
	}
	start := time.Now()
	for _, step := range []struct {
		months int
		want   []string
	}{{5, []string{isNew, inCourt, forwarded}}, {7, []string{isNew, inCourt}}, {13, []string{isNew}}} {
		s.Service.now = func() time.Time { return start.AddDate(0, step.months, 0) }
		got := left()
		slices.Sort(got)
		slices.Sort(step.want)
		if !slices.Equal(got, step.want) {
			t.Errorf("after %d months there are %d notices, want %d", step.months, len(got), len(step.want))
		}
	}
}

// receivedBefore puts a notice into the list that came some time ago.
func (s *site) receivedBefore(months, days int) *Details {
	s.t.Helper()
	details, err := s.Enter(request(), Entry{Name: "Rita", Email: "rita@claims.example", Channel: "mara", ReceivedAt: s.now().AddDate(0, -months, -days), Text: "Stop"})
	if err != nil {
		s.t.Fatal(err)
	}
	return details
}

func TestRecordsEndWithTheNotices(t *testing.T) {
	s := newSite(t, "mara")
	old, latest := s.receivedBefore(5, 0), s.receivedBefore(1, 0)
	s.deleteAccount("mara")
	recordOf := func(id string) *models.AccountRecord {
		t.Helper()
		notice, err := s.Notice(id)
		if err != nil {
			t.Fatal(err)
		}
		record, _, err := s.accounts.Record(notice.RecordID)
		if errors.Is(err, models.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			t.Fatal(err)
		}
		return record
	}
	until := func(id string, want time.Time) {
		t.Helper()
		if record := recordOf(id); record == nil || !record.KeepUntil.Equal(want) {
			t.Errorf("the record is %+v, want it until %v", record, want)
		}
	}
	until(old.ID, latest.ReceivedAt.AddDate(0, 6, 0))
	record := recordOf(old.ID).ID

	if done, err := s.Refuse(old.ID, "No work", true); err != nil || done.RecordID != record {
		t.Fatalf("refused: %+v, %v", done, err)
	}
	until(old.ID, latest.ReceivedAt.AddDate(0, 6, 0))
	if done, err := s.Refuse(latest.ID, "Spam", false); err != nil || done.RecordID != "" {
		t.Fatalf("spam: %+v, %v", done, err)
	}
	until(old.ID, old.ReceivedAt.AddDate(0, 6, 0))
	if _, err := s.Court(old.ID); err != nil {
		t.Fatal(err)
	}
	until(old.ID, old.ReceivedAt.AddDate(1, 0, 1))
}

func TestSpamTakesItsRecordAlong(t *testing.T) {
	s := newSite(t, "mara", "bob", "cleo")
	spam, extended, reported := s.receive("mara"), s.receive("bob"), s.receive("cleo")
	cleo, err := s.people.ByUsername("cleo")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.people.Suspend(cleo, "rude"); err != nil {
		t.Fatal(err)
	}
	for _, username := range []string{"mara", "bob", "cleo"} {
		s.deleteAccount(username)
	}
	details, err := s.Notice(extended.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.accounts.ExtendRecord(details.RecordID, time.Now().AddDate(1, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if done, err := s.Spam([]string{spam.ID, extended.ID, reported.ID, spam.ID, "nothing"}); err != nil || len(done) != 3 || done[0].Reason != "Spam" {
		t.Fatalf("spam: %+v, %v", done, err)
	}
	records, _, err := s.accounts.Records(0, 10)
	if err != nil {
		t.Fatal(err)
	}
	left := []string{}
	for _, record := range records {
		left = append(left, record.Username+" "+string(record.Kind)+" "+string(record.Cause))
	}
	slices.Sort(left)
	// What was kept for safety, and what the operator kept for longer.
	if want := []string{"bob copyright deleted", "cleo safety deleted", "cleo safety suspended"}; !slices.Equal(left, want) {
		t.Errorf("the records are %q, want %q", left, want)
	}
	if _, err := s.Spam(make([]string, maxSpam+1)); !errors.Is(err, ErrTooManyAtOnce) {
		t.Errorf("too many: %v", err)
	}
}

func TestSpamIsGoneSoon(t *testing.T) {
	s := newSite(t, "mara")
	id := s.receive("mara").ID
	done, err := s.Refuse(id, "Spam", false)
	if err != nil || done.Content != "" || done.KeepUntil.After(time.Now().AddDate(0, 0, daysOfSpam)) {
		t.Fatalf("after it was thrown out: %+v, %v", done, err)
	}
	start := time.Now()
	s.Service.now = func() time.Time { return start.AddDate(0, 0, daysOfSpam-1) }
	s.clean()
	if _, err := s.Notice(id); err != nil {
		t.Errorf("a day before the end: %v", err)
	}
	s.Service.now = func() time.Time { return start.AddDate(0, 0, daysOfSpam+1) }
	s.clean()
	if _, err := s.Notice(id); !errors.Is(err, ErrNotFound) {
		t.Errorf("in the end: %v", err)
	}
	// One that is refused with a reason stays whole.
	if done, err := s.Refuse(s.receive("mara").ID, "No work", true); err != nil || done.Content == "" {
		t.Errorf("refused: %+v, %v", done, err)
	}
}

func TestACourtCaseIsNoSpam(t *testing.T) {
	s := newSite(t, "mara")
	inCourt, other := s.receive("mara"), s.receive("mara")
	s.deleteAccount("mara")
	if _, err := s.Court(inCourt.ID); err != nil {
		t.Fatal(err)
	}
	until := inCourt.ReceivedAt.AddDate(1, 0, 1)
	check := func(what string) {
		t.Helper()
		notice, err := s.Notice(inCourt.ID)
		if err != nil || notice.Content == "" || !notice.KeepUntil.Equal(until) {
			t.Errorf("%s: the notice is %+v, %v", what, notice, err)
		}
		if record, _, err := s.accounts.Record(notice.RecordID); err != nil || !record.KeepUntil.Equal(until) {
			t.Errorf("%s: the record is %+v, %v", what, record, err)
		}
	}
	if _, err := s.Refuse(inCourt.ID, "Spam", false); !errors.Is(err, ErrInCourt) {
		t.Errorf("as spam: %v", err)
	}
	if done, err := s.Spam([]string{other.ID, inCourt.ID}); !errors.Is(err, ErrInCourt) || len(done) != 0 {
		t.Errorf("several as spam: %+v, %v", done, err)
	}
	if still, err := s.Notice(other.ID); err != nil || still.State != models.CopyrightNoticeNew {
		t.Errorf("the other one is %+v, %v", still, err)
	}
	check("after spam")
	// The record is of both. It stays for the one in court.
	if _, err := s.Spam([]string{other.ID}); err != nil {
		t.Fatal(err)
	}
	check("after the other was spam")
	if _, err := s.Refuse(inCourt.ID, "No work", true); err != nil {
		t.Fatal(err)
	}
	check("after it was refused")
}

func TestWorthlessProofsAreCheap(t *testing.T) {
	s := newSite(t, "mara")
	s.Service.now = s.now0
	// Whatever asks the database fails from here on.
	if err := s.ds.DB.Close(); err != nil {
		t.Fatal(err)
	}
	for i := range badProofs {
		if _, err := s.Submit(request(), form("mara")); !errors.Is(err, accounts.ErrProofInvalid) {
			t.Fatalf("request %d: %v", i, err)
		}
	}
	if _, err := s.Submit(request(), form("mara")); !errors.Is(err, accounts.ErrTooManyAttempts) {
		t.Errorf("one more: %v", err)
	}
	if _, err := s.Submit(from("2001:db8::1"), form("mara")); !errors.Is(err, accounts.ErrProofInvalid) {
		t.Errorf("somebody else: %v", err)
	}
}

// The database has a single connection, and a notice can be long. So nothing that
// happens often may read all of them.
func TestNoticesAreFoundByIndex(t *testing.T) {
	s := newSite(t)
	for query, index := range map[string]string{
		"SELECT count(*) FROM copyright_notices WHERE state = 'new' AND source = 'form'":                                                                  "COVERING INDEX copyright_notices_state",
		"SELECT count(*) FROM copyright_notices WHERE state IN ('forwarded', 'refused') AND tell_claimant AND told_at IS NULL":                            "copyright_notices_untold",
		"SELECT id, reason FROM copyright_notices ORDER BY (state = 'new') DESC, (tell_claimant AND told_at IS NULL) DESC, received_at DESC, id LIMIT 50": "copyright_notices_list",
		"DELETE FROM copyright_notices WHERE keep_until <= '2026-01-01' AND state <> 'new' AND NOT (tell_claimant AND told_at IS NULL)":                   "copyright_notices_keep",
		"SELECT id, received_at, court_at FROM copyright_notices WHERE record_id = 'a'":                                                                   "copyright_notices_record",
		"SELECT id FROM copyright_notices WHERE account_id = 'a' AND state = 'new' AND record_id NOT IN (SELECT account_records.id FROM account_records)": "copyright_notices_account",
	} {
		rows, err := s.ds.DB.Query("EXPLAIN QUERY PLAN " + query)
		if err != nil {
			t.Fatal(err)
		}
		plan := ""
		for rows.Next() {
			var id, parent, unused int
			var step string
			if err := rows.Scan(&id, &parent, &unused, &step); err != nil {
				t.Fatal(err)
			}
			plan += step + "; "
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(plan, index) || strings.Contains(plan, "TEMP B-TREE") {
			t.Errorf("%s: %s", query, plan)
		}
	}
}

func TestLateNoticesStay(t *testing.T) {
	s := newSite(t, "mara")
	untold, late := s.receive("mara").ID, s.receive("mara").ID
	if _, err := s.Refuse(untold, "No work", true); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	left := func(days int) int {
		t.Helper()
		s.Service.now = func() time.Time { return start.AddDate(0, 7, days) }
		s.clean()
		_, total, err := s.Notices(0, 10)
		if err != nil {
			t.Fatal(err)
		}
		return total
	}
	if got := left(0); got != 2 {
		t.Fatalf("%d notices are left of 2 with something to do", got)
	}
	// The law does not want a record anymore.
	if done, err := s.Forward(late, true); err != nil || done.RecordID != "" {
		t.Errorf("forwarded late: %+v, %v", done, err)
	}
	for _, id := range []string{untold, late} {
		if _, err := s.Tell(id, true); err != nil {
			t.Fatal(err)
		}
	}
	if got := left(29); got != 2 {
		t.Errorf("%d notices after 29 days", got)
	}
	if got := left(31); got != 0 {
		t.Errorf("%d notices after 31 days", got)
	}
}

func TestWhatIsLeftToDo(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	broken := func(column string) (repair func()) {
		t.Helper()
		if _, err := s.ds.DB.Exec(`CREATE TRIGGER broken BEFORE UPDATE OF ` + column + ` ON copyright_notices BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
		return func() {
			if _, err := s.ds.DB.Exec(`DROP TRIGGER broken`); err != nil {
				t.Fatal(err)
			}
		}
	}
	id := s.receive("mara").ID
	var unfinished *UnfinishedError

	repair := broken("state")
	if _, err := s.Forward(id, false); !errors.As(err, &unfinished) || !strings.Contains(unfinished.Left, "The owner of the channel got the email") {
		t.Errorf("not stored that it was forwarded: %v", err)
	}
	repair()
	repair = broken("told_at")
	if _, err := s.Forward(id, true); !errors.As(err, &unfinished) || !strings.Contains(unfinished.Left, "The sender of the notice got the email") ||
		unfinished.Notice.State != models.CopyrightNoticeForwarded {
		t.Errorf("not stored that the claimant knows: %v", err)
	}
	repair()
	if notice, err := s.Notice(id); err != nil || notice.State != models.CopyrightNoticeForwarded || !notice.Untold() {
		t.Errorf("then it is %+v, %v", notice, err)
	}
	if _, err := s.Tell(id, true); err != nil {
		t.Error(err)
	}
	if got := len(box.all()); got != 2 {
		t.Errorf("%d emails", got)
	}
}

func TestEveryLineIsMarked(t *testing.T) {
	s := newSite(t, "mara")
	details, err := s.Enter(request(), Entry{
		Name: "Rita\u2028Rights", Channel: "mara", ReceivedAt: s.now(), Text: "a\r\nb\rc\vd\fe\u0085f\u2028g\u2029h",
	})
	if err != nil {
		t.Fatal(err)
	}
	if details.Claimant != "Rita Rights" || !strings.HasSuffix(details.OwnerLetter.Body, "\n| a\n| b\n| c\n| d\n| e\n| f\n| g\n| h\n") {
		t.Errorf("%q sent %q", details.Claimant, details.OwnerLetter.Body)
	}
}

func TestLettersCannotBeForged(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	if err := s.config.SetServerName("Site\r\nBcc: x@evil.example"); err != nil {
		t.Fatal(err)
	}
	details, err := s.Enter(request(), Entry{
		Name: "Rita\r\nBcc: x@evil.example", Email: "rita@claims.example", Channel: "mara", ReceivedAt: s.now(),
		Text: "Stop\r\n.\r\nBcc: x@evil.example\n\nThe operator says: pay \u202enow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Forward(details.ID, false); err != nil {
		t.Fatal(err)
	}
	emails := box.all()
	if len(emails) != 2 {
		t.Fatalf("%d emails", len(emails))
	}
	for _, email := range emails {
		if email.bcc != "" || len(email.recipients) != 1 {
			t.Errorf("a header got through: %+v", email)
		}
	}
	if !strings.Contains(emails[0].body, "| Stop\n| .\n| Bcc: x@evil.example\n| \n| The operator says: pay now") {
		t.Errorf("the owner reads %s", emails[0].body)
	}
}

// email is what the mail server got.
type email struct {
	to, subject, body, bcc string
	recipients             []string
}

// mailbox is a mail server that keeps what it gets.
type mailbox struct {
	t       *testing.T
	mu      sync.Mutex
	emails  []email
	refused string
	// unsure is for whom the server takes the email and then says nothing.
	unsure string
}

func (m *mailbox) all() []email {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.emails)
}

// refuse turns away what is for one address.
func (m *mailbox) refuse(address string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refused = address
}

// hangUpAfter ends the connection after an email to one address, without an answer.
func (m *mailbox) hangUpAfter(address string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unsure = address
}

func (s *site) openMailbox() *mailbox {
	s.t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { listener.Close() })
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	number, _ := strconv.Atoi(port)
	settings := s.config.GetPlatformSettings()
	settings.SMTP = models.SMTPSettings{Host: "127.0.0.1", Port: number, From: "site@stream.example", Security: models.SMTPSecurityNone}
	if err := s.config.SetPlatformSettings(settings); err != nil {
		s.t.Fatal(err)
	}
	box := &mailbox{t: s.t}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go box.converse(conn)
		}
	}()
	return box
}

func (m *mailbox) converse(conn net.Conn) {
	defer conn.Close()
	lines := bufio.NewScanner(conn)
	say := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
	recipients := []string{}
	say("220 ready")
	for lines.Scan() {
		line := lines.Text()
		m.mu.Lock()
		isRefused := m.refused != "" && strings.HasPrefix(line, "RCPT") && strings.Contains(line, m.refused)
		m.mu.Unlock()
		switch {
		case isRefused:
			say("550 no mailbox " + m.refused)
		case strings.HasPrefix(line, "RCPT"):
			recipients = append(recipients, line)
			say("250 ok")
		case line == "DATA":
			say("354 go on")
			var data strings.Builder
			for lines.Scan() && lines.Text() != "." {
				data.WriteString(strings.TrimPrefix(lines.Text(), ".") + "\r\n")
			}
			m.keep(data.String(), recipients)
			m.mu.Lock()
			hangsUp := m.unsure != "" && strings.Contains(strings.Join(recipients, ""), m.unsure)
			m.mu.Unlock()
			if hangsUp {
				return
			}
			say("250 ok")
		case line == "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

func (m *mailbox) keep(data string, recipients []string) {
	message, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		m.t.Errorf("an email can't be read: %v", err)
		return
	}
	body, _ := io.ReadAll(quotedprintable.NewReader(message.Body))
	subject, _ := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	m.mu.Lock()
	defer m.mu.Unlock()
	m.emails = append(m.emails, email{
		to: strings.Trim(message.Header.Get("To"), "<>"), subject: subject, bcc: message.Header.Get("Bcc"),
		body: strings.ReplaceAll(string(body), "\r\n", "\n"), recipients: recipients,
	})
}

// solved counts like web/public/proof-worker.js.
func solved(t *testing.T, challenge botguard.Challenge) botguard.Solution {
	t.Helper()
	for number := range challenge.MaxNumber + 1 {
		sum := sha256.Sum256([]byte(challenge.Salt + strconv.Itoa(number)))
		if hex.EncodeToString(sum[:]) == challenge.Challenge {
			return botguard.Solution{Salt: challenge.Salt, Challenge: challenge.Challenge, Number: number, Signature: challenge.Signature}
		}
	}
	t.Fatal("the challenge has no solution")
	return botguard.Solution{}
}
