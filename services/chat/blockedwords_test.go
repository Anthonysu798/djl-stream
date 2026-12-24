package chat

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
)

func withBlockedWords(t *testing.T, words ...string) (*Service, *Client, *Client) {
	t.Helper()
	s := newStoredService(t, ":memory:")
	if err := s.configRepository.SetChatBlockedWords(words); err != nil {
		t.Fatal(err)
	}
	s.ReloadBlockedWords()

	_, token, err := s.userRepository.CreateAnonymousUser("visitor")
	if err != nil {
		t.Fatal(err)
	}
	_, otherToken, err := s.userRepository.CreateAnonymousUser("other")
	if err != nil {
		t.Fatal(err)
	}
	return s, s.join(1, token), s.join(2, otherToken)
}

// What the reader sees as one word is one word, whatever markup is inside.
func TestMarkupDoesNotHideAWord(t *testing.T) {
	_, client, _ := withBlockedWords(t, "turnip", "go away")

	for body, want := range map[string]bool{
		"turn[ip](https://example.com)":                         true,
		"[tur](https://example.com)nip":                         true,
		"t[u](https://a.example)[rnip](https://b.example)":      true,
		`tur<a href="https://example.com">nip</a>`:              true,
		"tur<span>nip</span>":                                   true,
		"tur<!-- -->nip":                                        true,
		"tur<wbr>nip":                                           true,
		"tur**n***i*`p`":                                        true,
		`tur<img src="/img/emoji/missing.png">nip`:              true,
		`<img src="/img/emoji/a.png" alt="turnip">`:             true,
		"[hello](https://example.com/turnip)":                   true,
		"[hello](https://example.com/t%75rnip)":                 true,
		"https://example.com/turnip":                            true,
		"[hello](https://example.com) there":                    false,
		"tur\n\nnip":                                            false,
		"tur<br>nip":                                            false,
		"[go](https://example.com/x) then [away](https://b.co)": false,
		"please [tur](https://nip.example.com)":                 false,
	} {
		data, _ := json.Marshal(map[string]string{"type": "CHAT", "body": body})
		if got := client.usesBlockedWord(data); got != want {
			t.Errorf("%q refused = %t, want %t", body, got, want)
		}
	}
}

func TestBlockedWordsInNames(t *testing.T) {
	s, client, other := withBlockedWords(t, "turnip")
	rename := func(name string) string {
		return client.receives(`{"type":"NAME_CHANGE","newName":"` + name + `"}`)
	}

	for _, name := range []string{"Turnip", "a turn1p", "t.u.r.n.i.p"} {
		if received := rename(name); !strings.Contains(received, "You cannot change your name to") {
			t.Errorf("%s: the visitor got %s", name, received)
		}
		if client.User.DisplayName != "visitor" {
			t.Errorf("the name is now %q", client.User.DisplayName)
		}
		if len(other.send) != 0 {
			t.Errorf("%s: somebody else got %s", name, <-other.send)
		}
	}

	rename("turnips")
	if name := s.userRepository.GetUserByID(client.User.ID).DisplayName; name != "turnips" {
		t.Errorf("a name without the word was refused, it is %q", name)
	}

	// The list came later than this name, which stays and can be used.
	if err := s.configRepository.SetChatBlockedWords([]string{"turnips"}); err != nil {
		t.Fatal(err)
	}
	s.ReloadBlockedWords()
	if received := client.receives(hello); !strings.Contains(received, "hello there") {
		t.Errorf("somebody whose name was there before got %s", received)
	}

	if err := s.userRepository.SetModerator(client.User.ID, true); err != nil {
		t.Fatal(err)
	}
	if !s.userRepository.GetUserByID(client.User.ID).IsModerator() {
		t.Fatal(models.ModeratorScopeKey, "is missing")
	}
	rename("queen of turnips")
	if name := s.userRepository.GetUserByID(client.User.ID).DisplayName; name != "queen of turnips" {
		t.Errorf("a moderator was refused a name, it is %q", name)
	}
}
