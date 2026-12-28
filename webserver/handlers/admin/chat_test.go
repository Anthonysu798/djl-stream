package admin

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/authrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/persistence/webhookrepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

func TestBanIPAddressRejectsInvalidValue(t *testing.T) {
	handler := &Admin{}
	for _, body := range []string{
		`{"value": "not-an-ip"}`,
		`{"value": true}`,
		`{"value": 123}`,
		`{"value": ["127.0.0.1"]}`,
	} {
		t.Run(body, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			rr := httptest.NewRecorder()

			handler.BanIPAddress(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Errorf("body %s: got status %d, want %d", body, rr.Code, http.StatusBadRequest)
			}
		})
	}
}

// usersByID stands in for the user repository and records what was changed.
type usersByID struct {
	userrepository.UserRepository
	users   map[string]*models.User
	changed []string
}

func (r *usersByID) GetUserByID(id string) *models.User { return r.users[id] }

func (r *usersByID) SetEnabled(id string, enabled bool, _ string) error {
	r.changed = append(r.changed, fmt.Sprintf("%s enabled=%t", id, enabled))
	return nil
}

func (r *usersByID) SetModerator(id string, isModerator bool) error {
	r.changed = append(r.changed, fmt.Sprintf("%s moderator=%t", id, isModerator))
	return nil
}

func (r *usersByID) SetTimeout(id string, until *time.Time) error {
	minutes := 0.0
	if until != nil {
		minutes = math.Round(time.Until(*until).Minutes())
	}
	r.changed = append(r.changed, fmt.Sprintf("%s timeout=%g", id, minutes))
	return nil
}

func (r *usersByID) GetUserByToken(string) *models.User { return r.users["moderator"] }

type noMessages struct {
	chatmessagerepository.ChatMessageRepository
}

func (noMessages) GetMessageIdsForUserID(string) ([]string, error) { return nil, nil }

func (noMessages) GetMessagesFromUser(string) ([]events.UserMessageEvent, error) { return nil, nil }

// accountsOf has the chat users that belong to an account, and fails for others
// that have an error.
type accountsOf map[string]error

func (a accountsOf) AccountByUserID(userID string) (*models.Account, error) {
	if err, ok := a[userID]; ok {
		return &models.Account{UserID: userID}, err
	}
	return nil, models.ErrAccountNotFound
}

func (a accountsOf) OfUsers(userIDs []string) (map[string]models.UserAccount, error) {
	found := map[string]models.UserAccount{}
	for _, id := range userIDs {
		if err, ok := a[id]; ok && err == nil {
			found[id] = models.UserAccount{ID: "account of " + id, Username: id}
		}
	}
	return found, nil
}

func newUserAdmin() (*Admin, *usersByID, *middleware.Middleware) {
	disabled := time.Now()
	users := &usersByID{users: map[string]*models.User{
		"moderator": {ID: "moderator", Scopes: []string{models.ModeratorScopeKey}},
		"colleague": {ID: "colleague", Scopes: []string{models.ModeratorScopeKey}},
		"visitor":   {ID: "visitor"},
		"banned":    {ID: "banned", DisabledAt: &disabled},
		"bot":       {ID: "bot", IsBot: true},
		"streamer":  {ID: "streamer"},
		"unknown":   {ID: "unknown"},
	}}
	handler := &Admin{
		userRepository:        users,
		accounts:              accountsOf{"streamer": nil, "unknown": errors.New("the database is locked")},
		chatMessageRepository: noMessages{},
		chat:                  chat.New(chat.Deps{}),
	}
	return handler, users, middleware.New(middleware.Deps{UserRepository: users})
}

