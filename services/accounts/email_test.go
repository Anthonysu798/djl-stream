package accounts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	logtest "github.com/sirupsen/logrus/hooks/test"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/services/media"
)

// another returns six digits that are not the code.
func another(code string) string {
	if code[0] == '9' {
		return "0" + code[1:]
	}
	return string(code[0]+1) + code[1:]
}

// aMinuteLater makes the codes there are old enough to replace them.
func (s *site) aMinuteLater() {
	s.exec("UPDATE account_codes SET created_at = ?", time.Now().UTC().Add(-codeInterval))
}

func TestSignUpHasToBeVerified(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	proof := s.proofs(1)
	signedIn, err := s.SignUp(request(), form("alice", proof()))
	if err != nil {
		t.Fatal(err)
	}
	account := signedIn.Account
	if s.EmailVerified(account) {
		t.Fatal("the address counts as verified")
	}
	first := s.takeOne("alice@example.org")
	if !strings.Contains(first.text, "alice") || strings.Contains(first.subject, first.code()) {
		t.Errorf("the email is %+v", first)
	}
	var stored string
	if err := s.ds.DB.QueryRow("SELECT code_hash FROM account_codes").Scan(&stored); err != nil || stored == hashOf(first.code()) || strings.Contains(stored, first.code()) {
		t.Errorf("the code is stored as %q, %v", stored, err)
	}

	wantProblem(t, "another code right away", s.ResendVerification(account), ErrTooManyAttempts)
	s.aMinuteLater()
	if err := s.ResendVerification(account); err != nil {
		t.Fatal(err)
	}
	second := s.takeOne("alice@example.org").code()
	if first.code() != second {
		_, err = s.VerifyEmail(account, first.code())
		wantProblem(t, "the code before", err, ErrCodeInvalid)
	}

	verified, err := s.VerifyEmail(account, " "+second[:3]+" "+second[3:]+"\n")
	if err != nil || !s.EmailVerified(verified) || verified.Email != "alice@example.org" {
		t.Fatalf("verified %+v, %v", verified, err)
	}
	_, err = s.VerifyEmail(verified, second)
	wantProblem(t, "the same code again", err, ErrCodeInvalid)
	if err := s.ResendVerification(verified); err != nil || len(s.take()) != 0 {
		t.Errorf("a code for nothing: %v", err)
	}
}

func TestCodesEnd(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	account := s.create("alice")
	if err := s.ResendVerification(account); err != nil {
		t.Fatal(err)
	}
	code := s.takeOne(account.Email).code()
	s.exec("UPDATE account_codes SET expires_at = ?", time.Now().UTC().Add(-time.Second))
	_, err := s.VerifyEmail(account, another(code))
	wantProblem(t, "a wrong code that is too old", err, ErrCodeInvalid)
	_, err = s.VerifyEmail(account, code)
	wantProblem(t, "a code that is too old", err, ErrCodeExpired)

	s.aMinuteLater()
	if err := s.ResendVerification(account); err != nil {
		t.Fatal(err)
	}
	code = s.takeOne(account.Email).code()
	for range codeAttempts {
		_, err := s.VerifyEmail(account, another(code))
		wantProblem(t, "a wrong code", err, ErrCodeInvalid)
	}
	_, err = s.VerifyEmail(account, code)
	wantProblem(t, "the right code after too many wrong ones", err, ErrCodeInvalid)
}

func TestCodesPerDayAreLimited(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	alice, bob := s.create("alice"), s.create("bob")
	for i := range codesPerDay {
		if err := s.ResendVerification(alice); err != nil {
			t.Fatalf("code %d: %v", i+1, err)
		}
		s.aMinuteLater()
	}
	wantProblem(t, "one more code", s.ResendVerification(alice), ErrTooManyAttempts)
	if err := s.ResendVerification(bob); err != nil {
		t.Errorf("somebody else: %v", err)
	}
	if emails := s.take(); len(emails) != codesPerDay+1 {
		t.Errorf("sent %d emails", len(emails))
	}

	// A forgotten password has a limit of its own, which nobody is told about.
	to := emailAddress{address: alice.Email, key: alice.Email}
	for range resetCodes + 2 {
		s.sendReset(to, nil)
		s.aMinuteLater()
	}
	if emails := s.take(); len(emails) != resetCodes {
		t.Errorf("sent %d codes for a new password", len(emails))
	}
}

