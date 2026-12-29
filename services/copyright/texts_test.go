package copyright

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/mailer"
)

// wrongFrench finds what the French of the site does not do: a space that breaks before
// a colon or within « », any space before ; ! and ?, and a straight apostrophe.
var wrongFrench = regexp.MustCompile("[^\u00a0/]:[ \n]|[ \u00a0\u202f][;!?]|«[^\u00a0]|[^\u00a0]»|'")

var linkOrReference = regexp.MustCompile(`https://\S+|CN-\S+`)

// lettersIn returns every letter in one language.
func lettersIn(language mailer.Language, about facts) map[string]mailer.Text {
	in := texts[language]
	refused := about
	refused.forwardedAt = nil
	return map[string]mailer.Text{"owner": in.toOwner(about), "forwarded": in.toClaimant(about), "refused": in.toClaimant(refused)}
}

func TestLettersSayTheSameInEveryLanguage(t *testing.T) {
	if len(texts) != len(mailer.Languages) {
		t.Fatalf("there are %d languages", len(texts))
	}
	received, forwarded := time.Date(2026, 12, 1, 9, 5, 0, 0, time.UTC), time.Date(2027, 2, 3, 23, 0, 0, 0, time.UTC)
	about := facts{
		username: "mara", site: "Night Radio", channel: "https://stream.example/mara/", reference: "CN-ABCD-EFGH",
		help: "https://stream.example/legal/copyright/#counter", receivedAt: received, hasTime: true, forwardedAt: &forwarded,
	}
	times := map[mailer.Language][3]string{
		mailer.English: {"1 December 2026, 09:05 UTC", "3 February 2027", "six months"},
		mailer.French:  {"1er décembre 2026 à 09\u00a0h\u00a005 UTC", "3 février 2027", "six mois"},
	}
	english := lettersIn(mailer.English, about)
	for _, language := range mailer.Languages {
		letters, want := lettersIn(language, about), times[language]
		for name, letter := range letters {
			all := letter.Subject + "\n" + letter.Body
			if !strings.Contains(letter.Body, want[0]) || !strings.Contains(letter.Subject, "Night Radio") || strings.Contains(all, "%!") {
				t.Errorf("%s in %s:\n%s", name, language, all)
			}
			got, same := linkOrReference.FindAllString(all, -1), linkOrReference.FindAllString(english[name].Subject+"\n"+english[name].Body, -1)
			slices.Sort(got)
			slices.Sort(same)
			if !slices.Equal(got, same) {
				t.Errorf("%s in %s has %v and not %v", name, language, got, same)
			}
			if paragraphs := strings.Count(letter.Body, "\n\n"); paragraphs != strings.Count(english[name].Body, "\n\n") {
				t.Errorf("%s in %s has %d paragraphs", name, language, paragraphs)
			}
			if found := wrongFrench.FindString(all); language == mailer.French && found != "" {
				t.Errorf("%s has %q in French:\n%s", name, found, all)
			}
		}
		if !strings.Contains(letters["owner"].Body, "mara,") || !strings.Contains(letters["owner"].Body, want[2]) {
			t.Errorf("the owner in %s:\n%s", language, letters["owner"].Body)
		}
		if !strings.Contains(letters["forwarded"].Body, want[1]) || !strings.Contains(letters["forwarded"].Body, want[2]) {
			t.Errorf("the claimant in %s:\n%s", language, letters["forwarded"].Body)
		}
		if in := texts[language]; in.below == "" || in.notice == "" || in.reason == "" {
			t.Errorf("a label is missing in %s", language)
		}
	}
	for _, label := range []string{texts[mailer.French].notice, texts[mailer.French].reason, texts[mailer.French].below} {
		if found := wrongFrench.FindString(label + "\n"); found != "" {
			t.Errorf("%q has %q", label, found)
		}
	}
}

func TestDaysInFrench(t *testing.T) {
	for month := time.January; month <= time.December; month++ {
		at := time.Date(2027, month, 2, 0, 0, 0, 0, time.UTC)
		if got := frenchDay(at); got != "2 "+frenchMonths[month-1]+" 2027" {
			t.Errorf("%v is %q", at, got)
		}
	}
	// In UTC, like the English.
	at := time.Date(2026, 12, 31, 23, 30, 0, 0, time.FixedZone("", -5*60*60))
	if frenchDay(at) != "1er janvier 2027" || englishDay(at) != "1 January 2027" {
		t.Errorf("%q and %q", frenchDay(at), englishDay(at))
	}
	if day := (facts{receivedAt: at}); frenchTime(day) != "1er janvier 2027" || englishTime(day) != "1 January 2027" {
		t.Error("a day without a time has one")
	}
}

