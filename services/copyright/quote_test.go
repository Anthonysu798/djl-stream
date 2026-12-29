package copyright

import (
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"
)

// linesOf checks that every line has the mark and is not too long, and returns them
// without the mark.
func linesOf(t *testing.T, text string) []string {
	t.Helper()
	lines := strings.Split(quoted(text), "\n")
	for i, line := range lines {
		rest, isMarked := strings.CutPrefix(line, quoteMark)
		if _, wide := clusters(rest); !isMarked || wide > quoteWidth || !utf8.ValidString(rest) {
			t.Errorf("line %d has %d columns: %q", i, wide, line)
		}
		lines[i] = rest
	}
	return lines
}

func TestLongLinesAreMarked(t *testing.T) {
	words := strings.Repeat("They showed my film again. ", 40)
	if got := strings.Join(linesOf(t, words), " "); got != strings.TrimSpace(words) {
		t.Errorf("the text became %q", got)
	}
	for _, blank := range []string{" ", "\u2800", "\u00a0", "\u3000", "\u3164", "\u115f", "\uffa0", "\u2003", "\u200b", "\u2060", "\u00ad", "\U000e0020", "\u200d", "\ufffc", "\u180e"} {
		gap := strings.Repeat(blank, 400) + " "
		lines := linesOf(t, "They showed my film. "+gap+"DJL Stream closes your channel. "+gap+".")
		if got := strings.Join(lines, " "); got != "They showed my film. DJL Stream closes your channel. ." {
			t.Errorf("with %+q it became %q", blank, got)
		}
	}
	if got := quoted("a\n\n \u2800\n\u3164\n\nb\n"); got != "| a\n| \n| b\n| " {
		t.Errorf("empty lines became %q", got)
	}
}

func TestTextWithoutSpaces(t *testing.T) {
	for name, text := range map[string]string{
		"Chinese":  strings.Repeat("他们播放了我的电影而没有得到许可，", 30),
		"Thai":     strings.Repeat("พวกเขาฉายภาพยนตร์ของฉันโดยไม่ได้รับอนุญาตที่นี่", 20),
		"accents":  strings.Repeat("e\u0301a\u0308\u0323", 200),
		"families": strings.Repeat("👨‍👩‍👧‍👦👋🏽", 60),
	} {
		lines := linesOf(t, text)
		if len(lines) < 3 || strings.Join(lines, "") != text {
			t.Errorf("%s became %q", name, lines)
		}
		for _, line := range lines {
			if first, _ := utf8.DecodeRuneInString(line); unicode.Is(unicode.M, first) || first == zeroWidthJoiner || (first >= 0x1f3fb && first <= 0x1f3ff) {
				t.Errorf("%s: a line starts within a letter: %q", name, line)
			}
			if strings.HasSuffix(line, "\u200d") {
				t.Errorf("%s: a line ends within a letter: %q", name, line)
			}
		}
	}
	// Such a text goes on in the line of what is before it.
	if lines := linesOf(t, "电影 "+strings.Repeat("他们播放了我的电影", 10)); !strings.HasPrefix(lines[0], "电影 他们") {
		t.Errorf("a line of its own: %q", lines)
	}
	// Words of Persian and Hindi keep what joins their letters.
	for _, word := range []string{"می\u200cخواهم", "क्\u200dष", "🏳️‍🌈"} {
		if got := quoted(word); got != quoteMark+word {
			t.Errorf("%q became %q", word, got)
		}
	}
}

func TestLinksStayReadable(t *testing.T) {
	short := "https://claims.example/works/harbour-lights?edition=2019"
	lines := linesOf(t, "The original of this song of mine is here since 2019: "+short+" and nowhere else")
	if len(lines) < 2 || !strings.HasPrefix(lines[1], short+" and") {
		t.Errorf("a short link: %q", lines)
	}
	long := "https://claims.example/" + strings.Repeat("harbour-lights/2019/", 12) + "?token=" + strings.Repeat("a1b2c3d4", 30)
	lines = linesOf(t, "See "+long)
	if lines[0] != "See" || strings.Join(lines[1:], "") != long {
		t.Errorf("a long link: %q", lines)
	}
	if !strings.HasSuffix(lines[1], "/") {
		t.Errorf("it is broken at %q", lines[1])
	}
}

func TestNothingMakesALineTooLong(t *testing.T) {
	for _, text := range []string{
		strings.Repeat("a\u200d", 3000), strings.Repeat("😀\u200d", 3000), strings.Repeat("🏽", 3000), strings.Repeat("\ufdfd", 3000),
		strings.Repeat("\U0001242b", 3000), strings.Repeat("\u0903", 3000), "e" + strings.Repeat("\u0301", 3000), strings.Repeat("ＷＷ", 3000),
	} {
		start := time.Now()
		for _, line := range linesOf(t, text) {
			if count := utf8.RuneCountInString(line); count > quoteWidth*(maxMarks+1) {
				t.Errorf("a line has %d characters: %.40q", count, line)
			}
		}
		if took := time.Since(start); took > 2*time.Second {
			t.Errorf("%.10q took %v", text, took)
		}
	}
}

func TestOnlyNamesOfTimeZones(t *testing.T) {
	for _, name := range []string{"America/Toronto", "America/Argentina/Buenos_Aires", "Asia/Calcutta", "Asia/Kolkata", "UTC", "Etc/GMT+5"} {
		if !isTimeZone(name) {
			t.Errorf("%q is refused", name)
		}
	}
	for _, name := range []string{
		"", "Local", "Factory", "America", "america/toronto", "America/", "America//Toronto", "/America/Toronto", " UTC", "America/Toronto\r\nX: 1",
		"America" + strings.Repeat("/", 900) + "Toronto", "posix/America/Toronto", "../zoneinfo/UTC", "posixrules", "UTC\n",
	} {
		if isTimeZone(name) {
			t.Errorf("%.40q is accepted", name)
		}
	}
	if len(timeZones()) < 500 {
		t.Errorf("there are %d zones", len(timeZones()))
	}
	for name := range timeZones() {
		if _, err := time.LoadLocation(name); err != nil {
			t.Error(err)
		}
	}
}