// Anybody can ask for a code to anybody's address and try to guess it. That must
// not keep the owner from choosing a new password.
func TestStrangersCannotPreventANewPassword(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	alice := s.createVerified("alice")
	browser := s.signIn("alice")
	s.take()

	// They use up what there is for strangers.
	to := emailAddress{address: alice.Email, key: alice.Email}
	for range resetCodes {
		s.sendReset(to, nil)
		s.aMinuteLater()
	}
	if emails := s.take(); len(emails) != resetCodes {
		t.Fatalf("sent %d codes", len(emails))
	}
	// The owner still gets one where they were signed in.
	if err := s.ForgotPassword(browser.from(request()), alice.Email, s.proofs(1)()); err != nil {
		t.Fatal(err)
	}
	code := s.takeOne(alice.Email).code()

	for i := range 3 * codeAttempts {
		_, _, err := s.checkReset(to, another(code))
		wantProblem(t, fmt.Sprint("guess ", i+1), err, ErrCodeInvalid)
	}
	typed := strings.ToLower(strings.Replace(code, "-", " \u2013 ", 1))
	if _, err := s.ResetPassword(request(), alice.Email, typed, "a new password"); err != nil {
		t.Errorf("the right code after many wrong ones: %v", err)
	}
}

func TestLogDoesNotSayWhoGetsEmail(t *testing.T) {
	s := newSiteWithEmail(t)
	s.mailbox.refusal = func(to string) string { return "550 5.1.1 <" + to + ">: user " + to + " unknown" }
	alice := s.create("alice")
	logged := logtest.NewGlobal()
	defer logged.Reset()

	if err := s.ResendVerification(alice); err != nil {
		t.Fatal(err)
	}
	s.running.Wait()
	s.sendReset(emailAddress{address: alice.Email, key: alice.Email}, nil)
	entries := logged.AllEntries()
	if len(entries) != 2 {
		t.Errorf("%d entries", len(entries))
	}
	for _, entry := range entries {
		if text, _ := entry.String(); strings.Contains(text, "alice") || !strings.Contains(text, "550") {
			t.Errorf("logged %s", text)
		}
	}
}

func TestChangeOfAVerifiedAddress(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	alice, bob := s.createVerified("alice"), s.createVerified("bob")

	_, err := s.ChangeEmail(request(), alice, "wrong password", "new@example.org")
	wantProblem(t, "a wrong password", err, ErrWrongPassword)
	_, err = s.ChangeEmail(request(), alice, testPassword, bob.Email)
	wantProblem(t, "the address of somebody else", err, ErrEmailTaken)
	_, err = s.ChangeEmail(request(), alice, testPassword, "new@yopmail.com")
	wantProblem(t, "a disposable address", err, ErrEmailDisposable)

	waiting, err := s.ChangeEmail(request(), alice, testPassword, "new@example.org")
	if err != nil || waiting.Email != alice.Email || !s.EmailVerified(waiting) || s.PendingEmail(waiting) != "new@example.org" {
		t.Fatalf("waiting %+v for %q, %v", waiting, s.PendingEmail(waiting), err)
	}
	emails := map[string]received{}
	for _, email := range s.take() {
		emails[email.to] = email
	}
	if notice := emails[alice.Email]; !strings.Contains(notice.text, "n***@example.org") || strings.Contains(notice.text, "new@example.org") {
		t.Errorf("the old address got %+v", notice)
	}
	current, _ := s.AccountByID(alice.ID)
	if current.Email != alice.Email || !s.EmailVerified(current) {
		t.Fatalf("the address changed before it was verified: %+v", current)
	}

	changed, err := s.VerifyEmail(current, emails["new@example.org"].code())
	if err != nil || changed.Email != "new@example.org" || !s.EmailVerified(changed) || s.PendingEmail(changed) != "" {
		t.Fatalf("changed %+v, %v", changed, err)
	}
	if _, err := s.repository.ByEmailKey(alice.Email); err == nil {
		t.Error("the old address still finds the account")
	}
}

func TestChangeOfAnAddressThatWasNeverVerified(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	alice := s.create("alice")
	if err := s.ResendVerification(alice); err != nil {
		t.Fatal(err)
	}
	old := s.takeOne(alice.Email).code()

	// It had a typing mistake, so whoever has it gets no notice.
	changed, err := s.ChangeEmail(request(), alice, testPassword, "right@example.org")
	if err != nil || changed.Email != "right@example.org" || s.EmailVerified(changed) {
		t.Fatalf("changed %+v, %v", changed, err)
	}
	code := s.takeOne("right@example.org").code()
	if code != old {
		_, err = s.VerifyEmail(changed, old)
		wantProblem(t, "the code that went to the address before", err, ErrCodeInvalid)
	}
	if verified, err := s.VerifyEmail(changed, code); err != nil || !s.EmailVerified(verified) {
		t.Errorf("verified %+v, %v", verified, err)
	}

	// Without email, an address is just replaced.
	s = newSite(t)
	bob := s.create("bob")
	if changed, err := s.ChangeEmail(request(), bob, testPassword, "bobby@example.org"); err != nil || changed.Email != "bobby@example.org" || !s.EmailVerified(changed) {
		t.Errorf("changed %+v, %v", changed, err)
	}
	wantProblem(t, "a code without email", s.ResendVerification(bob), ErrNoEmail)
	wantProblem(t, "a reset without email", s.ForgotPassword(request(), bob.Email, botguard.Solution{}), ErrNoEmail)
}

