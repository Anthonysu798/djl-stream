package platform

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	joyrtmp "github.com/nareix/joy5/format/rtmp"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/authrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/safetyrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/safety"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

func newSettingsHandler(t *testing.T, options ...configrepository.Option) *Handler {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ds.DB.SetMaxOpenConns(1)
	repository := configrepository.New(ds, options...)
	return New(Deps{
		ConfigRepository: repository,
		Mailer:           mailer.New(mailer.Deps{ConfigRepository: repository}),
		Safety:           safety.New(safety.Deps{Repository: safetyrepository.New(ds)}),
	})
}

func send(handler http.HandlerFunc, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler(w, r)
	return w
}

func settingsBody(changes string) string {
	base := map[string]any{
		"signupsOpen": false, "maxLiveChannels": 3, "streamServerUrl": "rtmp://live.example.com/live",
		"smtpHost": "smtp.example.com", "smtpPort": 465, "smtpUsername": "mailbox", "smtpPasswordSet": false,
		"smtpFrom": "DJL <hello@example.com>", "smtpSecurity": "tls",
		"operator": map[string]any{"name": "", "address": "", "contact": "", "law": "", "privacyPerson": "", "privacyContact": ""},
	}
	_ = json.Unmarshal([]byte(changes), &base)
	body, _ := json.Marshal(base)
	return string(body)
}

func TestPasswordOfTheMailServerStaysHere(t *testing.T) {
	h := newSettingsHandler(t)
	const secret = "smtp secret"
	stored := func() string { return h.ConfigRepository.GetPlatformSettings().SMTP.Password }

	for _, step := range []struct {
		name, changes, want string
	}{
		{"a password", `{"smtpPassword": "` + secret + `"}`, secret},
		{"the same server without a password", `{"smtpPort": 587}`, secret},
		{"another server without a password", `{"smtpHost": "smtp.attacker.example"}`, ""},
		{"a password again", `{"smtpPassword": "` + secret + `"}`, secret},
		{"an empty password", `{"smtpPassword": ""}`, ""},
	} {
		w := send(h.UpdatePlatformSettings, settingsBody(step.changes))
		if w.Code != http.StatusOK || stored() != step.want {
			t.Errorf("after %s: %d, stored %q", step.name, w.Code, stored())
		}
		shown := httptest.NewRecorder()
		h.GetPlatformSettings(shown, httptest.NewRequest(http.MethodGet, "/", nil))
		if strings.Contains(w.Body.String()+shown.Body.String(), secret) || strings.Contains(shown.Body.String(), `"smtpPassword"`) {
			t.Errorf("after %s the answer has the password", step.name)
		}
		var settings generated.PlatformSettings
		if err := json.Unmarshal(shown.Body.Bytes(), &settings); err != nil || settings.SmtpPasswordSet != (step.want != "") || settings.SignupsOpen || settings.MaxLiveChannels != 3 {
			t.Errorf("after %s the settings are %+v, %v", step.name, settings, err)
		}
	}
}

func TestMailServerOfTheEnvironment(t *testing.T) {
	const secret = "smtp secret"
	environment := configrepository.Environment{SMTP: models.SMTPSettings{
		Host: "smtp.example.com", Port: 465, Username: "mailbox", Password: secret,
		From: "DJL <hello@example.com>", Security: models.SMTPSecurityTLS,
	}}
	h := newSettingsHandler(t, configrepository.WithEnvironment(environment))
	if !h.Mailer.Enabled() {
		t.Error("a new server does not use the mail server of the environment")
	}

	for _, step := range []struct {
		name, changes, wantHost, wantPassword string
	}{
		{"closing the site to sign-ups", `{}`, "smtp.example.com", secret},
		{"another server", `{"smtpHost": "smtp.other.example"}`, "smtp.other.example", ""},
		{"no server", `{"smtpHost": "", "smtpFrom": ""}`, "smtp.example.com", secret},
	} {
		w := send(h.UpdatePlatformSettings, settingsBody(step.changes))
		var shown generated.PlatformSettings
		if err := json.Unmarshal(w.Body.Bytes(), &shown); err != nil || w.Code != http.StatusOK {
			t.Fatalf("after %s: %d %s", step.name, w.Code, w.Body)
		}
		if shown.SmtpHost != step.wantHost || shown.SmtpPasswordSet != (step.wantPassword != "") || strings.Contains(w.Body.String(), secret) {
			t.Errorf("after %s the answer is %s", step.name, w.Body)
		}
		if got := h.ConfigRepository.GetPlatformSettings().SMTP.Password; got != step.wantPassword {
			t.Errorf("after %s the password is %q", step.name, got)
		}
	}
}