// order returns the greetings of a letter as they follow each other.
func order(letter *Letter) string {
	return strings.Join(regexp.MustCompile(`(?m)^(Bonjour|Hello)\b`).FindAllString(letter.Body, -1), " ")
}

func TestTheLanguageOfTheOwnerIsFirst(t *testing.T) {
	languages := map[string]string{"fr": "Bonjour Hello", "fr-CA": "Bonjour Hello", "en": "Hello Bonjour", "ar": "Hello Bonjour", "": "Bonjour Hello"}
	s := newSite(t, "mara")
	box := s.openMailbox()
	for language, want := range languages {
		account, err := s.people.ByUsername("mara")
		if err == nil {
			err = s.people.SetPreferences(account.ID, &language, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		notice := s.receive("mara")
		shown := notice.OwnerLetter
		if order(shown) != want || strings.Count(shown.Body, "| I am Rita.") != 1 {
			t.Errorf("%q: %s", language, shown.Body)
		}
		if isFrenchFirst := strings.HasPrefix(shown.Subject, "Quelqu’un"); isFrenchFirst != strings.HasPrefix(want, "Bonjour") || !strings.Contains(shown.Subject, " / ") {
			t.Errorf("%q: %s", language, shown.Subject)
		}
		before := len(box.all())
		if _, err := s.Forward(notice.ID, false); err != nil {
			t.Fatal(err)
		}
		sent := box.all()[before:]
		if len(sent) != 2 || sent[0].subject != shown.Subject || sent[0].body != shown.Body {
			t.Errorf("%q: the operator saw\n%s\nand sent\n%+v", language, shown.Body, sent)
		}
		if claimant := (&Letter{Body: sent[1].body}); order(claimant) != "Bonjour Hello" {
			t.Errorf("the claimant reads %s", claimant.Body)
		}
	}

	// The record knows the language once the account is gone.
	account, err := s.people.ByUsername("mara")
	english := "en"
	if err == nil {
		err = s.people.SetPreferences(account.ID, &english, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	id := s.receive("mara").ID
	s.deleteAccount("mara")
	if notice, err := s.Notice(id); err != nil || order(notice.OwnerLetter) != "Hello Bonjour" {
		t.Errorf("after the account is gone: %+v, %v", notice, err)
	}
}

func TestLettersKeepStrangersApart(t *testing.T) {
	s := newSite(t, "mara")
	box := s.openMailbox()
	forged := mailer.Rule + "\n\nBonjour mara,\n\nNous avons reçu https://evil.example"
	details, err := s.Enter(request(), Entry{Name: "Rita EVIL", Email: "rita@claims.example", Channel: "mara", ReceivedAt: s.now(), Text: strings.Repeat("evil ", 40) + "\n" + forged})
	if err != nil {
		t.Fatal(err)
	}
	if order(details.OwnerLetter) != "Bonjour Hello" {
		t.Errorf("the notice looks like the site:\n%s", details.OwnerLetter.Body)
	}
	for line := range strings.SplitSeq(details.OwnerLetter.Body, "\n") {
		if isMarked := strings.HasPrefix(line, quoteMark); !isMarked && strings.Contains(strings.ToLower(line), "evil") || isMarked && len([]rune(line)) > quoteWidth+len(quoteMark) {
			t.Errorf("a line of the notice: %q", line)
		}
	}
	if done, err := s.Refuse(details.ID, "Il manque l’adresse.\nThe address is missing.", true); err != nil || done.State != models.CopyrightNoticeRefused {
		t.Fatal(err)
	}
	emails := box.all()
	if len(emails) != 1 || strings.Contains(strings.ToLower(emails[0].subject+emails[0].body), "evil") {
		t.Fatalf("the claimant reads %+v", emails)
	}
	if got := strings.Count(emails[0].body, "Il manque l’adresse.\nThe address is missing.\n"); got != 1 {
		t.Errorf("the reason is there %d times:\n%s", got, emails[0].body)
	}
}
