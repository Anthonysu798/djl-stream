package wordfilter

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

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
	}
	var words strings.Builder
	for i := 0; words.Len() < size; i++ {
		words.WriteString(word(i) + " ")
	}
	messages := map[string]string{
		"one letter":   strings.Repeat("a", size),
		"letters":      strings.Repeat("a ", size/2),
		"digits":       "a" + strings.Repeat("1!il", size/4),
		"disguised":    strings.Repeat("a1a@", size/4),
		"expanding":    strings.Repeat("ﷺ", size/3),
		"words":        words.String(),
		"unspaced":     strings.Repeat("死a", size/4),
		"apostrophes":  strings.Repeat("a'", size/2),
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
			// Far more than it takes, so that a busy machine passes.
			if took > 2*time.Second {
				t.Errorf("%s against %s took %s", name, listName, took)
			}
		}
	}
}
