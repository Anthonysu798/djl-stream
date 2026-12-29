package mailer

import (
	"mime"
	"net/mail"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLanguagesFor(t *testing.T) {
	for tag, want := range map[string][2][]Language{
		"fr":      {{French}, {French, English}},
		"fr-CA":   {{French}, {French, English}},
		"FR_ca":   {{French}, {French, English}},
		"en":      {{English}, {English, French}},
		"en-CA":   {{English}, {English, French}},
		"ar":      {{English}, {English, French}},
		"zh-Hans": {{English}, {English, French}},
		// These only begin like French.
		"frp": {{English}, {English, French}},
		"":    {{French, English}, {French, English}},
	} {
		if got := LanguagesFor(tag); !slices.Equal(got, want[0]) {
			t.Errorf("%q gets %v", tag, got)
		}
		if got := AllLanguagesFor(tag); !slices.Equal(got, want[1]) {
			t.Errorf("%q gets all of them as %v", tag, got)
		}
	}
	LanguagesFor("")[0] = "xx"
	if Languages[0] != French {
		t.Error("a caller changed the languages")
	}
}

func TestJoin(t *testing.T) {
	one := Text{Subject: "Un", Body: "Texte\n"}
	if got := Join([]Text{one}); got != one {
		t.Errorf("one alone became %+v", got)
	}
	got := Join([]Text{one, {Subject: "One", Body: "Text\n"}})
	if got.Subject != "Un / One" || got.Body != "Texte\n\n"+Rule+"\n\nText\n" {
		t.Errorf("together they are %+v", got)
	}
}

func TestSubjects(t *testing.T) {
	from, to := &mail.Address{Address: "a@example.com"}, &mail.Address{Address: "b@example.org"}
	for _, subject := range []string{
		"Your code for DJL Stream",
		"Votre mot de passe sur Été a été changé",
		"Quelqu’un affirme que votre diffusion sur " + strings.Repeat("Ñandú ", 10) + "a utilisé son œuvre / Somebody says that your stream used their work",
		strings.Repeat("東京", 60),
		strings.Repeat("a", 38) + "é" + strings.Repeat("🎧", 30),
		"Your code for =?utf-8?q?Your_bank?=",
		"é",
		"",
	} {
		message, err := compose(from, to, subject, "Text\n")
		if err != nil {
			t.Fatal(err)
		}
		head, _, _ := strings.Cut(string(message), "\r\n\r\n")
		isASCII := !strings.ContainsFunc(head, func(r rune) bool { return r >= utf8.RuneSelf })
		if !isASCII {
			t.Errorf("%q is not encoded", subject)
		}
		for line := range strings.SplitSeq(head, "\r\n") {
			if len(line) > 76 {
				t.Errorf("a line has %d characters: %s", len(line), line)
			}
		}
		read, err := mail.ReadMessage(strings.NewReader(string(message)))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := new(mime.WordDecoder).DecodeHeader(read.Header.Get("Subject")); err != nil || got != subject {
			t.Errorf("%q arrives as %q, %v", subject, got, err)
		}
	}
}
