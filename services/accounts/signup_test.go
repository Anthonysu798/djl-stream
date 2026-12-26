package accounts

import (
	"errors"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/botguard"
)

func form(username string, proof botguard.Solution) SignUp {
	return SignUp{Username: username, Email: username + "@Example.org", Password: testPassword, Language: "de", AcceptTerms: true, Proof: proof}
}

func TestSignUpMakesAnAccountAndSignsIn(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	proof := s.proofs(3)

	signedIn, err := s.SignUp(request(), form("Alice", proof()))
	if err != nil {
		t.Fatal(err)
	}
	account, session := s.Authenticate(request(signedIn.Token))
	if account == nil || account.Username != "Alice" || account.Email != "Alice@example.org" || account.Language != "de" {
		t.Fatalf("signed in as %+v", account)
	}
	if session.UserAgent != "a browser" || session.IPAddress != "192.0.2.1" {
		t.Errorf("the session is %+v", session)
	}
	if !s.EmailVerified(account) {
		t.Error("a server without email asks for a verified address")
	}

	_, err = s.SignUp(request(), form("aLICE", botguard.Solution{}))
	wantProblem(t, "the same name", err, ErrUsernameTaken)
	again := form("Alicia", proof())
	again.Email = "ALICE@EXAMPLE.ORG"
	_, err = s.SignUp(request(), again)
	wantProblem(t, "the same address", err, ErrEmailTaken)
	again.Proof = botguard.Solution{}
	_, err = s.SignUp(request(), again)
	wantProblem(t, "finding out about an address without a proof", err, ErrProofInvalid)

	settings := models.DefaultPlatformSettings()
	settings.SignupsOpen = false
	if err := s.config.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	_, err = s.SignUp(request(), form("Bob", proof()))
	wantProblem(t, "while sign-ups are closed", err, ErrSignupsClosed)
}

func TestSignUpRefusesABadForm(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	if err := s.config.SetForbiddenUsernameList([]string{"rude"}); err != nil {
		t.Fatal(err)
	}

	for name, test := range map[string]struct {
		change func(*SignUp)
		want   *Problem
	}{
		"short name":          {func(f *SignUp) { f.Username = "ab" }, ErrUsernameInvalid},
		"long name":           {func(f *SignUp) { f.Username = strings.Repeat("a", 26) }, ErrUsernameInvalid},
		"name with a space":   {func(f *SignUp) { f.Username = "al ice" }, ErrUsernameInvalid},
		"name with a dot":     {func(f *SignUp) { f.Username = "robots.txt" }, ErrUsernameInvalid},
		"name in cyrillic":    {func(f *SignUp) { f.Username = "\u0430lice" }, ErrUsernameInvalid},
		"name with a newline": {func(f *SignUp) { f.Username = "alice\n" }, ErrUsernameInvalid},
		"reserved name":       {func(f *SignUp) { f.Username = "Dashboard" }, ErrUsernameReserved},
		"forbidden name":      {func(f *SignUp) { f.Username = "so_RUDE_1" }, ErrUsernameReserved},
		"no address":          {func(f *SignUp) { f.Email = "alice" }, ErrEmailInvalid},
		"disposable address":  {func(f *SignUp) { f.Email = "alice@sub.Mailinator.com" }, ErrEmailDisposable},
		"weak password":       {func(f *SignUp) { f.Password = "Password1" }, ErrPasswordWeak},
		"password is name":    {func(f *SignUp) { f.Username, f.Password = "alicealice", "AliceAlice" }, ErrPasswordWeak},
		"terms":               {func(f *SignUp) { f.AcceptTerms = false }, ErrTermsRequired},
		"language":            {func(f *SignUp) { f.Language = "<script>" }, ErrLanguageInvalid},
		"hidden field":        {func(f *SignUp) { f.Website = "https://example.org" }, ErrInvalid},
		"no proof":            {func(*SignUp) {}, ErrProofInvalid},
	} {
		request, bad := request(), form("alice", botguard.Solution{})
		test.change(&bad)
		_, err := s.SignUp(request, bad)
		wantProblem(t, name, err, test.want)
	}
}

