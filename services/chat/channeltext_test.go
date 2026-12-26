package chat

import (
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
)

func TestCleanText(t *testing.T) {
	for _, test := range []struct {
		name, raw, want string
		hidden          int
	}{
		{"one line", " hello\r\n\tthere \u00a0 you ", "hello there you", 0},
		{"control characters", "a\x00b\x1bc\x7f", "abc", 3},
		{"text turned around", "abc\u202edcba\u202c", "abcdcba", 2},
		{"spaces nobody sees", "b\u200bu\u2060y", "buy", 2},
		{"a non-joiner between Latin letters", "b\u200cuy", "buy", 1},
		{"empty letters", "\u3164\u115f\u2800", "", 3},
		{"soft hyphens of a copied text", "Donau\u00addampf\ufeff", "Donaudampf", 0},
		{"Persian", "می\u200cخواهم", "می\u200cخواهم", 0},
		{"Hindi", "क्\u200dष", "क्\u200dष", 0},
		{"Khmer with breaks between words", "ខ្ញុំ\u200bស្រលាញ់", "ខ្ញុំស្រលាញ់", 0},
		{"Hebrew with a mark", "שלום\u200f!", "שלום\u200f!", 0},
		{"many marks", "a\u200f\u200f\u200f", "a\u200f", 2},
		{"a family", "👨\u200d👩\u200d👧", "👨\u200d👩\u200d👧", 0},
		{"a heart in color", "❤\ufe0f\u200d🔥 ℹ\ufe0f 1\ufe0f\u20e3", "❤\ufe0f\u200d🔥 ℹ\ufe0f 1\ufe0f\u20e3", 0},
		{"the flag of Wales", "🏴\U000e0067\U000e0062\U000e0077\U000e006c\U000e0073\U000e007f", "🏴\U000e0067\U000e0062\U000e0077\U000e006c\U000e0073\U000e007f", 0},
		{"a text hidden in tags", "hi\U000e0068\U000e0069", "hi", 2},
		{"an Arabic number sign", "\u0600١٢", "\u0600١٢", 0},
	} {
		got, hidden := cleanText(test.raw)
		if got != test.want || hidden != test.hidden {
			t.Errorf("%s: %q with %d hidden, want %q with %d", test.name, got, hidden, test.want, test.hidden)
		}
		if hasUnseen(got) {
			t.Errorf("%s: there is still something to clean in %q", test.name, got)
		}
	}
}

func TestStackedAccents(t *testing.T) {
	for text, want := range map[string]bool{
		"h\u0335\u0321\u031b\u0319e\u0336\u0322\u0327llo": true,
		"Tiếng Việt: ngữ nghĩa, ệ ộ ậ":                    false,
		"e\u0302\u0301 a\u0306\u0309":                     false, // Vietnamese in pieces.
		"שָׁלוֹם עֲלֵיכֶם":                                false,
		"ที่นี่ น้ำ":                                      false,
		"མཁྱེན་བརྩེ་སྒྲུབས":                               false,
		"हिन्दी क्ष्म्य":                                  false,
	} {
		if got := hasStackedAccents(text); got != want {
			t.Errorf("%q = %t", text, got)
		}
	}
}

func TestLinks(t *testing.T) {
	for text, want := range map[string]bool{
		"https://example.com/a":             true,
		"look at example.com":               true,
		"www.example.co.uk":                 true,
		"EXAMPLE.COM":                       true,
		"example (dot) com":                 true,
		"example[.]com":                     true,
		"example。com":                       true,
		"ｅｘａｍｐｌｅ．ｃｏｍ":                       true,
		"[look](https://example.com)":       true,
		"<a href='//example.com'>look</a>":  true,
		"mail me@example.com":               true,
		"http://192.168.1.1/":               true,
		"hello. how are you":                false,
		"wait...what?":                      false,
		"version 1.2.3 at 12:30:45":         false,
		"std::move and ::":                  false,
		"3.5 stars, e.g. nice":              false,
		"今天很好。公司放假。":                        false,
		"I like dots (and brackets) a lot.": false,
	} {
		rendered, readable, _ := renderChannelMessage(text)
		if got := hasLink(rendered, readable); got != want {
			t.Errorf("%q = %t", text, got)
		}
	}
}

