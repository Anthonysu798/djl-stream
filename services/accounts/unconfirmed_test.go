package accounts

import (
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/services/botguard"
)

func confirmForm(name string, proof botguard.Solution) SignUp {
	return SignUp{Username: name, Email: name + "@example.org", Password: testPassword, AcceptTerms: true, Proof: proof}
}

// late is when the time to confirm is over for everybody who signed up just now. The
// clock of the site stands still here.
const late = confirmWithin + confirmGrace

// createWaiting makes an account whose address has to be confirmed.
func (s *site) createWaiting(username string) *models.Account {
	s.t.Helper()
	account := s.create(username)
	s.exec("UPDATE accounts SET has_to_confirm = 1, confirm_since = 0, confirm_by = ? WHERE id = ?", confirmWithin.Seconds(), account.ID)
	account, err := s.repository.ByID(account.ID)
	if err != nil {
		s.t.Fatal(err)
	}
	return account
}

// again returns an account as it is now.
func (s *site) again(account *models.Account) *models.Account {
	s.t.Helper()
	account, err := s.repository.ByID(account.ID)
	if err != nil {
		s.t.Fatal(err)
	}
	return account
}

func (s *site) removeUnconfirmed(now time.Duration) int {
	s.t.Helper()
	ids, err := s.Unconfirmed(now, 100)
	if err != nil {
		s.t.Fatal(err)
	}
	removed := 0
	for _, id := range ids {
		account, err := s.RemoveUnconfirmed(id, now)
		if err != nil {
			s.t.Fatal(err)
		}
		if account != nil {
			removed++
		}
	}
	return removed
}

func TestUnconfirmedAccountsAreDeletedAfterTheirTime(t *testing.T) {
	s := newSiteWithEmail(t)
	proof := s.proofs(2)
	signedUp, err := s.SignUp(request(), confirmForm("alice", proof()))
	if err != nil {
		t.Fatal(err)
	}
	s.takeOne("alice@example.org")
	account := s.again(signedUp.Account)
	if by := s.ConfirmBy(account); by == nil || time.Until(*by).Round(time.Hour) != confirmWithin {
		t.Fatalf("alice has to confirm by %v", by)
	}
	// The last day counts as a whole.
	if removed := s.removeUnconfirmed(late - time.Minute); removed != 0 {
		t.Errorf("deleted %d too early", removed)
	}
	if removed := s.removeUnconfirmed(late); removed != 1 {
		t.Errorf("deleted %d", removed)
	}
	if found, _ := s.Authenticate(signedUp.from(request())); found != nil {
		t.Error("alice is still signed in")
	}
	s.take()
	// The name and the address are free.
	if _, err := s.SignUp(requestFrom("198.51.100.1:1"), confirmForm("alice", proof())); err != nil {
		t.Errorf("the next alice: %v", err)
	}
}