func TestWhatModeratorsMayDoToUsers(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		byModerator bool
		want        string
	}{
		{"moderator blocks a visitor", `{"userId":"visitor","enabled":false}`, true, "visitor enabled=false"},
		{"moderator lifts a ban", `{"userId":"banned","enabled":true}`, true, ""},
		{"moderator blocks another moderator", `{"userId":"colleague","enabled":false}`, true, ""},
		{"moderator blocks somebody with an account", `{"userId":"streamer","enabled":false}`, true, ""},
		{"moderator blocks somebody who may have an account", `{"userId":"unknown","enabled":false}`, true, ""},
		{"admin blocks somebody with an account", `{"userId":"streamer","enabled":false}`, false, "streamer enabled=false"},
		{"admin lifts a ban", `{"userId":"banned","enabled":true}`, false, "banned enabled=true"},
		{"admin blocks a moderator", `{"userId":"colleague","enabled":false}`, false, "colleague enabled=false"},
		{"nobody has this id", `{"userId":"missing","enabled":false}`, false, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, users, mw := newUserAdmin()
			serve := handler.UpdateUserEnabled
			if test.byModerator {
				serve = mw.RequireUserModerationScopeAccesstoken(handler.UpdateUserEnabled)
			}

			rec := httptest.NewRecorder()
			serve(rec, httptest.NewRequest(http.MethodPost, "/?accessToken=token", strings.NewReader(test.body)))

			if got := strings.Join(users.changed, ", "); got != test.want {
				t.Errorf("changed %q, want %q (%d %s)", got, test.want, rec.Code, rec.Body)
			}
			if ok := rec.Code == http.StatusOK; ok != (test.want != "") {
				t.Errorf("status = %d: %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestWhoCanBeTimedOut(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		byModerator bool
		want        string
	}{
		{"moderator times out a visitor", `{"userId":"visitor","minutes":10}`, true, "visitor timeout=10"},
		{"moderator times out somebody with an account", `{"userId":"streamer","minutes":10}`, true, "streamer timeout=10"},
		{"moderator ends a timeout", `{"userId":"visitor","minutes":0}`, true, "visitor timeout=0"},
		{"moderator times out another moderator", `{"userId":"colleague","minutes":1}`, true, ""},
		{"moderator ends their own timeout", `{"userId":"moderator","minutes":0}`, true, ""},
		{"moderator times out a bot", `{"userId":"bot","minutes":1}`, true, ""},
		{"admin times out a visitor", `{"userId":"visitor","minutes":60}`, false, "visitor timeout=60"},
		{"admin times out a moderator", `{"userId":"colleague","minutes":1}`, false, "colleague timeout=1"},
		{"admin times out a bot", `{"userId":"bot","minutes":1}`, false, ""},
		{"nobody has this id", `{"userId":"missing","minutes":1}`, false, ""},
		{"any other length", `{"userId":"visitor","minutes":525600}`, true, ""},
		{"a negative length", `{"userId":"visitor","minutes":-1}`, false, ""},
		{"no length", `{"userId":"visitor"}`, false, ""},
		{"no user", `{"minutes":1}`, false, ""},
		{"not JSON", `minutes`, false, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, users, mw := newUserAdmin()
			serve := handler.UpdateUserTimeout
			if test.byModerator {
				serve = mw.RequireUserModerationScopeAccesstoken(handler.UpdateUserTimeout)
			}

			rec := httptest.NewRecorder()
			serve(rec, httptest.NewRequest(http.MethodPost, "/?accessToken=token", strings.NewReader(test.body)))

			if got := strings.Join(users.changed, ", "); got != test.want {
				t.Errorf("changed %q, want %q (%d %s)", got, test.want, rec.Code, rec.Body)
			}
			if ok := rec.Code == http.StatusOK; ok != (test.want != "") {
				t.Errorf("status = %d: %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestIncompleteUserRequestsAreTurnedDown(t *testing.T) {
	for _, body := range []string{`{}`, `{"userId":"visitor"}`, `{"isModerator":true}`, `{"userId":"missing","isModerator":false}`} {
		handler, users, _ := newUserAdmin()
		rec := httptest.NewRecorder()
		handler.UpdateUserModerator(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest || len(users.changed) != 0 {
			t.Errorf("%s: status = %d, changed %v", body, rec.Code, users.changed)
		}
	}

	rec := httptest.NewRecorder()
	(&Admin{}).UnBanIPAddress(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"value":1}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("lifting a ban without an address: status = %d", rec.Code)
	}
}

// messagesByID is a chat with messages of the server's own chat and a channel.
type messagesByID struct {
	chatmessagerepository.ChatMessageRepository
	channels map[string]string
	hidden   []string
}

func (r *messagesByID) GetChannelsOfMessages(ids []string) (map[string]string, error) {
	result := map[string]string{}
	for _, id := range ids {
		if channelID, ok := r.channels[id]; ok {
			result[id] = channelID
		}
	}
	return result, nil
}

func (r *messagesByID) SetMessageVisibilityForMessageIDs(ids []string, _ bool) error {
	r.hidden = append(r.hidden, ids...)
	return nil
}

func (r *messagesByID) SetChannelMessageVisibility(channelID string, ids []string, _ bool) ([]string, error) {
	for _, id := range ids {
		r.hidden = append(r.hidden, channelID+":"+id)
	}
	return ids, nil
}

type noWebhooks struct {
	webhookrepository.WebhookRepository
}

func (noWebhooks) GetWebhooksForEvent(models.EventType) []models.Webhook { return nil }

type someServer struct {
	configrepository.ConfigRepository
}

func (someServer) GetServerURL() string { return "https://stream.example" }

func TestWhoseMessagesCanBeHidden(t *testing.T) {
	for _, test := range []struct {
		name, body  string
		byModerator bool
		want        string
	}{
		{"moderator hides a message of the server's own chat", `{"idArray":["own"],"visible":false}`, true, "own"},
		{"moderator hides a message of a channel", `{"idArray":["theirs"],"visible":false}`, true, ""},
		{"moderator hides both", `{"idArray":["own","theirs"],"visible":false}`, true, ""},
		{"admin hides both", `{"idArray":["own","theirs"],"visible":false}`, false, "own channel:theirs"},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler, _, mw := newUserAdmin()
			messages := &messagesByID{channels: map[string]string{"theirs": "channel"}}
			handler.chat = chat.New(chat.Deps{
				ChatMessageRepository: messages,
				Webhooks: webhooks.New(webhooks.Deps{
					GetStatus:         func() models.Status { return models.Status{} },
					ConfigRepository:  someServer{},
					WebhookRepository: noWebhooks{},
				}),
			})
			serve := handler.UpdateMessageVisibility
			if test.byModerator {
				serve = mw.RequireUserModerationScopeAccesstoken(handler.UpdateMessageVisibility)
			}

			rec := httptest.NewRecorder()
			serve(rec, httptest.NewRequest(http.MethodPost, "/?accessToken=token", strings.NewReader(test.body)))
			if got := strings.Join(messages.hidden, " "); got != test.want {
				t.Errorf("changed %q, want %q (%d %s)", got, test.want, rec.Code, rec.Body)
			}
			if ok := rec.Code == http.StatusOK; ok != (test.want != "") {
				t.Errorf("status = %d: %s", rec.Code, rec.Body)
			}
		})
	}
}

// oneChannel has a channel in which every chat user takes part.
type oneChannel struct{}

func (oneChannel) ChatRoom(channelID string) (*models.ChatRoom, error) {
	return &models.ChatRoom{ChannelID: channelID, Settings: models.DefaultChatSettings()}, nil
}

func (oneChannel) ChatMember(_, userID string) (*models.ChatMember, error) {
	return &models.ChatMember{AccountID: userID, Username: userID, MayChat: true}, nil
}

// What a moderator of the server's own chat does ends there, whoever it is
// about. The admin blocks people everywhere.
func TestHowFarBlockingSomebodyGoes(t *testing.T) {
	const ownAddress, channelAddress = "203.0.113.1", "203.0.113.2"
	for _, test := range []struct {
		name        string
		byModerator bool
		visible     int
		banned      []string
	}{
		{"by a moderator", true, 1, []string{ownAddress}},
		{"by the admin", false, 0, []string{ownAddress, channelAddress}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = ds.DB.Close() })
			users, messages, settings := userrepository.New(ds), chatmessagerepository.New(ds), configrepository.New(ds)
			offline := func() models.Status { return models.Status{} }
			handler := &Admin{
				userRepository: users, chatMessageRepository: messages, authRepository: authrepository.New(ds), accounts: accountsOf{},
				chat: chat.New(chat.Deps{
					GetStatus: offline, ConfigRepository: settings, AuthRepository: authrepository.New(ds),
					ChatMessageRepository: messages, UserRepository: users, Rooms: oneChannel{},
					Webhooks: webhooks.New(webhooks.Deps{GetStatus: offline, ConfigRepository: someServer{}, WebhookRepository: noWebhooks{}}),
				}),
			}
			go handler.chat.Run()
			server := httptest.NewServer(http.HandlerFunc(handler.chat.HandleWebsocketConnection))
			t.Cleanup(server.Close)

			visitor, token, err := users.CreateAnonymousUser("visitor")
			if err != nil {
				t.Fatal(err)
			}
			for channelID, address := range map[string]string{models.MainChannelID: ownAddress, "channel": channelAddress} {
				messages.SaveUserMessage(events.UserMessageEvent{
					Event:     events.Event{ID: "in " + channelID, Type: events.MessageSent, Timestamp: time.Now(), ChannelID: channelID},
					UserEvent: events.UserEvent{User: visitor},
				})
				conn, response, err := websocket.DefaultDialer.Dial(
					"ws"+strings.TrimPrefix(server.URL, "http")+"/ws?accessToken="+token+"&channel="+channelID,
					http.Header{"X-Forwarded-For": {address}},
				)
				if err != nil {
					t.Fatal(err)
				}
				_ = response.Body.Close()
				t.Cleanup(func() { _ = conn.Close() })
				// The first event comes when the connection counts.
				if _, _, err := conn.ReadMessage(); err != nil {
					t.Fatal(err)
				}
			}
			for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(time.Millisecond) {
				if clients, _ := handler.chat.GetClientsForUser(visitor.ID); len(clients) == 2 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("the visitor is not in both chats")
				}
			}

			moderator, moderatorToken, err := users.CreateAnonymousUser("moderator")
			if err != nil {
				t.Fatal(err)
			}
			if err := users.SetModerator(moderator.ID, true); err != nil {
				t.Fatal(err)
			}
			serve := handler.UpdateUserEnabled
			if test.byModerator {
				serve = middleware.New(middleware.Deps{UserRepository: users}).RequireUserModerationScopeAccesstoken(serve)
			}
			rec := httptest.NewRecorder()
			serve(rec, httptest.NewRequest(http.MethodPost, "/?accessToken="+moderatorToken, strings.NewReader(`{"userId":"`+visitor.ID+`","enabled":false}`)))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body)
			}

			// Otherwise the messages of somebody who is blocked don't show anyway.
			if err := users.SetEnabled(visitor.ID, true, ""); err != nil {
				t.Fatal(err)
			}
			if history := messages.GetChatHistory(); len(history) != 0 {
				t.Errorf("the server's own chat still has %v", history)
			}
			if history, err := messages.GetChannelHistory("channel"); err != nil || len(history) != test.visible {
				t.Errorf("the channel has %d messages, want %d: %v", len(history), test.visible, err)
			}
			bans, err := handler.authRepository.GetIPAddressBans()
			if err != nil {
				t.Fatal(err)
			}
			var banned []string
			for _, ban := range bans {
				banned = append(banned, *ban.IpAddress)
			}
			slices.Sort(banned)
			if !slices.Equal(banned, test.banned) {
				t.Errorf("banned %v, want %v", banned, test.banned)
			}
		})
	}
}