func TestBadPlatformSettingsAreRefused(t *testing.T) {
	h := newSettingsHandler(t)
	for field, changes := range map[string]string{
		"maxLiveChannels": `{"maxLiveChannels": -1}`,
		"streamServerUrl": `{"streamServerUrl": "https://example.com"}`,
		"smtpHost":        `{"smtpHost": "https://smtp.example.com"}`,
		"smtpPort":        `{"smtpPort": 0}`,
		"smtpSecurity":    `{"smtpSecurity": "maybe"}`,
		"smtpFrom":        `{"smtpFrom": ""}`,
		"smtpUsername":    `{"smtpUsername": "a\r\nb"}`,
		"smtpPassword":    `{"smtpPassword": "a\r\nb"}`,
	} {
		w := send(h.UpdatePlatformSettings, settingsBody(changes))
		var problem generated.PlatformError
		if err := json.Unmarshal(w.Body.Bytes(), &problem); err != nil || w.Code != http.StatusBadRequest || problem.Field == nil || *problem.Field != field {
			t.Errorf("%s: %d %s", changes, w.Code, w.Body)
		}
	}
	if got := h.ConfigRepository.GetPlatformSettings(); got != models.DefaultPlatformSettings() {
		t.Errorf("a refused change was saved: %+v", got)
	}
	// Without a mail server nothing has to be filled in for it.
	if w := send(h.UpdatePlatformSettings, settingsBody(`{"smtpHost": "", "smtpFrom": "", "streamServerUrl": ""}`)); w.Code != http.StatusOK {
		t.Errorf("without email: %d %s", w.Code, w.Body)
	}
	if w := send(h.SendTestEmail, `{"to": "a@example.org"}`); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), codeForbidden) {
		t.Errorf("a test without a mail server: %d %s", w.Code, w.Body)
	}
}

func TestEveryProblemHasAStatus(t *testing.T) {
	for problem, want := range map[*accounts.Problem]int{
		accounts.ErrUsernameTaken:    http.StatusConflict,
		accounts.ErrEmailTaken:       http.StatusConflict,
		accounts.ErrUsernameInvalid:  http.StatusBadRequest,
		accounts.ErrPasswordWeak:     http.StatusBadRequest,
		accounts.ErrCodeInvalid:      http.StatusBadRequest,
		accounts.ErrCodeExpired:      http.StatusBadRequest,
		accounts.ErrWrongPassword:    http.StatusUnauthorized,
		accounts.ErrWrongCredentials: http.StatusUnauthorized,
		accounts.ErrProofRequired:    http.StatusForbidden,
		accounts.ErrProofInvalid:     http.StatusForbidden,
		accounts.ErrSignupsClosed:    http.StatusForbidden,
		accounts.ErrSuspended:        http.StatusForbidden,
		accounts.ErrNoEmail:          http.StatusForbidden,
		accounts.ErrSessionNotFound:  http.StatusNotFound,
		accounts.ErrPictureTooLarge:  http.StatusRequestEntityTooLarge,
		accounts.ErrTooManyAttempts:  http.StatusTooManyRequests,
	} {
		w := httptest.NewRecorder()
		writeAccountError(w, problem)
		if w.Code != want || !strings.Contains(w.Body.String(), `"code":"`+problem.Code+`"`) {
			t.Errorf("%s answers %d %s", problem.Code, w.Code, w.Body)
		}
	}
}

