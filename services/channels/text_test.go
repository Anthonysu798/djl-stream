package channels

import "testing"

func TestCleanText(t *testing.T) {
	for name, test := range map[string]struct{ text, line, lines string }{
		"spaces":           {"  a \t b  ", "a b", "a b"},
		"lines":            {"one\r\ntwo\n\n three \n", "one two three", "one\ntwo\n\nthree"},
		"control":          {"a\x00b\x1b[31mc\u0085", "ab[31mc", "ab[31mc"},
		"direction":        {"abc\u202egpj.exe\u2066", "abcgpj.exe", "abcgpj.exe"},
		"zero width":       {"\u200b\ufeff\u2060", "", ""},
		"markup is text":   {"<b>I <3 you</b>", "<b>I <3 you</b>", "<b>I <3 you</b>"},
		"family":           {"\U0001F468\u200d\U0001F469\u200d\U0001F467", "\U0001F468\u200d\U0001F469\u200d\U0001F467", "\U0001F468\u200d\U0001F469\u200d\U0001F467"},
		"right to left":    {"\u200f\u05e9\u05dc\u05d5\u05dd", "\u200f\u05e9\u05dc\u05d5\u05dd", "\u200f\u05e9\u05dc\u05d5\u05dd"},
		"line separator":   {"a\u2028b", "a b", "a b"},
		"only blank lines": {"\n \n", "", ""},
	} {
		if got := cleanLine(test.text); got != test.line {
			t.Errorf("%s: cleanLine = %q, want %q", name, got, test.line)
		}
		if got := cleanText(test.text); got != test.lines {
			t.Errorf("%s: cleanText = %q, want %q", name, got, test.lines)
		}
	}
}

func TestNormalizeLanguage(t *testing.T) {
	for tag, want := range map[string]string{
		"": "", "en": "en", "PT_br": "pt-BR", "zh-hans": "zh-Hans", "zh-Hant-TW": "zh-Hant-TW", "tl": "tl", "fil": "fil", "iw": "iw", "no": "no", "sr-Latn": "sr-Latn", "es-419": "es-419",
	} {
		if got, ok := normalizeLanguage(tag); !ok || got != want {
			t.Errorf("normalizeLanguage(%q) = %q, %v, want %q", tag, got, ok, want)
		}
	}
	for _, tag := range []string{"english", "e", "xx-", "*", "en*", "und", "x-secret", "en-u-ca-buddhist", "en;q=0.5", "en us", "zz", "a-very-long-tag-that-goes-on-and-on-and-on"} {
		if got, ok := normalizeLanguage(tag); ok {
			t.Errorf("normalizeLanguage(%q) = %q, want it refused", tag, got)
		}
	}
}
