package wordfilter

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Whatever the list and the message are, the work is limited, and a message
// that needs more than that is not let through.
func TestWorkIsLimited(t *testing.T) {
	list := make([]string, MaxWords)
	for i := range list {
		list[i] = "*" + strings.Repeat("a*", 20) + fmt.Sprint("z", i)
	}
	// Longer than the server accepts, because nothing shorter gets this far.
	message := numbered(200_000, func(i int) string { return strings.Repeat("a", 50) + fmt.Sprint("y", i) })
	c := New(list).newCheck()
	if !c.blocks(message) {
		t.Error("let through")
	}
	if c.work > maxWork+10_000 {
		t.Errorf("%d steps, want at most %d", c.work, maxWork)
	}
}

func TestBlocks(t *testing.T) {
	tests := []struct {
		word    string
		blocked []string
		allowed []string
	}{
		{
			"ass",
			[]string{"ass", "You ASS!", "ass-hat", "(ass)", "ass's", "a$$", "@ss", "a$s!!", "assss", "a.s.s", "ａｓｓ", "𝐚𝐬𝐬", "a\u200bss", "a\u0336s\u0336s\u0336"},
			[]string{"class", "assume", "bass", "as", "the A55 road", "455", "a s", "assassin"},
		},
		{
			"shit",
			[]string{"sh1t", "$hit", "5hit", "sh!t", "shiiiit", "s h i t", "that s h ! t again", "ѕhіt", "$H!T!!!", "||shit||", "oh,shit.", "shit\nhappens"},
			[]string{"shift", "shirt", "Shi", "1417", "sh", "shitake", "hit!", "s hit"},
		},
		{"hell", []string{"hell", "he11", "hellll", "what the h3ll"}, []string{"he'll", "hello", "h e l l o", "shell", "heil", "h311"}},
		{"god", []string{"God", "g0d", "oh my god"}, []string{"good", "goood", "gooood", "gods", "g00d"}},
		{"ano", []string{"ano"}, []string{"año", "feliz año", "piano"}},
		{"schon", []string{"schon"}, []string{"schön"}},
		{"fail", []string{"fa1l", "FAIL"}, []string{"fall", "fa11s"}},
		{"kill", []string{"k1ll", "ki11", "kiiill"}, []string{"kiln", "kil", "ill", "k111"}},
		{"cop", []string{"cop", "c0p"}, []string{"сор", "copy", "coop"}},
		{"сука", []string{"сука", "СУКА", "cукa"}, []string{"сук", "барсука"}},
		{"don", []string{"don", "Don's hat"}, []string{"don't", "donut"}},
		{"connard", []string{"connard", "l'connard", "quel connard"}, []string{"connards"}},
		{"straße", []string{"STRASSE", "Straße"}, []string{"strasse7"}},
		{"mp3", []string{"mp3", "MP3!"}, []string{"mpe", "mp4"}},
		{"b0b", []string{"b0b"}, []string{"bob"}},
		{"a$$", []string{"a$$"}, []string{"ass"}},
		{"bad*", []string{"bad", "badly", "BADDEST", "b4dly", "b@dly"}, []string{"abad", "ba d", "big"}},
		{"heck*", []string{"heeeeckers", "h3ck", "heckkkk"}, []string{"check"}},
		{"*bad*", []string{"notbadly", "bad"}, []string{"bed", "b a t"}},
		{"b*d", []string{"bad", "bd", "bird"}, []string{"bad1y", "birds", "b d"}},
		{"go  away", []string{"go away", "Go, AWAY", "please go\naway now", "go aw4y"}, []string{"go far away", "ego away", "going away"}},
		{"kill your*", []string{"kill yourself", "k1ll yoursel"}, []string{"kill you", "skill yourself"}},
		{"bad-word", []string{"bad-word", "bad word"}, []string{"bad", "word"}},
		{"死ね", []string{"死ね", "お前死ねよ", "はやく死ね！"}, []string{"死", "死なない", "しね"}},
		{"傻逼", []string{"你是傻逼吗", "傻逼"}, []string{"傻", "逼傻"}},
		{"バカ", []string{"バカ", "このバカやろう", "ﾊﾞｶ"}, []string{"カバ"}},
		{"馬*鹿", []string{"馬鹿", "馬と鹿"}, []string{"鹿馬", "馬。鹿"}},
		{"ass", []string{"これはassです"}, []string{"これはclassです"}},
		{"Tシャツ", []string{"このTシャツ", "tシャツ"}, []string{"ATシャツ", "シャツ"}},
		{"ควย", []string{"ไอ้ควยเอ้ย"}, []string{"ควาย"}},
		{"바보", []string{"바보", "너 바보!"}, []string{"바보야"}},
		{"바보*", []string{"바보야"}, nil},
		{"\U0001f595", []string{"\U0001f595", "hey\U0001f595\U0001f3fdyou"}, []string{"\U0001f44d"}},
		{"c++", []string{"I like c++", "C++!"}, []string{"abc++", "c"}},
		{":(", []string{"oh :("}, []string{"oh :)"}},
	}

	for _, test := range tests {
		filter := New([]string{"unrelated", test.word, "*other*"})
		for _, text := range test.blocked {
			if !filter.Blocks(text) {
				t.Errorf("%q should block %q", test.word, text)
			}
		}
		for _, text := range test.allowed {
			if filter.Blocks(text) {
				t.Errorf("%q should not block %q", test.word, text)
			}
		}
	}
}