func TestForgottenPassword(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	alice := s.create("alice")
	signedIn := s.signIn("alice")
	proof := s.proofs(4)

	wantProblem(t, "without a proof", s.ForgotPassword(request(), alice.Email, botguard.Solution{}), ErrProofInvalid)
	if err := s.ForgotPassword(request(), "nobody@example.org", proof()); err != nil {
		t.Errorf("the answer for an unknown address is %v", err)
	}
	if emails := s.take(); len(emails) != 0 {
		t.Errorf("sent %+v", emails)
	}
	if err := s.ForgotPassword(request(), "ALICE@example.org", proof()); err != nil {
		t.Fatal(err)
	}
	code := s.takeOne(alice.Email).code()
	// Once more within a minute sends nothing, and says nothing.
	if err := s.ForgotPassword(request(), alice.Email, proof()); err != nil || len(s.take()) != 0 {
		t.Errorf("once more: %v", err)
	}

	const password = "a new password"
	for name, attempt := range map[string][2]string{"a wrong code": {alice.Email, another(code)}, "an unknown address": {"nobody@example.org", code}} {
		began := time.Now()
		_, err := s.ResetPassword(request(), attempt[0], attempt[1], password)
		wantProblem(t, name, err, ErrCodeInvalid)
		if took := time.Since(began); took < resetAnswerTime {
			t.Errorf("%s took %v", name, took)
		}
	}
	_, err := s.ResetPassword(request(), alice.Email, code, "12345678")
	wantProblem(t, "a weak password", err, ErrPasswordWeak)

	reset, err := s.ResetPassword(request(), alice.Email, code, password)
	if err != nil || !s.EmailVerified(reset.Account) {
		t.Fatalf("reset %+v, %v", reset, err)
	}
	if notice := s.takeOne(alice.Email); !strings.Contains(notice.subject, "password") {
		t.Errorf("the notice is %+v", notice)
	}
	if account, _ := s.Authenticate(request(signedIn.Token)); account != nil {
		t.Error("whoever was signed in still is")
	}
	if user := s.users.GetUserByToken(signedIn.Session.ChatToken); user != nil {
		t.Error("whoever was signed in can still chat")
	}
	if account, _ := s.Authenticate(request(reset.Token)); account == nil {
		t.Error("the browser with the code is not signed in")
	}
	_, err = s.ResetPassword(request(), alice.Email, code, "yet another password")
	wantProblem(t, "the same code again", err, ErrCodeInvalid)
	_, err = s.SignIn(request(), "alice", testPassword, nil)
	wantProblem(t, "the old password", err, ErrWrongCredentials)
	if _, err := s.SignIn(request(), "alice", password, nil); err != nil {
		t.Errorf("the new password: %v", err)
	}
}

func TestSuspendedPeopleGetNoCode(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	alice := s.createVerified("alice")
	if err := s.Suspend(alice, "spam"); err != nil {
		t.Fatal(err)
	}
	if err := s.ForgotPassword(request(), alice.Email, s.proofs(1)()); err != nil || len(s.take()) != 0 {
		t.Errorf("a suspended account can get a code: %v", err)
	}
}

func TestChangePassword(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	alice := s.createVerified("alice")
	here, elsewhere := s.signIn("alice"), s.signIn("alice")

	_, err := s.ChangePassword(request(here.Token), alice, "wrong password", "a new password")
	wantProblem(t, "a wrong password", err, &Problem{Code: ErrWrongPassword.Code, Field: "current"})
	_, err = s.ChangePassword(request(here.Token), alice, testPassword, "ALICE@example.org")
	wantProblem(t, "a weak password", err, ErrPasswordWeak)

	changed, err := s.ChangePassword(request(here.Token), alice, testPassword, "a new password")
	if err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{"here": here.Token, "elsewhere": elsewhere.Token} {
		if account, _ := s.Authenticate(request(token)); account != nil {
			t.Errorf("the session %s goes on", name)
		}
	}
	if account, _ := s.Authenticate(request(changed.Token)); account == nil {
		t.Error("the new session does not work")
	}
	s.takeOne(alice.Email)

	for range confirmations {
		_, _ = s.ChangePassword(request(), alice, "wrong password", "a new password")
	}
	_, err = s.ChangePassword(request(), alice, "a new password", "another password")
	wantProblem(t, "too many wrong passwords", err, ErrTooManyAttempts)
}