func TestSignUpsPerAddressAreLimited(t *testing.T) {
	t.Setenv(signupsEnv, "2")
	s := newSite(t)
	proof := s.proofs(8)

	for _, name := range []string{"first", "second"} {
		if _, err := s.SignUp(request(), form(name, proof())); err != nil {
			t.Fatal(err)
		}
	}
	_, err := s.SignUp(request(), form("third", proof()))
	wantProblem(t, "one more", err, ErrTooManyAttempts)
	if _, err := s.SignUp(requestFrom("198.51.100.1:1"), form("fourth", proof())); err != nil {
		t.Errorf("from another address: %v", err)
	}
	// Nobody can say who these are, so they have a limit together.
	for _, name := range []string{"fifth", "sixth", "seventh"} {
		if _, err := s.SignUp(requestFrom("127.0.0.1:1"), form(name, proof())); err != nil {
			t.Errorf("from this machine: %v", err)
		}
	}
}

func TestSignupLimitsComeFromTheEnvironment(t *testing.T) {
	usual := [2]int{signupsPerHour, sharedSignupsPerHour}
	for value, want := range map[string][2]int{"": usual, "2": {2, sharedSignupsPerHour}, "500": {500, 10000}, "0": usual, "-1": usual, "many": usual} {
		t.Setenv(signupsEnv, value)
		if perAddress, shared := signupLimits(); perAddress != want[0] || shared != want[1] {
			t.Errorf("%q allows %d and %d together, not %v", value, perAddress, shared, want)
		}
	}
}

func TestParseEmail(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string]emailAddress{
		" Alice@Example.ORG ":  {"Alice@example.org", "alice@example.org"},
		"a.b+tag@mail.example": {"a.b+tag@mail.example", "a.b+tag@mail.example"},
		"dj@b\u00fccher.de":    {"dj@xn--bcher-kva.de", "dj@xn--bcher-kva.de"},
	} {
		if got, err := parseEmail(typed); err != nil || got != want {
			t.Errorf("%q: %+v, %v", typed, got, err)
		}
	}
	for _, typed := range []string{
		"", "@", "alice", "alice@", "@example.org", "alice@example", "alice@@example.org", "a b@example.org",
		"alice@example..org", ".alice@example.org", "alice.@example.org", "al..ice@example.org", "alice@-example.org",
		"alice@[127.0.0.1]", "alice@127.0.0.1", `"alice"@example.org`, "Alice <alice@example.org>", "alice(x)@example.org",
		"alice@example.org\r\nBcc: bob@example.org", "alice@example.org,bob@example.org", "alice\x00@example.org",
		"\u0430lice@example.org", strings.Repeat("a", 65) + "@example.org", "a@" + strings.Repeat("a.", 130) + "org",
	} {
		if got, err := parseEmail(typed); !errors.Is(err, ErrEmailInvalid) {
			t.Errorf("%q was taken for %+v, %v", typed, got, err)
		}
	}
}

func TestCheckPassword(t *testing.T) {
	t.Parallel()
	for _, password := range []string{testPassword, "\u4f60\u597d\u5417\u670b\u53cb", strings.Repeat("abc", 24)} {
		if err := checkPassword(password, "alice", "ally@example.org"); err != nil {
			t.Errorf("%q: %v", password, err)
		}
	}
	for _, password := range []string{
		"", "short12", strings.Repeat("abcd", 18) + "e", "aaaaaaaa", "abababab", "        ", "qwertyuiop", "PASSWORD123",
		"Alice_the_DJ", "ALLY.PALLY@example.org", "ally.pally", "bad\xffbytes",
	} {
		if err := checkPassword(password, "alice_the_dj", "ally.pally@example.org"); !errors.Is(err, ErrPasswordWeak) {
			t.Errorf("%q: %v", password, err)
		}
	}
}