func TestOperatorIsShownToEverybody(t *testing.T) {
	site := newChannelSite(t)
	// field is the contact to set.
	operator := func(field, contact string) string {
		values := map[string]string{"name": " DJL Inc. ", "address": "1 Main Street, Toronto", "law": "the laws of Ontario, Canada", "privacyPerson": " Privacy officer "}
		values[field] = contact
		body, _ := json.Marshal(map[string]any{"operator": values})
		return settingsBody(string(body))
	}

	for _, contact := range []string{"", "hello@example.com", "https://example.com/contact?from=djl", " hello@example.com "} {
		general := generated.PlatformOperator{Name: "DJL Inc.", Address: "1 Main Street, Toronto", Law: "the laws of Ontario, Canada", PrivacyPerson: "Privacy officer"}
		private := general
		private.PrivacyContact, general.Contact = strings.TrimSpace(contact), strings.TrimSpace(contact)
		for field, want := range map[string]generated.PlatformOperator{"privacyContact": private, "contact": general} {
			if w := send(site.UpdatePlatformSettings, operator(field, contact)); w.Code != http.StatusOK {
				t.Errorf("%s %q: %d %s", field, contact, w.Code, w.Body)
			}
			if info := readAnswer[generated.PlatformInfo](t, site.ask("", "", site.GetPlatformInfo)); info.Operator != want {
				t.Errorf("visitors see %+v, not %+v", info.Operator, want)
			}
		}
	}
	if w := send(site.UpdatePlatformSettings, operator("contact", "hello@example.com")); w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}

	for _, contact := range []string{
		"javascript:alert(1)", "JavaScript://example.com/%0aalert(1)", "data:text/html,hello", "http://example.com", "https://", "//example.com",
		"write to us", "example.com", "DJL <hello@example.com>", "hello@example.com, other@example.com", "hello@example.com\r\nBcc: x@example.com", strings.Repeat("a", maxSettingLength) + "@example.com",
	} {
		for _, field := range []string{"contact", "privacyContact"} {
			w := send(site.UpdatePlatformSettings, operator(field, contact))
			var problem generated.PlatformError
			if err := json.Unmarshal(w.Body.Bytes(), &problem); err != nil || w.Code != http.StatusBadRequest || problem.Field == nil || *problem.Field != "operator."+field {
				t.Errorf("%s %q: %d %s", field, contact, w.Code, w.Body)
			}
		}
	}
	if info := readAnswer[generated.PlatformInfo](t, site.ask("", "", site.GetPlatformInfo)); info.Operator.Contact != "hello@example.com" {
		t.Errorf("a refused contact was saved, visitors see %+v", info.Operator)
	}
}

// openChat starts the chat and returns how to connect to that of a channel.
func (s *channelSite) openChat(handle string) (connect func(token string) *websocket.Conn) {
	s.t.Helper()
	s.Chat = chat.New(chat.Deps{
		ConfigRepository: s.ConfigRepository, AuthRepository: authrepository.New(s.ds), UserRepository: userrepository.New(s.ds),
		ChatMessageRepository: chatmessagerepository.New(s.ds), Rooms: s.Channels, Activity: s.Levels,
	})
	s.Accounts.SetChat(s.Chat)
	go s.Chat.Run()
	channel, err := s.Channels.ChannelByHandle(handle)
	if err != nil {
		s.t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(s.Chat.HandleWebsocketConnection))
	s.t.Cleanup(server.Close)
	return func(token string) *websocket.Conn {
		s.t.Helper()
		socket, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws?channel="+channel.ID+"&accessToken="+token, nil)
		if err != nil {
			s.t.Fatal(err)
		}
		response.Body.Close()
		s.t.Cleanup(func() { socket.Close() })
		return socket
	}
}

// chatTokenOf returns what a browser chats with, or nothing for a guest.
func (s *channelSite) chatTokenOf(browser string) string {
	s.t.Helper()
	session := readAnswer[generated.PlatformSession](s.t, s.ask(browser, "", s.GetAccountSession))
	if session.ChatAccessToken == nil {
		return ""
	}
	return *session.ChatAccessToken
}

