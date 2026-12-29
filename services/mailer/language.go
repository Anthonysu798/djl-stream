package mailer

import (
	"slices"
	"strings"
)

// Language is one that the server writes emails in.
type Language string

// The languages of the emails. The site itself has many more. A new one belongs in
// Languages, and then the tests of the services say which texts it needs.
const (
	French  Language = "fr"
	English Language = "en"
)

// Languages are all of them. French is the first, because the law of Quebec asks for a
// French text that is at least as good as any other.
var Languages = []Language{French, English}

// Rule is between the languages of an email.
const Rule = "----------------------------------------"

// LanguagesFor returns in which languages to write to somebody. tag is the language of
// their account, such as "fr-CA". Without one they get all of them, as nobody knows
// which one they read. English is for everybody whose language has no texts.
func LanguagesFor(tag string) []Language {
	base, _, _ := strings.Cut(strings.ReplaceAll(strings.ToLower(tag), "_", "-"), "-")
	if base == "" {
		return slices.Clone(Languages)
	}
	if slices.Contains(Languages, Language(base)) {
		return []Language{Language(base)}
	}
	return []Language{English}
}

// AllLanguagesFor returns every language, beginning with that of the reader.
func AllLanguagesFor(tag string) []Language {
	all := LanguagesFor(tag)
	for _, language := range Languages {
		if !slices.Contains(all, language) {
			all = append(all, language)
		}
	}
	return all
}

// Text is an email in one language. The body ends with a line break.
type Text struct{ Subject, Body string }

// Join makes one email of the same text in several languages, one below the other.
func Join(texts []Text) Text {
	subjects, bodies := make([]string, len(texts)), make([]string, len(texts))
	for i, text := range texts {
		subjects[i], bodies[i] = text.Subject, text.Body
	}
	return Text{Subject: strings.Join(subjects, " / "), Body: strings.Join(bodies, "\n"+Rule+"\n\n")}
}