func TestAlikeMessages(t *testing.T) {
	for _, test := range []struct {
		a, b string
		want bool
	}{
		{"hello", "HELLO!!!", true},
		{"hello", "hellooooo", true},
		{"Free coins at my channel", "Free coins at my channel 4711", true},
		{"Free coins at my channel", "Frее соins at mу сhаnnеl", true}, // Cyrillic letters.
		{"Free coins at my channel", "free c0ins at my channe1", true},
		{"Join the giveaway on my profile now", "Join the giveaway on my profile now xq", true},
		{"yes", "yep", false},
		{"lol", "LOOOL!", true},
		{"B1", "B2", false},
		{"?", "!", false},
		{"what song is this", "what song is that", false},
		{"10", "20", false},
		{"10", "100", false},
		{"😂", "😭", false},
		{"😂 😂", "😂😂", true},
		{"I think it was the first one", "no, the second one was better", false},
		{"今天的音乐很好听啊", "今天的天气很好啊", false},
	} {
		if got := areAlike(likeness(test.a), likeness(test.b)); got != test.want {
			t.Errorf("%q and %q: %t, %q %q", test.a, test.b, got, likeness(test.a), likeness(test.b))
		}
	}
}

func TestFloods(t *testing.T) {
	const off, low, medium, high = models.ChatProtectionOff, models.ChatProtectionLow, models.ChatProtectionMedium, models.ChatProtectionHigh
	levels := []models.ChatProtection{off, low, medium, high}

	for _, test := range []struct {
		name, text string
		// from is the first level that refuses it, or empty.
		from models.ChatProtection
	}{
		{"a message", "Hello there, this is a nice stream. What is this song?", ""},
		{"a few capitals", "OMG YES", ""},
		{"a stretched cheer", "LETS GOOOOOOOOOOOOOOOOOOOOOO", ""},
		{"a name in capitals", "@SOMEBODY_IN_CAPITALS_ONLY yes, me too", ""},
		{"all capitals", "THIS IS THE BEST STREAM THAT I HAVE EVER SEEN", medium},
		{"many capitals", "THIS IS THE BEST STREAM that i know", high},
		{"German nouns", "Der Hund und die Katze sitzen im Garten auf der Bank", ""},
		{"a shrug", `¯\_(ツ)_/¯`, ""},
		{"an exclamation", "wow!!!!!!", ""},
		{"many exclamation marks", "wow!!!!!!!!!!!!!!!!!!!!!!!!", medium},
		{"a line of signs", strings.Repeat("#$", 20), low},
		{"some emoji", "nice 😂😂😂😂", ""},
		{"ten emoji", strings.Repeat("😂🎉", 5), high},
		{"twenty emoji", strings.Repeat("😂🎉", 10), medium},
		{"forty emoji", strings.Repeat("😂🎉", 20), low},
		{"five families", strings.Repeat("👨\u200d👩\u200d👧\u200d👦", 5), ""},
		{"six flags", strings.Repeat("🇨🇦", 6), ""},
		{"Korean laughter", strings.Repeat("ㅋ", 20), ""},
		{"a wall of one letter", strings.Repeat("a", 120), low},
		{"zalgo", "h\u0335\u0321\u031b\u0319ello", low},
		{"one hidden character", "bu\u200by", high},
		{"some hidden characters", "b\u200bu\u200by\u200bi\u200bt", medium},
		{"Russian capitals", "ЭТО САМЫЙ ЛУЧШИЙ СТРИМ В МИРЕ", medium},
		{"Chinese has no capitals", strings.Repeat("今天的音乐很好听。", 10), ""},
	} {
		refuses := false
		for _, level := range levels {
			refuses = refuses || level == test.from
			message := newWritten(cleanText(test.text))
			if got := protectionOf(level).isFlood(message.rendered, message.readable, message.hidden); got != refuses {
				t.Errorf("%s at %s: refused = %t, want %t (%+v)", test.name, level, got, refuses, shapeOf(message.readable))
			}
		}
	}
}

func TestMessagesStayOnOneLine(t *testing.T) {
	for raw, want := range map[string]string{
		"hello **you**":                "<p>hello <strong>you</strong></p>",
		"a\n\nb":                       "<p>a b</p>",
		"a<br><br/><BR>b":              "<p>a b</p>",
		"<p>a</p><p>b</p><pre>c</pre>": "<p>a b c</p>",
		"<script>alert(1)</script>":    "",
		"<br><p></p>":                  "",
		"1 < 2 & 3":                    "<p>1 &lt; 2 &amp; 3</p>",
		"<img src=x onerror=alert(1)>": "",
	} {
		text, _ := cleanText(raw)
		if got, _, _ := renderChannelMessage(text); got != want {
			t.Errorf("%q became %q, want %q", raw, got, want)
		}
	}
}
