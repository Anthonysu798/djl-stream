package moderation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/authrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

// oneChannel has a channel in which every chat user takes part.
type oneChannel struct{}

func (oneChannel) ChatRoom(channelID string) (*models.ChatRoom, error) {
	return &models.ChatRoom{ChannelID: channelID, Settings: models.DefaultChatSettings()}, nil
}

func (oneChannel) ChatMember(_, userID string) (*models.ChatMember, error) {
	return &models.ChatMember{AccountID: userID, Username: userID, MayChat: true}, nil
}

// In which channels somebody is, and with what, is not for the moderators of
// the server's own chat.
func TestModeratorsSeeConnectionsToTheirOwnChat(t *testing.T) {
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	users, messages := userrepository.New(ds), chatmessagerepository.New(ds)
	chatSvc := chat.New(chat.Deps{
		GetStatus:             func() models.Status { return models.Status{} },
		ConfigRepository:      configrepository.New(ds),
		AuthRepository:        authrepository.New(ds),
		ChatMessageRepository: messages,
		UserRepository:        users,
		Rooms:                 oneChannel{},
	})
	go chatSvc.Run()
	server := httptest.NewServer(http.HandlerFunc(chatSvc.HandleWebsocketConnection))
	t.Cleanup(server.Close)

	person, token, err := users.CreateAnonymousUser("person")
	if err != nil {
		t.Fatal(err)
	}
	moderator, moderatorToken, err := users.CreateAnonymousUser("moderator")
	if err != nil {
		t.Fatal(err)
	}
	if err := users.SetModerator(moderator.ID, true); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"", "&channel=red", "&channel=blue"} {
		conn, response, err := websocket.DefaultDialer.Dial(
			"ws"+strings.TrimPrefix(server.URL, "http")+"/ws?accessToken="+token+query, http.Header{"User-Agent": {"browser" + query}},
		)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		t.Cleanup(func() { _ = conn.Close() })
	}
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(time.Millisecond) {
		if clients, _ := chatSvc.GetClientsForUser(person.ID); len(clients) == 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the person is not in all chats")
		}
	}

	handler := New(Deps{Chat: chatSvc, ChatMessageRepository: messages, UserRepository: users})
	connections := func(serve http.HandlerFunc) string {
		w := httptest.NewRecorder()
		serve(w, httptest.NewRequest(http.MethodGet, "/api/moderation/chat/user/"+person.ID+"?accessToken="+moderatorToken, nil))
		var details struct {
			ConnectedClients []struct{ UserAgent string }
		}
		if err := json.Unmarshal(w.Body.Bytes(), &details); err != nil {
			t.Fatalf("status %d: %v", w.Code, err)
		}
		if len(details.ConnectedClients) == 1 {
			return details.ConnectedClients[0].UserAgent
		}
		return strings.Repeat("*", len(details.ConnectedClients))
	}
	asModerator := middleware.New(middleware.Deps{UserRepository: users}).RequireUserModerationScopeAccesstoken(handler.GetUserDetails)
	if got := connections(asModerator); got != "browser" {
		t.Errorf("a moderator sees %q", got)
	}
	// An integration with the rights of the admin.
	if got := connections(handler.GetUserDetails); got != "***" {
		t.Errorf("the admin sees %q", got)
	}
}