const smallPicture = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func TestProfileAndPictures(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	alice := s.create("alice")
	files := func() int {
		found, _ := filepath.Glob(filepath.Join(s.pictures, "*", "*"))
		return len(found)
	}

	first, err := s.SetPicture(t.Context(), alice, media.Avatars, smallPicture)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.SetPicture(t.Context(), first, media.Avatars, smallPicture)
	if err != nil || second.Avatar == first.Avatar || files() != 1 {
		t.Errorf("after a second picture there are %d files, %v", files(), err)
	}
	both, err := s.SetPicture(t.Context(), second, media.Banners, smallPicture)
	if err != nil || both.Avatar == "" || both.Banner == "" || files() != 2 {
		t.Errorf("with a banner there are %d files, %v", files(), err)
	}
	_, err = s.SetPicture(t.Context(), both, media.Avatars, "data:image/png;base64,AAAA")
	wantProblem(t, "not a picture", err, ErrPictureInvalid)
	none, err := s.SetPicture(t.Context(), both, media.Avatars, "")
	if err != nil || none.Avatar != "" || files() != 1 {
		t.Errorf("without an avatar there are %d files, %v", files(), err)
	}

	changed, err := s.UpdateProfile(none, " I play\r\nrecords\x00\u202e ", []models.SocialHandle{{Platform: "website", URL: "https://example.org/a?b=c"}})
	if err != nil || changed.Bio != "I play\nrecords" || len(changed.Links) != 1 || changed.Links[0].URL != "https://example.org/a?b=c" {
		t.Errorf("the profile is %+v, %v", changed, err)
	}
	_, err = s.UpdateProfile(none, strings.Repeat("\u00e4", maxBioRunes+1), nil)
	wantProblem(t, "a long text", err, ErrBioInvalid)
	for _, address := range []string{"", "example.org", "javascript:alert(1)", "data:text/html,x", "https://", "//example.org", "https://user:secret@example.org", "https://example.org/" + strings.Repeat("a", maxLinkBytes)} {
		_, err := s.UpdateProfile(none, "", []models.SocialHandle{{URL: address}})
		wantProblem(t, "the link "+address, err, ErrLinksInvalid)
	}

	language, theme := "zh-Hant", "light"
	if changed, err := s.UpdatePreferences(none, &language, nil); err != nil || changed.Language != language || changed.Theme != "" {
		t.Errorf("the preferences are %+v, %v", changed, err)
	}
	if changed, err := s.UpdatePreferences(none, nil, &theme); err != nil || changed.Language != language || changed.Theme != theme {
		t.Errorf("the preferences are %+v, %v", changed, err)
	}
	theme = "pink"
	_, err = s.UpdatePreferences(none, nil, &theme)
	wantProblem(t, "a theme", err, ErrThemeInvalid)

	wantProblem(t, "deleting with a wrong password", s.Delete(request(), none, "wrong password"), ErrWrongPassword)
	signedIn := s.signIn("alice")
	current, _ := s.AccountByID(alice.ID)
	if err := s.Delete(request(), current, testPassword); err != nil {
		t.Fatal(err)
	}
	if account, _ := s.Authenticate(request(signedIn.Token)); account != nil || files() != 0 {
		t.Errorf("after deleting there are %d files and the session of %+v", files(), account)
	}
	if _, err := os.Stat(s.pictures); err != nil {
		t.Error(err)
	}
}

func TestPicturesSentAtOnceLeaveOneFile(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	alice := s.create("alice")
	files := func() (names []string) {
		found, _ := filepath.Glob(filepath.Join(s.pictures, "*", "*"))
		for _, file := range found {
			names = append(names, filepath.Base(file))
		}
		return names
	}

	for _, kind := range []media.Kind{media.Avatars, media.Banners} {
		var uploads sync.WaitGroup
		for range 6 {
			uploads.Go(func() {
				if _, err := s.SetPicture(t.Context(), alice, kind, smallPicture); err != nil {
					t.Error(err)
				}
			})
		}
		uploads.Wait()
	}
	current, _ := s.AccountByID(alice.ID)
	if left := files(); len(left) != 2 || left[0] != current.Avatar || left[1] != current.Banner {
		t.Errorf("%v are left, and the account has %s and %s", left, current.Avatar, current.Banner)
	}

	// The account that the request began with has no pictures yet.
	if err := s.Remove(alice); err != nil || len(files()) != 0 {
		t.Errorf("deleting the account leaves %v, %v", files(), err)
	}
	if _, err := s.SetPicture(t.Context(), alice, media.Avatars, smallPicture); !errors.Is(err, models.ErrAccountNotFound) || len(files()) != 0 {
		t.Errorf("a picture that came too late leaves %v, %v", files(), err)
	}
}
