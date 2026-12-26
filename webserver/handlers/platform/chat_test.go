package platform

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// newChatSite has the channels of olga, whose moderator is mia, and paul.
func newChatSite(t *testing.T) (site *channelSite, olga, paul *models.Channel) {
	t.Helper()
	site = newChannelSite(t, "olga", "mia", "paul", "vic")
	site.ChatMessageRepository = chatmessagerepository.New(site.ds)
	site.Chat = chat.New(chat.Deps{
		ConfigRepository:      site.ConfigRepository,
		ChatMessageRepository: site.ChatMessageRepository,
		Rooms:                 site.Channels,
		Activity:              site.Levels,
	})
	expectAnswer(t, "make mia a moderator", site.ask("olga", "", onPerson("olga", "mia", site.AddChannelModerator)), http.StatusNoContent, "")

	channel := func(handle string) *models.Channel {
		channel, err := site.Channels.ChannelByHandle(handle)
		if err != nil {
			t.Fatal(err)
		}
		return channel
	}
	return site, channel("olga"), channel("paul")
}

func (s *channelSite) write(channelID, id string, author *models.Channel) {
	s.ChatMessageRepository.SaveUserMessage(events.UserMessageEvent{
		Event:        events.Event{ID: id, Type: events.MessageSent, Timestamp: time.Now(), ChannelID: channelID},
		UserEvent:    events.UserEvent{User: &models.User{ID: author.OwnerUserID}},
		MessageEvent: events.MessageEvent{Body: "<p>" + id + "</p>"},
	})
}

func (s *channelSite) messages(handle string) []map[string]any {
	s.t.Helper()
	return readAnswer[[]map[string]any](s.t, s.ask("", "", onChannel(handle, s.GetChannelChat)))
}

func idsOf(messages []map[string]any) string {
	var ids []string
	for _, message := range messages {
		ids = append(ids, message["id"].(string))
	}
	return strings.Join(ids, " ")
}

func TestChannelChat(t *testing.T) {
	s, olga, paul := newChatSite(t)
	s.write(olga.ID, "first", olga)
	s.write(olga.ID, "second", paul)
	s.write(paul.ID, "elsewhere", paul)
	s.write(models.MainChannelID, "own", paul)

	messages := s.messages("OLGA")
	if got := idsOf(messages); got != "first second" {
		t.Fatalf("olga has %q", got)
	}
	first, second := messages[0]["user"].(map[string]any), messages[1]["user"].(map[string]any)
	if first["displayName"] != "olga" || first["role"] != "owner" || first["level"] != 1.0 || second["displayName"] != "paul" || second["role"] != nil {
		t.Errorf("the authors are %v and %v", first, second)
	}

	own := s.messages("Main")
	if got := idsOf(own); got != "own" {
		t.Fatalf("the server's own chat has %q", got)
	}
	author := own[0]["user"].(map[string]any)
	if _, ok := author["level"]; ok {
		t.Errorf("the server's own chat has levels: %v", author)
	}
	// Otherwise both look the same.
	delete(first, "level")
	delete(first, "role")
	delete(author, "scopes")
	for _, pair := range [][2]map[string]any{{messages[0], own[0]}, {first, author}} {
		for key := range pair[1] {
			if _, ok := pair[0][key]; !ok {
				t.Errorf("messages of a channel have no %q", key)
			}
		}
		if len(pair[0]) != len(pair[1]) {
			t.Errorf("%v and %v", pair[0], pair[1])
		}
	}

	if got := s.ask("", "", onChannel("vic", s.GetChannelChat)); strings.TrimSpace(got.Body.String()) != "[]" {
		t.Errorf("a chat without messages is %s", got.Body)
	}
	expectAnswer(t, "nobody's chat", s.ask("", "", onChannel("nobody", s.GetChannelChat)), http.StatusNotFound, codeNotFound)
	if err := s.ConfigRepository.SetChatDisabled(true); err != nil {
		t.Fatal(err)
	}
	expectAnswer(t, "the server's own chat when it is off", s.ask("", "", onChannel("main", s.GetChannelChat)), http.StatusNotFound, codeNotFound)
	if got := idsOf(s.messages("olga")); got != "first second" {
		t.Errorf("olga has %q when the server's own chat is off", got)
	}
}