func TestConfirmingKeepsAnAccountForGood(t *testing.T) {
	s := newSiteWithEmail(t)
	for name, confirm := range map[string]func(*models.Account) error{
		"code": func(a *models.Account) error { return s.repository.SetEmail(a.ID, a.Email, a.Email, true) },
		"password": func(a *models.Account) error {
			return s.repository.SetPassword(a, "another hash", true)
		},
		// It was confirmed once, and the next address was not.
		"address": func(a *models.Account) error {
			if err := s.repository.SetEmail(a.ID, a.Email, a.Email, true); err != nil {
				return err
			}
			return s.repository.SetEmail(a.ID, "next@example.org", "next@example.org", false)
		},
	} {
		account := s.createWaiting(name + "_user")
		if err := confirm(account); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	other := s.createWaiting("other")
	ids, err := s.Unconfirmed(late, 100)
	if err != nil || len(ids) != 1 || ids[0] != other.ID {
		t.Errorf("%v are to be deleted, %v", ids, err)
	}

	// Somebody can confirm the address after the list was made.
	if err := s.repository.SetEmail(other.ID, other.Email, other.Email, true); err != nil {
		t.Fatal(err)
	}
	if removed, err := s.RemoveUnconfirmed(other.ID, late); removed != nil || err != nil {
		t.Errorf("removed %v, %v", removed, err)
	}
	if _, err := s.repository.ByID(other.ID); err != nil {
		t.Errorf("other is gone: %v", err)
	}
}

// Nobody can confirm anything while an account is suspended.
func TestRestoredAccountsGetTheirTimeAgain(t *testing.T) {
	s := newSiteWithEmail(t)
	account := s.createWaiting("alice")
	if err := s.Suspend(account, "spam"); err != nil {
		t.Fatal(err)
	}
	// The record of it would keep the account.
	if _, err := s.repository.DeleteExpiredRecords(time.Now().AddDate(1, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if removed := s.removeUnconfirmed(late); removed != 0 {
		t.Errorf("deleted %d while suspended", removed)
	}
	if err := s.Restore(account.ID); err != nil {
		t.Fatal(err)
	}
	if removed := s.removeUnconfirmed(late); removed != 0 {
		t.Errorf("deleted %d after it was restored", removed)
	}
}

func TestUnconfirmedAccountsThatStay(t *testing.T) {
	s := newSiteWithEmail(t)
	now := time.Now().UTC()
	reporter := s.createVerified("reporter")
	channel := func(a *models.Account) string {
		id, err := s.ChannelID(a.ID)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	for name, keep := range map[string]func(*models.Account){
		"streamed": func(a *models.Account) {
			s.exec("INSERT INTO broadcasts (id, channel_id, started_at) VALUES ('b', ?, ?)", channel(a), now)
		},
		"was_live": func(a *models.Account) {
			s.exec("UPDATE channels SET last_live_at = ? WHERE account_id = ?", now, a.ID)
		},
		"suspended": func(a *models.Account) {
			if err := s.Suspend(a, "spam"); err != nil {
				t.Fatal(err)
			}
		},
		// The record of the suspension is still there.
		"restored": func(a *models.Account) {
			if err := s.Suspend(a, "spam"); err != nil {
				t.Fatal(err)
			}
			if err := s.Restore(a.ID); err != nil {
				t.Fatal(err)
			}
		},
		"reported": func(a *models.Account) {
			s.exec("INSERT INTO channel_reports (id, channel_id, reporter_id, reason, created_at, resolved_at) VALUES ('r1', ?, ?, 'spam', ?, ?)", channel(a), reporter.ID, now, now)
		},
		"wrote_something": func(a *models.Account) {
			s.exec("INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, created_at, message_id) VALUES ('r3', ?, ?, ?, 'spam', ?, 'm')", channel(reporter), a.ID, reporter.ID, now)
		},
		"has_reported": func(a *models.Account) {
			s.exec("INSERT INTO channel_reports (id, channel_id, reporter_id, reason, created_at) VALUES ('r2', ?, ?, 'spam', ?)", channel(reporter), a.ID, now)
		},
		"recorded": func(a *models.Account) {
			if _, err := s.KeepRecord(a.ID, models.RecordCopyright, ""); err != nil {
				t.Fatal(err)
			}
		},
		"moderates_main": func(a *models.Account) {
			if err := s.users.SetModerator(a.UserID, true); err != nil {
				t.Fatal(err)
			}
		},
		"moderates": func(a *models.Account) {
			s.exec("INSERT INTO channel_moderators (channel_id, account_id, created_at) VALUES (?, ?, ?)", channel(reporter), a.ID, now)
		},
		"has_a_notice": func(a *models.Account) {
			s.exec("INSERT INTO copyright_notices (id, reference, source, received_at, claimant, channel, account_id, content, keep_until) VALUES ('n', 'CN-1', 'form', ?, 'Rita', 'has_a_notice', ?, '-', ?)", now, a.ID, now)
		},
		// From before this version.
		"older": func(a *models.Account) {
			s.exec("UPDATE accounts SET has_to_confirm = 0, confirm_by = NULL WHERE id = ?", a.ID)
		},
	} {
		keep(s.createWaiting(name))
	}
	s.createWaiting("nobody")
	if removed := s.removeUnconfirmed(late); removed != 1 {
		t.Errorf("deleted %d", removed)
	}
	if _, total, err := s.List(accountrepository.Filter{Limit: 100}); err != nil || total != 13 {
		t.Errorf("%d accounts are left, %v", total, err)
	}
}

func TestNobodyIsDeletedWithoutEmail(t *testing.T) {
	s := newSite(t)
	signedUp, err := s.SignUp(request(), confirmForm("alice", s.proofs(1)()))
	if err != nil {
		t.Fatal(err)
	}

	// Bob signed up when there was a mail server.
	bob := s.createWaiting("bob")
	if removed := s.removeUnconfirmed(late); removed != 0 {
		t.Errorf("deleted %d", removed)
	}
	if removed, err := s.RemoveUnconfirmed(bob.ID, late); removed != nil || err != nil {
		t.Errorf("removed %v, %v", removed, err)
	}
	if kept, err := s.KeepWithoutEmail(100); kept != 1 || err != nil {
		t.Errorf("%d stay, %v", kept, err)
	}
	// Also when there is one again.
	settings := models.DefaultPlatformSettings()
	settings.SMTP = models.SMTPSettings{Host: "127.0.0.1", Port: 25, From: "hello@example.com", Security: models.SMTPSecurityNone}
	if err := s.config.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	for _, account := range []*models.Account{signedUp.Account, bob} {
		s.noteCodeSent(account, true)
		if until := s.again(account).ConfirmBy; until != nil {
			t.Errorf("%s has to confirm by %v", account.Username, until)
		}
	}
	carol := s.createWaiting("carol")
	if kept, err := s.KeepWithoutEmail(100); kept != 0 || err != nil {
		t.Errorf("%d stay with a mail server, %v", kept, err)
	}
	if ids, err := s.Unconfirmed(late, 100); err != nil || len(ids) != 1 || ids[0] != carol.ID {
		t.Errorf("%v are to be deleted, %v", ids, err)
	}
}

// The time only runs while people can get a code.
func TestTimeStartsWhenTheMailServerTakesACode(t *testing.T) {
	for name, breakIt := range map[string]func(*site) (repair func()){
		"refuses": func(s *site) func() {
			s.mailbox.refusal = func(string) string { return "550 no" }
			return func() { s.mailbox.refusal = nil }
		},
		"down": func(s *site) func() {
			works := s.config.GetPlatformSettings()
			down := works
			// Nothing listens there.
			down.SMTP.Port = 1
			s.setPlatform(down)
			return func() { s.setPlatform(works) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSiteWithEmail(t)
			repair := breakIt(s)
			signedUp, err := s.SignUp(request(), confirmForm("alice", s.proofs(1)()))
			if err != nil {
				t.Fatal(err)
			}
			sendAgain := func() *models.Account {
				t.Helper()
				// A code can be replaced after a minute.
				s.exec("DELETE FROM account_codes")
				if err := s.ResendVerification(signedUp.Account); err != nil {
					t.Fatal(err)
				}
				s.running.Wait()
				return s.again(signedUp.Account)
			}
			s.running.Wait()
			if until := s.again(signedUp.Account).ConfirmBy; until != nil {
				t.Errorf("after the sign-up the time ends %v", until)
			}
			if until := sendAgain().ConfirmBy; until != nil {
				t.Errorf("after another try the time ends %v", until)
			}
			if removed := s.removeUnconfirmed(late); removed != 0 {
				t.Error("alice was deleted, and never got a code")
			}

			repair()
			first := sendAgain().ConfirmBy
			if first == nil || *first != confirmWithin {
				t.Fatalf("the time ends %v", first)
			}
			s.exec("UPDATE site_clock SET seconds = 1000")
			if again := sendAgain().ConfirmBy; again == nil || *again != *first {
				t.Errorf("another code moved the end from %v to %v", first, again)
			}

			// It breaks again before alice could use the code.
			repair = breakIt(s)
			if until := sendAgain().ConfirmBy; until != nil {
				t.Errorf("without a code the time ends %v", until)
			}
			repair()
			if until := sendAgain().ConfirmBy; until == nil || *until != confirmWithin+1000*time.Second || s.removeUnconfirmed(late+time.Hour) != 1 {
				t.Error("alice got a code and was not deleted")
			}
		})
	}
}

func TestTimeStartsAnewWithAnotherAddress(t *testing.T) {
	s := newSiteWithEmail(t)
	before := s.createWaiting("alice")
	if err := s.repository.SetEmail(before.ID, "next@example.org", "next@example.org", false); err != nil {
		t.Fatal(err)
	}
	// An email to the address of before is no code for this one.
	s.noteCodeSent(before, true)
	after := s.again(before)
	if after.ConfirmBy != nil {
		t.Errorf("the time ends %v", after.ConfirmBy)
	}
	s.noteCodeSent(after, true)
	if s.again(before).ConfirmBy == nil {
		t.Error("the time did not start")
	}
}

func (s *site) setPlatform(settings models.PlatformSettings) {
	s.t.Helper()
	if err := s.config.SetPlatformSettings(settings); err != nil {
		s.t.Fatal(err)
	}
}

// Somebody could go on without an address that is theirs by changing it.
func TestChangingTheAddressDoesNotGoOnForever(t *testing.T) {
	const day = 24 * time.Hour
	s := newSiteWithEmail(t)
	account := s.createWaiting("alice")
	at := func(when time.Duration) { s.exec("UPDATE site_clock SET seconds = ?", when.Seconds()) }
	change := func(email string) {
		t.Helper()
		if err := s.repository.SetEmail(account.ID, email, email, false); err != nil {
			t.Fatal(err)
		}
		account = s.again(account)
	}
	expect := func(want time.Duration) {
		t.Helper()
		account = s.again(account)
		if account.ConfirmBy == nil || *account.ConfirmBy != want {
			t.Errorf("alice has until %v, not %v", account.ConfirmBy, want)
		}
	}
	expect(30 * day)
	for i, step := range []struct{ when, until time.Duration }{{29 * day, 59 * day}, {58 * day, 88 * day}, {87 * day, 90 * day}, {89 * day, 90 * day}, {91 * day, 91 * day}} {
		at(step.when)
		change("a" + string(rune('0'+i)) + "@example.org")
		s.noteCodeSent(account, true)
		expect(step.until)
	}

	// The time before the first code does not count.
	bob := s.create("bob")
	s.exec("UPDATE accounts SET has_to_confirm = 1 WHERE id = ?", bob.ID)
	at(500 * day)
	if err := s.repository.SetEmail(bob.ID, "c@example.org", "c@example.org", false); err != nil {
		t.Fatal(err)
	}
	account = s.again(bob)
	s.noteCodeSent(account, true)
	expect(530 * day)

	// Nor does the time in which no code can be sent, however long that is.
	at(520 * day)
	s.noteCodeSent(account, false)
	at(800 * day)
	s.noteCodeSent(account, true)
	expect(830 * day)

	// But an address that is refused now and then does not go around the end.
	change("refused@example.org")
	s.noteCodeSent(account, false)
	change("d@example.org")
	s.noteCodeSent(account, true)
	expect(830 * day)
	for _, step := range []struct{ when, until time.Duration }{{825 * day, 855 * day}, {850 * day, 870 * day}, {869 * day, 870 * day}} {
		at(step.when)
		change("refused@example.org")
		s.noteCodeSent(account, false)
		change("d@example.org")
		s.noteCodeSent(account, true)
		expect(step.until)
	}
}
