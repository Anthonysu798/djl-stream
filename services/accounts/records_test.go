package accounts

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/media"
)

// closedGate keeps out one email address and one place.
type closedGate struct{ email, address string }

func (g closedGate) MaySignUp(email, ipAddress string) (bool, error) {
	return email != g.email && ipAddress != g.address, nil
}

func (closedGate) MayGoLive(string, string) (bool, error) { return true, nil }

func TestWhoIsKeptOutCannotSignUp(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.gate = closedGate{email: "bad@example.org", address: "203.0.113.7"}
	proof := s.proofs(4)

	_, err := s.SignUp(request(), form("Bad", proof()))
	wantProblem(t, "a blocked email address", err, ErrBlocked)
	_, err = s.SignUp(requestFrom("203.0.113.7:1234"), form("Good", proof()))
	wantProblem(t, "a blocked network", err, ErrBlocked)
	signedIn, err := s.SignUp(request(), form("Good", proof()))
	if err != nil {
		t.Fatal(err)
	}
	// Signing up with another address first is no way around it.
	_, err = s.ChangeEmail(request(signedIn.Token), signedIn.Account, testPassword, "bad@example.org")
	wantProblem(t, "a change to a blocked address", err, ErrBlocked)
	// It is about new accounts, and not about reading or signing in.
	s.gate = closedGate{address: "192.0.2.1"}
	s.signIn("Good")
}

func TestPicturesOfSuspendedAccountsAreGone(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	alice := s.create("alice")
	const dot = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="
	alice, err := s.SetPicture(t.Context(), alice, media.Avatars, dot)
	if err != nil {
		t.Fatal(err)
	}
	expect := func(what string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		s.media.Serve(w, httptest.NewRequest(http.MethodGet, "/", nil), media.Avatars, alice.Avatar)
		if w.Code != want {
			t.Errorf("%s: %d, not %d", what, w.Code, want)
		}
	}
	expect("a picture", http.StatusOK)
	if err := s.Suspend(alice, "rude"); err != nil {
		t.Fatal(err)
	}
	expect("while suspended", http.StatusNotFound)

	// As an earlier version left it.
	s.media.Show(media.Avatars, alice.Avatar)
	s.hidePictures()
	expect("after a start", http.StatusNotFound)

	if err := s.Restore(alice.ID); err != nil {
		t.Fatal(err)
	}
	expect("after it was restored", http.StatusOK)
	if _, err := s.ClearProfile(alice.ID); err != nil {
		t.Fatal(err)
	}
	expect("after the profile was cleared", http.StatusNotFound)
}

func TestKeepingRecordsForLonger(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	alice := s.create("alice")
	_, err := s.KeepRecord(alice.ID, "gossip", "")
	wantProblem(t, "another kind", err, ErrRecordKind)
	record, err := s.KeepRecord(alice.ID, models.RecordSafety, "file 12")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	for what, until := range map[string]time.Time{
		"an earlier date":   record.KeepUntil.AddDate(0, 0, -1),
		"the past":          now.AddDate(0, 0, -1),
		"the same date":     record.KeepUntil,
		"more than 2 years": now.AddDate(2, 0, 2),
	} {
		_, err := s.ExtendRecord(record.ID, until)
		wantProblem(t, what, err, ErrRecordDate)
	}
	until := now.AddDate(2, 0, 0)
	if later, err := s.ExtendRecord(record.ID, until); err != nil || !later.KeepUntil.Equal(until) {
		t.Fatalf("later = %+v, %v", later, err)
	}

	s.exec("UPDATE account_records SET keep_until = ?", now.Add(-time.Minute).UTC())
	if err := s.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, total, err := s.Records(0, 10); total != 0 || err != nil {
		t.Errorf("%d records are left after a start, %v", total, err)
	}
	if _, err := s.DeleteRecord(record.ID); !errors.Is(err, models.ErrRecordNotFound) {
		t.Errorf("deleted what was gone: %v", err)
	}
}
