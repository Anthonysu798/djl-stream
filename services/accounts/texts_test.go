package accounts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/mailer"
)

var allEmails = map[string]email{
	"verify": verifyEmail, "change": changeEmail, "email changes": emailChanges, "password changed": passwordChanged, "reset": resetPassword,
}

// wrongFrench finds what the French of the site does not do: a space that breaks before
// a colon or within « », any space before ; ! and ?, and a straight apostrophe.
var wrongFrench = regexp.MustCompile("[^\u00a0/]:[ \n]|[ \u00a0\u202f][;!?]|«[^\u00a0]|[^\u00a0]»|'")

func TestEmailsSayTheSameInEveryLanguage(t *testing.T) {
	about := facts{username: "mara", site: "Night Radio", code: "123456", newAddress: "n***@example.org"}
	// What has to be in the texts, whatever the language.
	same := map[string][]string{
		"verify": {"mara", "Night Radio", "123456", "15 minutes"}, "change": {"mara", "Night Radio", "123456", "15 minutes"},
		"email changes": {"mara", "Night Radio", "n***@example.org"}, "password changed": {"mara", "Night Radio"},
		"reset": {"mara", "Night Radio", "123456"},
	}
	for name, email := range allEmails {
		if len(email) != len(mailer.Languages) {
			t.Errorf("%s has %d languages", name, len(email))
		}
		for _, language := range mailer.Languages {
			text := email[language](about)
			for _, fact := range same[name] {
				if !strings.Contains(text.Subject+"\n"+text.Body, fact) {
					t.Errorf("%s in %s does not have %q:\n%s", name, language, fact, text.Body)
				}
			}
			if strings.Contains(text.Subject+text.Body, "%!") || !strings.HasSuffix(text.Body, ".\n") {
				t.Errorf("%s in %s is not whole: %s\n%s", name, language, text.Subject, text.Body)
			}
		}
		text := email[mailer.French](about)
		if found := wrongFrench.FindString(text.Subject + "\n" + text.Body); found != "" {
			t.Errorf("%s has %q in French:\n%s", name, found, text.Body)
		}
	}
	for language, hour := range map[mailer.Language]string{mailer.English: "one hour", mailer.French: "une heure"} {
		if !strings.Contains(resetPassword[language](about).Body, hour) {
			t.Errorf("the code for a new password works for something else than %s", hour)
		}
	}
}

func TestEmailsAreInTheLanguageOfTheAccount(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	const french, english = "Bonjour ", "Hello "
	for username, reader := range map[string]struct {
		language  string
		has, lack string
	}{
		"fr_reader":   {"fr", french, english},
		"ca_reader":   {"fr-CA", french, english},
		"en_reader":   {"en", english, french},
		"ar_reader":   {"ar", english, french},
		"none_reader": {"", french, ""},
	} {
		check := func(what string, got received) {
			t.Helper()
			if !strings.HasPrefix(got.text, reader.has+username) || (reader.lack != "" && strings.Contains(got.text, reader.lack)) {
				t.Errorf("%s for %q: %s\n%s", what, reader.language, got.subject, got.text)
			}
			if isBoth := strings.Contains(got.text, english+username) && strings.Contains(got.text, french+username); isBoth != (reader.language == "") || isBoth != strings.Contains(got.subject, " / ") {
				t.Errorf("%s for %q has both languages: %v, %q", what, reader.language, isBoth, got.subject)
			}
		}

		account, err := s.UpdatePreferences(s.create(username), &reader.language, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.ResendVerification(account); err != nil {
			t.Fatal(err)
		}
		verification := s.takeOne(account.Email)
		check("the first code", verification)
		// Every language has the same code, so whichever somebody copies is right.
		if account, err = s.VerifyEmail(account, verification.code()); err != nil {
			t.Fatal(err)
		}

		if _, err = s.ChangeEmail(request(), account, testPassword, "new_"+account.Email); err != nil {
			t.Fatal(err)
		}
		emails := s.take()
		if len(emails) != 2 {
			t.Fatalf("%d emails about another address", len(emails))
		}
		for _, email := range emails {
			check("another address", email)
		}

		s.sendReset(emailAddress{address: account.Email, key: account.Email}, nil)
		check("the code for a new password", s.takeOne(account.Email))

		if _, err := s.replacePassword(request(), account, "another good one", false); err != nil {
			t.Fatal(err)
		}
		check("the new password", s.takeOne(account.Email))
	}
}

func TestSignUpInFrench(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	signedIn, err := s.SignUp(request(), SignUp{
		Username: "Alice", Email: "alice@example.org", Password: testPassword, Language: "fr", AcceptTerms: true, Proof: s.proofs(1)(),
	})
	if err != nil {
		t.Fatal(err)
	}
	got := s.takeOne("alice@example.org")
	if got.subject != "Votre code pour DJL Stream" || !strings.HasPrefix(got.text, "Bonjour Alice,") {
		t.Errorf("the first email is %+v", got)
	}
	if _, err := s.VerifyEmail(signedIn.Account, got.code()); err != nil {
		t.Error(err)
	}
}

func TestTheSubjectHasNothingOfAStranger(t *testing.T) {
	account := &models.Account{Username: "stranger_name"}
	for name, email := range allEmails {
		if text := email.to(account, facts{site: "Night Radio", code: "123456", newAddress: "s***@stranger.example"}); strings.Contains(text.Subject, "stranger") {
			t.Errorf("%s: %q", name, text.Subject)
		}
	}
}
