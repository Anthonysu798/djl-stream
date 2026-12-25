package chat

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/authrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
)

// newStoredService is a chat service on the database at path, as after a start
// of the server.
func newStoredService(t *testing.T, path string) *Service {
	t.Helper()
	ds, err := datastore.SetupPersistence(path, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })

	s := New(Deps{
		GetStatus:             func() models.Status { return models.Status{Online: true} },
		Datastore:             ds,
		ConfigRepository:      configrepository.New(ds),
		AuthRepository:        authrepository.New(ds),
		ChatMessageRepository: chatmessagerepository.New(ds),
		UserRepository:        userrepository.New(ds),
		Webhooks: webhooks.New(webhooks.Deps{
			GetStatus:         func() models.Status { return models.Status{} },
			ConfigRepository:  moderationTestConfig{},
			WebhookRepository: moderationTestWebhookRepository{},
		}),
	})
	s.chatMessagesSentCounter = prometheus.NewGauge(prometheus.GaugeOpts{Name: "test"})
	return s
}

func (s *Service) join(id uint, token string) *Client {
	client := &Client{
		Id: id, server: s, send: make(chan []byte, 32), accessToken: token,
		User: s.userRepository.GetUserByToken(token),
	}
	s.clients[id] = client
	return client
}

// receives sends an event from the client and returns what it gets back.
func (c *Client) receives(event string) string {
	c.server.eventReceived(chatClientEvent{client: c, data: []byte(event)})
	var received strings.Builder
	for range len(c.send) {
		received.Write(<-c.send)
	}
	return received.String()
}

const (
	hello   = `{"type":"CHAT","body":"hello there"}`
	newName = `{"type":"NAME_CHANGE","newName":"shouting"}`
)

func TestTimeoutHoldsEverywhereUntilItIsOver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chat.db")
	s := newStoredService(t, path)
	user, token, err := s.userRepository.CreateAnonymousUser("visitor")
	if err != nil {
		t.Fatal(err)
	}
	first, second := s.join(1, token), s.join(2, token)

	setTimeout := func(s *Service, until time.Time) {
		t.Helper()
		if err := s.userRepository.SetTimeout(user.ID, &until); err != nil {
			t.Fatal(err)
		}
		if err := s.SendConnectedClientInfoToUser(user.ID); err != nil {
			t.Fatal(err)
		}
	}
	isRefused := func(when string, client *Client) {
		t.Helper()
		for _, event := range []string{hello, newName} {
			received := client.receives(event)
			if !strings.Contains(received, "You are timed out. You can write again in 10 minutes.") {
				t.Errorf("%s: client %d got %s", when, client.Id, received)
			}
			if strings.Contains(received, "hello there") || strings.Contains(received, "oldName") {
				t.Errorf("%s: client %d could write: %s", when, client.Id, received)
			}
		}
	}

	setTimeout(s, time.Now().Add(10*time.Minute))
	for _, client := range []*Client{first, second} {
		var info struct{ TimeoutUntil, Timestamp time.Time }
		if err := json.Unmarshal(<-client.send, &info); err != nil {
			t.Fatal(err)
		}
		if left := info.TimeoutUntil.Sub(info.Timestamp); left < 9*time.Minute || left > 10*time.Minute {
			t.Errorf("client %d was told %s", client.Id, left)
		}
	}
	isRefused("first tab", first)
	isRefused("second tab", second)

	restarted := newStoredService(t, path)
	returned := restarted.join(1, token)
	isRefused("after a restart", returned)

	// Nothing has to happen for it to end.
	setTimeout(restarted, time.Now().Add(20*time.Millisecond))
	time.Sleep(30 * time.Millisecond)
	if received := returned.receives(hello); !strings.Contains(received, "hello there") || strings.Contains(received, "timed out") {
		t.Errorf("after the timeout: %s", received)
	}
}

func TestTimeoutIsNotShownToOthers(t *testing.T) {
	s := newStoredService(t, ":memory:")
	until := time.Now().Add(time.Hour)
	message, err := json.Marshal(&models.User{ID: "visitor", TimeoutUntil: &until})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(message), "imeout") {
		t.Errorf("the public user has the timeout: %s", message)
	}

	user, token, _ := s.userRepository.CreateAnonymousUser("visitor")
	_, otherToken, _ := s.userRepository.CreateAnonymousUser("other")
	client, other := s.join(1, token), s.join(2, otherToken)
	_ = s.userRepository.SetTimeout(user.ID, &until)
	client.receives(hello)
	if len(other.send) != 0 {
		t.Errorf("somebody else got %s", <-other.send)
	}
}

func TestBlockedWordsAreForVisitors(t *testing.T) {
	s := newStoredService(t, ":memory:")
	_, token, _ := s.userRepository.CreateAnonymousUser("visitor")
	client := s.join(1, token)

	message := func(body string) []byte {
		data, _ := json.Marshal(map[string]string{"type": "CHAT", "body": body})
		return data
	}
	if client.usesBlockedWord(message("a turnip")) {
		t.Error("refused before there is a list")
	}

	if err := s.configRepository.SetChatBlockedWords([]string{"turnip", "死ね"}); err != nil {
		t.Fatal(err)
	}
	s.ReloadBlockedWords()

	for body, want := range map[string]bool{
		"A Turnip!":                           true,
		"tur**ni**p":                          true,
		"tur<em></em>nip":                     true,
		"t&#117;rnip":                         true,
		"[look](https://example.com/turnip)":  true,
		"お前死ねよ":                               true,
		"turnips":                             false,
		"hello *there*":                       false,
		"tur\n\nnip":                          false,
		"[strong](https://example.com/) <em>": false,
	} {
		if got := client.usesBlockedWord(message(body)); got != want {
			t.Errorf("%q refused = %t, want %t", body, got, want)
		}
	}

	// The body is checked whatever the event says it is.
	for _, data := range []string{
		`{"type":"CHAT","body":"turnip","Type":"NAME_CHANGE"}`,
		`{"type":"CHAT","body":"hello","Body":"turnip"}`,
	} {
		if !client.usesBlockedWord([]byte(data)) {
			t.Errorf("%s was let through", data)
		}
	}

	client.User.Scopes = []string{models.ModeratorScopeKey}
	if client.usesBlockedWord(message("turnip")) {
		t.Error("a moderator was refused")
	}
}