func TestSpelledOut(t *testing.T) {
	filter := New([]string{"shit", "ass", "tit", "bad", "ace", "hell", "wtf", "bade", "imo"})

	for _, text := range []string{
		"s h i t", "s  h  i  t", "s   h   i   t", "s..h..i..t", "s...h...i...t", "s - h - i - t",
		"s__h__i__t", "S. H. I. T.", "s, h, i, t", "s h  i.t", "$  h  1  t", "a  s  s", "a..s..s",
		"you t - i - t", "s\nh\ni\nt", "w...t...f", "a s h i t", "I s h i t",
	} {
		if !filter.Blocks(text) {
			t.Errorf("%q should be blocked", text)
		}
	}
	for _, text := range []string{
		"The novel by A. S. S. Byatt is great", "T. I. T. Smith wrote it", "I got B, A, D and an F",
		"vitamins A, C, E and K", "options a, s, s or d", "I... I... I am not sure", "Well... a... b... c",
		"J. R. R. Tolkien and C. S. Lewis", "plan A - B - C - D", "a) b) c) d)", "1, 2, 3, 4",
		"s    h    i    t", "a s l", "c l a s s", "Was it her? He: I. T. was down", "so... he... is... tired",
	} {
		if filter.Blocks(text) {
			t.Errorf("%q should not be blocked", text)
		}
	}
}

// An ordinary message is never refused for being too much work.
func TestLongOrdinaryMessage(t *testing.T) {
	var list []string
	for i := range MaxWords / 4 {
		word := fmt.Sprintf("%c%cx%cz", 'a'+i%26, 'a'+i/26, 'a'+i%7)
		list = append(list, word, "*"+word+"*", word+" "+word, "死"+word)
	}
	var message strings.Builder
	for i := 0; message.Len() < 2000; i++ {
		message.WriteString([]string{"hello", "everyone", "what", "a", "great", "stream", "tonight,", "I", "can't", "wait!", "ha", "2nite", "$5"}[i%13])
		fmt.Fprintf(&message, " w%cord%c ", 'a'+i%26, 'a'+i/26%26)
	}
	c := New(list).newCheck()
	if c.blocks(message.String()) {
		t.Error("refused")
	}
	if c.work > maxWork/10 {
		t.Errorf("took %d of %d steps", c.work, maxWork)
	}
}

func TestNoWords(t *testing.T) {
	var missing *Filter
	for _, filter := range []*Filter{missing, New(nil), New([]string{"", " ", "*", "a*"})} {
		if filter.Blocks("any word") {
			t.Error("blocked without words")
		}
	}
}

func TestClean(t *testing.T) {
	words, err := Clean([]string{" one ", "", "One", "two  words", "死*"})
	if err != nil || strings.Join(words, "|") != "one|two words|死*" {
		t.Errorf("Clean = %q, %v", words, err)
	}

	tooMany := make([]string, MaxWords+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprint("word", i)
	}
	if _, err := Clean(tooMany[1:]); err != nil {
		t.Errorf("%d words: %v", MaxWords, err)
	}
	for _, words := range [][]string{tooMany, {strings.Repeat("a", MaxWordLength+1)}, {strings.Repeat("ﷺ", MaxWordLength)}, {"*"}, {"**"}, {"a*"}, {"\u200b"}} {
		if _, err := Clean(words); err == nil {
			t.Errorf("%.40q should be refused", words)
		}
	}
}

// numbered joins different words up to a size.
func numbered(size int, word func(i int) string) string {
	var text strings.Builder
	for i := 0; text.Len() < size-len(word(i)); i++ {
		text.WriteString(word(i) + " ")
	}
	return text.String()
}