// signInAnotherBrowser starts a session whose token is the name of the browser.
func (s *channelSite) signInAnotherBrowser(username, browser string) {
	s.t.Helper()
	account, err := s.Accounts.AccountByUsername(username)
	if err != nil {
		s.t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := s.accounts.CreateSession(models.AccountSession{AccountID: account.ID, CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(time.Hour)}, fmt.Sprintf("%x", sha256.Sum256([]byte(browser))), ""); err != nil {
		s.t.Fatal(err)
	}
}

// connectToEverything opens the chat as somebody, and connects with their stream
// key as software does. It returns the two connections.
func (s *channelSite) connectToEverything(username string) (chatSocket *websocket.Conn, software net.Conn, streamAddress string) {
	s.t.Helper()
	connect := s.openChat(username)
	if err := s.Broadcasts.Start(s.t.Context()); err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { s.Broadcasts.Stop(context.Background()) })

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		s.t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	if err := s.ConfigRepository.SetRTMPPortNumber(float64(port)); err != nil {
		s.t.Fatal(err)
	}
	ingest := rtmp.New(rtmp.Deps{ConfigRepository: s.ConfigRepository, Config: config.NewDefault()})
	ingest.SetChannels(s.Broadcasts)
	go ingest.Start(func(*rtmp.Broadcast) error { return errors.New("not under test") }, func(models.Broadcaster) {})
	s.t.Cleanup(ingest.Stop)

	var streamKey string
	if err := s.ds.DB.QueryRow("SELECT stream_key FROM channels JOIN accounts ON accounts.id = account_id WHERE username = ?", username).Scan(&streamKey); err != nil {
		s.t.Fatal(err)
	}
	streamAddress = fmt.Sprintf("rtmp://127.0.0.1:%d/live/%s", port, streamKey)
	eventually(s.t, "the software is connected", func() bool {
		_, software, err = joyrtmp.NewClient().Dial(streamAddress, joyrtmp.PrepareWriting)
		return err == nil
	})
	s.t.Cleanup(func() { software.Close() })

	return connect(s.chatTokenOf(username)), software, streamAddress
}

func eventually(t *testing.T, what string, isSo func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !isSo(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("never happened:", what)
		}
	}
}

