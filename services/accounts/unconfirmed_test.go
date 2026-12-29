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

// late is when the time to confirm is over for everybody who signed up just now.
func late() time.Time {
	return time.Now().Add(confirmWithin + confirmGrace + time.Hour)
}

// createWaiting makes an account whose address has to be confirmed.
func (s *site) createWaiting(username string) *models.Account {
	s.t.Helper()
	account := s.create(username)
	s.exec("UPDATE accounts SET confirm_by = ? WHERE id = ?", time.Now().UTC().Add(confirmWithin), account.ID)
	account, err := s.repository.ByID(account.ID)
	if err != nil {
		s.t.Fatal(err)
	}
	return account
}

func (s *site) removeUnconfirmed(now time.Time) int {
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
	account := signedUp.Account
	if account.ConfirmBy == nil || time.Until(*account.ConfirmBy).Round(time.Hour) != confirmWithin {
		t.Fatalf("alice has to confirm by %v", account.ConfirmBy)
	}
	// The last day counts as a whole.
	if removed := s.removeUnconfirmed(account.ConfirmBy.Add(confirmGrace - time.Minute)); removed != 0 {
		t.Errorf("deleted %d too early", removed)
	}
	if removed := s.removeUnconfirmed(late()); removed != 1 {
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
	// Another address before the first was confirmed gives no more time.
	other := s.createWaiting("other")
	if err := s.repository.SetEmail(other.ID, "other2@example.org", "other2@example.org", false); err != nil {
		t.Fatal(err)
	}
	ids, err := s.Unconfirmed(late(), 100)
	if err != nil || len(ids) != 1 || ids[0] != other.ID {
		t.Errorf("%v are to be deleted, %v", ids, err)
	}

	// Somebody can confirm the address after the list was made.
	if err := s.repository.SetEmail(other.ID, other.Email, other.Email, true); err != nil {
		t.Fatal(err)
	}
	if removed, err := s.RemoveUnconfirmed(other.ID, late()); removed != nil || err != nil {
		t.Errorf("removed %v, %v", removed, err)
	}
	if _, err := s.repository.ByID(other.ID); err != nil {
		t.Errorf("other is gone: %v", err)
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
		"has_reported": func(a *models.Account) {
			s.exec("INSERT INTO channel_reports (id, channel_id, reporter_id, reason, created_at) VALUES ('r2', ?, ?, 'spam', ?)", channel(reporter), a.ID, now)
		},
		"recorded": func(a *models.Account) {
			if _, err := s.KeepRecord(a.ID, models.RecordCopyright, ""); err != nil {
				t.Fatal(err)
			}
		},
		// From before this version.
		"older": func(a *models.Account) { s.exec("UPDATE accounts SET confirm_by = NULL WHERE id = ?", a.ID) },
	} {
		keep(s.createWaiting(name))
	}
	s.createWaiting("nobody")
	if removed := s.removeUnconfirmed(late()); removed != 1 {
		t.Errorf("deleted %d", removed)
	}
	if _, total, err := s.List(accountrepository.Filter{Limit: 100}); err != nil || total != 9 {
		t.Errorf("%d accounts are left, %v", total, err)
	}
}

func TestNobodyIsDeletedWithoutEmail(t *testing.T) {
	s := newSite(t)
	signedUp, err := s.SignUp(request(), confirmForm("alice", s.proofs(1)()))
	if err != nil || signedUp.Account.ConfirmBy != nil {
		t.Fatalf("alice has to confirm by %v, %v", signedUp, err)
	}

	// Bob signed up when there was a mail server.
	bob := s.createWaiting("bob")
	if removed := s.removeUnconfirmed(late()); removed != 0 {
		t.Errorf("deleted %d", removed)
	}
	if removed, err := s.RemoveUnconfirmed(bob.ID, late()); removed != nil || err != nil {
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
	carol := s.createWaiting("carol")
	if kept, err := s.KeepWithoutEmail(100); kept != 0 || err != nil {
		t.Errorf("%d stay with a mail server, %v", kept, err)
	}
	if ids, err := s.Unconfirmed(late(), 100); err != nil || len(ids) != 1 || ids[0] != carol.ID {
		t.Errorf("%v are to be deleted, %v", ids, err)
	}
}