// The slowest messages somebody can send against the longest list.
func TestCostIsBounded(t *testing.T) {
	const size = 2048
	word := func(i int) string {
		return string([]rune{rune('a' + i%26), rune('a' + i/26%26), rune('a' + i/676%26)})
	}
	lists := map[string]func(i int) string{
		"words":     func(i int) string { return "a" + strings.Repeat("il", 20) + word(i) },
		"wildcards": func(i int) string { return "*a*a*a*a*a*" + word(i) },
		"phrases":   func(i int) string { return "a a a a a " + word(i) },
		"parts":     func(i int) string { return "死*a*a*a" + word(i) },
		"same shape": func(i int) string {
			letters := []byte(strings.Repeat("i", 49))
			for bit := range 9 {
				if i>>bit&1 == 1 {
					letters[bit*5] = 'l'
				}
			}
			return string(letters) + "t"
		},
		"one letter many times":       func(i int) string { return strings.Repeat("*a", 20) + "*" + word(i) + "*" },
		"one sign and many wildcards": func(i int) string { return "死" + strings.Repeat("*a", 22) + word(i) },
		"wide":                        func(i int) string { return "*" + word(i) + "*e*" + word(i/2) + "*" },
		"signs":                       func(i int) string { return "死*a*" + word(i) + "*b" },
	}
	var words strings.Builder
	for i := 0; words.Len() < size; i++ {
		words.WriteString(word(i) + " ")
	}
	messages := map[string]string{
		"one letter":  strings.Repeat("a", size),
		"letters":     strings.Repeat("a ", size/2),
		"digits":      "a" + strings.Repeat("1!il", size/4),
		"disguised":   strings.Repeat("a1a@", size/4),
		"expanding":   strings.Repeat("ﷺ", size/3),
		"words":       words.String(),
		"unspaced":    strings.Repeat("死a", size/4),
		"apostrophes": strings.Repeat("a'", size/2),
		// Fits all but the end of the words of the same shape.
		"near misses": numbered(size, func(i int) string {
			return strings.Repeat("i", 1+i%4) + strings.Repeat("1", 40) + strings.Repeat("l", 1+i/4) + "t"
		}),
		"mixed strokes": numbered(size, func(i int) string {
			return strings.Repeat("1!", 50+i) + "iitt"
		}),
		"wide words":   numbered(size, func(i int) string { return strings.Repeat("a4@", 60) + word(i) }),
		"many strokes": numbered(size, func(i int) string { return strings.Repeat("1!|", 40) + word(i) + "t" }),
		"disguised a":  numbered(size, func(i int) string { return "a4@a4@a4@a4@a4@a4@" + word(i) }),
		"one sign":     "死" + strings.Repeat("a", size-3),
		"all letters":  "死" + strings.Repeat("abcdefghijklmnopqrstuvwxyz", size/26-1),
		"many accents": "a" + strings.Repeat("\u0301", size/2),
	}

	for listName, entry := range lists {
		list := make([]string, MaxWords)
		for i := range list {
			list[i] = entry(i)
		}
		filter := New(list)
		for name, message := range messages {
			start := time.Now()
			filter.Blocks(message)
			took := time.Since(start)
			t.Logf("%s, %s: %s", listName, name, took)
			// It takes some 50 ms, and 20 times that with the race detector, or more
			// on a busy machine. A list that costs too much takes minutes.
			if took > 20*time.Second {
				t.Errorf("%s against %s took %s", name, listName, took)
			}
		}
	}
}

func TestNamesThatLookAlike(t *testing.T) {
	const name = "real_streamer"
	for _, alike := range []string{
		"real_streamer", "Real_Streamer", "real_streamer\u200b", "\u2066real_streamer\u2069", " real streamer ", "real-streamer", "real.streamer", "real__streamer",
		"ｒｅａｌ_streamer", "𝓻𝓮𝓪𝓵_streamer", "rеal_strеamer", "réal_streamer", "real_streame\u0301r",
	} {
		if key := NameKey(alike); key != name {
			t.Errorf("%q has the key %q", alike, key)
		}
	}
	for _, other := range []string{"realstreamer", "real_streamer1", "rea1_streamer", "real_streamers"} {
		if NameKey(other) == name {
			t.Errorf("%q is not the same name", other)
		}
	}
	for name, key := range map[string]string{"": "", "___": "", "名前": "名前", "user_100": "user_100"} {
		if got := NameKey(name); got != key {
			t.Errorf("%q has the key %q, want %q", name, got, key)
		}
	}
}