func TestAdminDeletesAnAccount(t *testing.T) {
	site := newChannelSite(t, "alice", "bob")
	chatSocket, software, streamAddress := site.connectToEverything("alice")
	alice, err := site.Accounts.AccountByUsername("alice")
	if err != nil {
		t.Fatal(err)
	}
	channelID, err := site.Accounts.ChannelID(alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	remove := func() *httptest.ResponseRecorder {
		return site.ask("", "", func(w http.ResponseWriter, r *http.Request) { site.DeletePlatformAccount(w, r, alice.ID) })
	}

	expectAnswer(t, "delete", remove(), http.StatusNoContent, "")

	isOver := func(name string, read func() error) {
		done := make(chan error, 1)
		go func() {
			for {
				if err := read(); err != nil {
					done <- err
					return
				}
			}
		}()
		select {
		case <-done:
		// Software that sends nothing is disconnected after 10 seconds anyway.
		case <-time.After(5 * time.Second):
			t.Errorf("%s is still connected", name)
		}
	}
	isOver("the chat", func() error {
		_, _, err := chatSocket.ReadMessage()
		return err
	})
	isOver("the stream", func() error {
		_, err := software.Read(make([]byte, 1024))
		return err
	})
	if _, again, err := joyrtmp.NewClient().Dial(streamAddress, joyrtmp.PrepareWriting); err == nil {
		isOver("the stream that came back", func() error {
			_, err := again.Read(make([]byte, 1024))
			return err
		})
	}

	if session := readAnswer[generated.PlatformSession](t, site.ask("alice", "", site.GetAccountSession)); session.Account != nil {
		t.Errorf("still signed in as %+v", session.Account)
	}
	for table, column := range map[string]string{"accounts": "id", "account_sessions": "account_id", "account_levels": "account_id", "channels": "account_id"} {
		var left int
		if err := site.ds.DB.QueryRow("SELECT count(*) FROM "+table+" WHERE "+column+" = ?", alice.ID).Scan(&left); err != nil || left != 0 {
			t.Errorf("%d rows are left in %s, %v", left, table, err)
		}
	}
	for table, id := range map[string]string{"broadcasts": channelID, "channel_follows": channelID, "messages": channelID} {
		var left int
		if err := site.ds.DB.QueryRow("SELECT count(*) FROM "+table+" WHERE channel_id = ?", id).Scan(&left); err != nil || left != 0 {
			t.Errorf("%d rows are left in %s, %v", left, table, err)
		}
	}
	expectAnswer(t, "delete again", remove(), http.StatusNotFound, codeNotFound)
	if session := readAnswer[generated.PlatformSession](t, site.ask("bob", "", site.GetAccountSession)); session.Account == nil {
		t.Error("somebody else was signed out")
	}
}

func TestAdminDeletesASuspendedAccount(t *testing.T) {
	site := newChannelSite(t, "alice")
	alice, err := site.Accounts.AccountByUsername("alice")
	if err != nil {
		t.Fatal(err)
	}
	expectAnswer(t, "suspend", site.ask("", `{"reason": "spam"}`, func(w http.ResponseWriter, r *http.Request) { site.SuspendAccount(w, r, alice.ID) }), http.StatusNoContent, "")
	expectAnswer(t, "delete", site.ask("", "", func(w http.ResponseWriter, r *http.Request) { site.DeletePlatformAccount(w, r, alice.ID) }), http.StatusNoContent, "")
	if _, err := site.Accounts.AccountByID(alice.ID); !errors.Is(err, models.ErrAccountNotFound) {
		t.Errorf("the account is still there: %v", err)
	}
	// The name is free again.
	site.signUp("alice")
}

func TestPeopleAreToldUntilWhenToConfirm(t *testing.T) {
	site := newChannelSite(t, "alice")
	until := 48 * time.Hour
	waiting := &models.Account{Username: "bob", ConfirmBy: &until}
	if answer := site.toAccount(waiting); answer.ConfirmBy != nil {
		t.Errorf("without email it says %v", answer.ConfirmBy)
	}

	settings := models.DefaultPlatformSettings()
	settings.SMTP = models.SMTPSettings{Host: "127.0.0.1", Port: 25, From: "hello@example.com", Security: models.SMTPSecurityNone}
	if err := site.ConfigRepository.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	if answer := site.toAccount(waiting); answer.ConfirmBy == nil || time.Until(*answer.ConfirmBy).Round(time.Hour) != until {
		t.Errorf("with email it says %v", answer.ConfirmBy)
	}
}

func TestEveryBrowserHasItsOwnChatToken(t *testing.T) {
	site := newChannelSite(t, "alice")
	site.signInAnotherBrowser("alice", "another browser")
	here, elsewhere := site.chatTokenOf("alice"), site.chatTokenOf("another browser")
	if here == "" || elsewhere == "" || here == elsewhere {
		t.Fatal("the browsers don't have a chat token each")
	}

	expectAnswer(t, "sign out elsewhere", site.ask("alice", "", site.EndOtherSessions), http.StatusNoContent, "")
	users := userrepository.New(site.ds)
	if site.chatTokenOf("alice") != here || users.GetUserByToken(here) == nil || users.GetUserByToken(elsewhere) != nil {
		t.Error("the wrong chat tokens are over")
	}
}

// chatState reads what a chat tells somebody about what they can do in it. It
// returns an error once the chat was closed.
func chatState(socket *websocket.Conn) (state events.ChatRoomEvent, err error) {
	_ = socket.SetReadDeadline(time.Now().Add(20 * time.Second))
	for {
		_, data, err := socket.ReadMessage()
		if err != nil {
			return state, err
		}
		for _, line := range strings.Split(string(data), "\n") {
			if json.Unmarshal([]byte(line), &state) == nil && state.Type == events.ChatRoom {
				return state, nil
			}
		}
	}
}

func TestSigningOutEndsTheChatOfThisBrowserAlone(t *testing.T) {
	site := newChannelSite(t, "alice")
	site.signInAnotherBrowser("alice", "another browser")
	connect := site.openChat("alice")
	token := site.chatTokenOf("alice")
	tabs := []*websocket.Conn{connect(token), connect(token)}
	elsewhere := connect(site.chatTokenOf("another browser"))
	for _, socket := range append([]*websocket.Conn{elsewhere}, tabs...) {
		if state, err := chatState(socket); err != nil || !state.CanChat {
			t.Fatalf("before: %+v, %v", state, err)
		}
	}

	expectAnswer(t, "sign out", site.ask("alice", "", site.SignOut), http.StatusNoContent, "")

	for i, socket := range tabs {
		for {
			if _, err := chatState(socket); err != nil {
				var timeout net.Error
				if errors.As(err, &timeout) && timeout.Timeout() {
					t.Errorf("tab %d can go on chatting", i)
				}
				break
			}
		}
	}
	if state, err := chatState(connect(token)); err != nil || state.CanChat || state.Code != events.RefusedSignedOut {
		t.Errorf("the old token opens the chat as %+v, %v", state, err)
	}

	// The other browser hears about a change, so it is still there.
	site.Chat.PersonChanged(site.userIDOf("alice"))
	if state, err := chatState(elsewhere); err != nil || !state.CanChat {
		t.Errorf("the other browser: %+v, %v", state, err)
	}
}

func (s *channelSite) userIDOf(username string) string {
	s.t.Helper()
	account, err := s.Accounts.AccountByUsername(username)
	if err != nil {
		s.t.Fatal(err)
	}
	return account.UserID
}