func TestHideChannelMessages(t *testing.T) {
	s, olga, paul := newChatSite(t)
	s.write(olga.ID, "one", paul)
	s.write(olga.ID, "two", paul)
	s.write(paul.ID, "elsewhere", paul)
	s.write(models.MainChannelID, "own", paul)
	hide := func(username, handle, body string) (int, string) {
		w := s.ask(username, body, onChannel(handle, s.HideChannelMessages))
		var refusal generated.PlatformError
		_ = json.Unmarshal(w.Body.Bytes(), &refusal)
		return w.Code, refusal.Code
	}

	all := `{"ids":["one","elsewhere","own"],"visible":false}`
	for _, test := range []struct {
		name, username, handle, body string
		status                       int
		code                         string
	}{
		{"a guest", "", "olga", all, http.StatusUnauthorized, codeSignedOut},
		{"a viewer", "vic", "olga", all, http.StatusForbidden, codeForbidden},
		{"the owner of another channel", "paul", "olga", all, http.StatusForbidden, codeForbidden},
		{"a moderator of another channel", "mia", "paul", all, http.StatusForbidden, codeForbidden},
		{"in the server's own chat", "olga", "main", all, http.StatusNotFound, codeNotFound},
		{"no messages", "olga", "olga", `{"ids":[],"visible":false}`, http.StatusBadRequest, codeInvalid},
		{"an empty id", "olga", "olga", `{"ids":[""],"visible":false}`, http.StatusBadRequest, codeInvalid},
		{"too many", "olga", "olga", `{"ids":["` + strings.Repeat(`x","`, maxHiddenMessages) + `x"],"visible":false}`, http.StatusBadRequest, codeInvalid},
	} {
		if status, code := hide(test.username, test.handle, test.body); status != test.status || code != test.code {
			t.Errorf("%s: %d %q", test.name, status, code)
		}
	}
	visible := func() string {
		return fmt.Sprintf("%s, %s, %s", idsOf(s.messages("olga")), idsOf(s.messages("paul")), idsOf(s.messages("main")))
	}
	if got := visible(); got != "one two, elsewhere, own" {
		t.Fatalf("somebody without the role hid something: %s", got)
	}

	for username, id := range map[string]string{"mia": "one", "olga": "two"} {
		if status, _ := hide(username, "olga", `{"ids":["`+id+`","elsewhere","own"],"visible":false}`); status != http.StatusNoContent {
			t.Errorf("%s: %d", username, status)
		}
	}
	if got := visible(); got != ", elsewhere, own" {
		t.Errorf("after hiding: %s", got)
	}
	if status, _ := hide("mia", "olga", `{"ids":["one"],"visible":true}`); status != http.StatusNoContent || visible() != "one, elsewhere, own" {
		t.Errorf("after showing one: %d, %s", status, visible())
	}
}

// The chat socket tells the rules with the fields that the API has.
func TestChatRulesAreThoseOfTheAPI(t *testing.T) {
	fields := func(v any) map[string]any {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	settings := models.ChatSettings{
		Protection: models.ChatProtectionHigh, SlowModeSeconds: 1, FollowersOnlyMinutes: 2, MinAccountAgeMinutes: 3, MinLevel: 4,
		AllowLinks: true, BlockedWords: []string{"secret"}, Rules: "Be kind.",
	}
	if socket, api := fields(events.ChatRulesFrom(settings)), fields(toChatSettings(settings).Rules); !reflect.DeepEqual(socket, api) {
		t.Errorf("the socket has %v and the API %v", socket, api)
	}
}
