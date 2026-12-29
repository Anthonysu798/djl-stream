package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/dispatcher"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
	"github.com/Anthonysu798/djl-stream/utils"
)

// chatServer is a chat service that real sockets connect to.
type chatServer struct {
	*channelFixture
	address string

	mu sync.Mutex
	// outside is what plugins and webhooks got to see.
	outside []string
}

func newChatServer(t *testing.T) *chatServer {
	t.Helper()
	s := &chatServer{channelFixture: newChannels(t)}
	s.channels.partDelay = 30 * time.Millisecond

	s.events = dispatcher.New()
	s.events.AddFilter(func(_ context.Context, event dispatcher.Event) bool {
		s.see(event)
		return true
	})
	s.events.AddListener(func(_ context.Context, event dispatcher.Event) { s.see(event) })
	s.webhooks = webhooks.New(webhooks.Deps{
		GetStatus:         s.getStatus,
		ConfigRepository:  moderationTestConfig{},
		WebhookRepository: moderationTestWebhookRepository{},
		Events:            s.events,
	})

	go s.Run()
	server := httptest.NewServer(http.HandlerFunc(s.HandleWebsocketConnection))
	t.Cleanup(server.Close)
	s.address = "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	return s
}

func (s *chatServer) see(event dispatcher.Event) {
	data, _ := json.Marshal(event.Payload)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outside = append(s.outside, string(data))
}

// socket is a browser that is connected to a chat.
type socket struct {
	t    *testing.T
	name string
	conn *websocket.Conn

	mu sync.Mutex
	// got has every event as it came, and closed is set after the last.
	got    []string
	closed bool
}

func (s *chatServer) connect(query string, header http.Header) (*websocket.Conn, *http.Response, error) {
	conn, response, err := websocket.DefaultDialer.Dial(s.address+"?"+query, header)
	if response != nil {
		_ = response.Body.Close()
	}
	if conn != nil {
		// Also keeps it open: one that nobody holds is closed by the garbage
		// collector, and then there is room for another.
		s.t.Cleanup(func() { _ = conn.Close() })
	}
	return conn, response, err
}

func (s *chatServer) dial(name, channelID, token string) *socket {
	s.t.Helper()
	query := "accessToken=" + token
	if channelID != models.MainChannelID {
		query += "&channel=" + channelID
	}
	conn, _, err := s.connect(query, nil)
	if err != nil {
		s.t.Fatalf("%s can't connect: %v", name, err)
	}
	return s.listen(name, conn)
}

func (s *chatServer) listen(name string, conn *websocket.Conn) *socket {
	c := &socket{t: s.t, name: name, conn: conn}
	s.t.Cleanup(func() { _ = conn.Close() })
	go func() {
		for {
			_, data, err := conn.ReadMessage()
			c.mu.Lock()
			if err != nil {
				c.closed = true
				c.mu.Unlock()
				return
			}
			c.got = append(c.got, strings.Split(string(data), "\n")...)
			c.mu.Unlock()
		}
	}()
	return c
}

func (c *socket) all() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.got)
}

func (c *socket) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// waitFor returns the first event that has all of the parts.
func (c *socket) waitFor(parts ...string) (event received) {
	c.t.Helper()
	var found string
	if !waitForCondition(20*time.Second, func() bool {
		for _, text := range c.all() {
			if !slices.ContainsFunc(parts, func(part string) bool { return !strings.Contains(text, part) }) {
				found = text
				return true
			}
		}
		return false
	}) {
		c.t.Fatalf("%s did not get %q, but:\n%s", c.name, parts, strings.Join(c.all(), "\n"))
	}
	if err := json.Unmarshal([]byte(found), &event); err != nil {
		c.t.Fatal(err)
	}
	return event
}

func (c *socket) say(body string) {
	c.t.Helper()
	c.send(string(chatFrame(body)))
}

func (c *socket) send(data string) {
	c.t.Helper()
	if err := c.conn.WriteMessage(websocket.TextMessage, []byte(data)); err != nil {
		c.t.Fatalf("%s: %v", c.name, err)
	}
}

// Two channels and the server's own chat, with everything going on in all of
// them. Everything has a word of its own room in it.
func TestNothingLeaksBetweenRooms(t *testing.T) {
	s := newChatServer(t)
	// So that nobody has to wait between two messages in the server's own chat.
	if err := s.configRepository.SetChatSpamProtectionEnabled(false); err != nil {
		t.Fatal(err)
	}
	person := func(name string) (*models.User, string) { return s.person(name) }
	redAnn, redAnnToken := person("RedAnn")
	_, redBenToken := person("RedBen")
	blueCat, blueCatToken := person("BlueCat")
	_, blueDanToken := person("BlueDan")
	// Eve is everywhere. Her name says nothing about where something happened.
	eve, eveToken := person("Eve")
	mainFay, mainFayToken, err := s.userRepository.CreateAnonymousUser("MainFay")
	if err != nil {
		t.Fatal(err)
	}

	red := []*socket{
		s.dial("ann in red", "red", redAnnToken), s.dial("ben in red", "red", redBenToken),
		s.dial("a guest in red", "red", ""), s.dial("eve in red", "red", eveToken),
	}
	blue := []*socket{
		s.dial("cat in blue", "blue", blueCatToken), s.dial("dan in blue", "blue", blueDanToken),
		s.dial("a guest in blue", "blue", ""), s.dial("eve in blue", "blue", eveToken),
	}
	own := []*socket{
		s.dial("fay in the server's own", "", mainFayToken), s.dial("eve in the server's own", "", eveToken),
	}
	everybody := slices.Concat(red, blue, own)
	for _, c := range slices.Concat(red, blue) {
		c.waitFor(events.ChatRoom)
	}
	for _, c := range own {
		c.waitFor(events.ConnectedUserInfo)
	}

	red[0].say("red message by ann")
	red[3].say("red message by eve")
	blue[0].say("blue message by cat")
	blue[3].say("blue message by eve")
	own[0].say("main message by fay")
	own[1].say("main message by eve")
	red[2].say("red message by a guest")
	red[2].waitFor(events.ChatRefused, "signed_out")
	redMessage := red[1].waitFor("red message by ann")
	red[1].waitFor("red message by eve")
	blueMessage := blue[1].waitFor("blue message by cat")
	blue[1].waitFor("blue message by eve")
	own[1].waitFor("main message by fay")
	own[0].waitFor("main message by eve")
	ids := func(channelID string) (ids []string) {
		messages, err := s.chatMessageRepository.GetChannelHistory(channelID)
		if err != nil {
			t.Fatal(err)
		}
		for _, message := range messages {
			ids = append(ids, message.ID)
		}
		return ids
	}
	redIDs, blueIDs := ids("red"), ids("blue")
	eventually(t, func() bool { return len(ids(models.MainChannelID)) == 2 })
	ownIDs := ids(models.MainChannelID)
	if len(redIDs) != 2 || len(blueIDs) != 2 || redMessage.User["displayName"] != "RedAnn" || blueMessage.User["level"] != 3.0 {
		t.Fatalf("red has %v, blue %v", redIDs, blueIDs)
	}

	// Moderation in each of them.
	if err := s.HideChannelMessages("red", slices.Concat(redIDs[:1], blueIDs, ownIDs), false); err != nil {
		t.Fatal(err)
	}
	if err := s.SetMessagesVisibility(ownIDs[:1], false, nil); err != nil {
		t.Fatal(err)
	}
	s.rooms.setMember("blue", blueCat.ID, func(m *models.ChatMember) { m.Banned = true })
	s.MemberChanged("blue", blueCat.ID)
	s.rooms.set("red", func(settings *models.ChatSettings) { settings.Rules = "red rules" })
	s.RoomChanged("red")
	// A name is changed in the server's own chat, by somebody who is everywhere.
	own[1].send(`{"type":"NAME_CHANGE","newName":"mainEve"}`)
	own[0].waitFor(events.UserNameChanged, "mainEve")
	red[3].send(`{"type":"NAME_CHANGE","newName":"redEve"}`)
	red[3].say("red message by eve, later")
	red[1].waitFor("red message by eve, later", `"displayName":"Eve"`)
	until := time.Now().Add(time.Hour)
	for _, id := range []string{mainFay.ID, eve.ID} {
		if err := s.userRepository.SetTimeout(id, &until); err != nil {
			t.Fatal(err)
		}
		if err := s.SendConnectedClientInfoToUser(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SendSystemMessage("main system message", false); err != nil {
		t.Fatal(err)
	}
	if err := s.SendSystemAction("main action", false); err != nil {
		t.Fatal(err)
	}

	// Somebody leaves and comes back.
	_ = red[0].conn.Close()
	red[1].waitFor(events.UserParted, redAnn.ID)
	red = append(red, s.dial("ann in red again", "red", redAnnToken))
	everybody = append(everybody, red[len(red)-1])
	// The connection is open a moment before the room has it.
	red[len(red)-1].waitFor(events.ChatRoom)

	// The last word everywhere, after which nothing else can come.
	red[1].say("red end")
	blue[1].say("blue end")
	if err := s.SendSystemAction("main end", true); err != nil {
		t.Fatal(err)
	}
	for _, room := range []struct {
		sockets []*socket
		end     string
	}{{red[1:], "red end"}, {blue, "blue end"}, {own, "main end"}} {
		for _, c := range room.sockets {
			c.waitFor(room.end)
		}
	}

	own[0].waitFor(events.VisibiltyUpdate, ownIDs[0])
	red[1].waitFor(events.VisibiltyUpdate, redIDs[0])
	red[1].waitFor(events.UserJoined, redAnn.ID)
	red[1].waitFor(events.ChatRoom, "red rules")
	blue[0].waitFor(events.ChatRoom, "banned")

	foreign := map[string][]string{
		"red":  append(slices.Concat(blueIDs, ownIDs), "blue", "Blue", "main", "Main", events.ConnectedUserInfo),
		"blue": append(slices.Concat(redIDs, ownIDs), "red", "Red", "main", "Main", events.ConnectedUserInfo),
		"own":  append(slices.Concat(redIDs, blueIDs), "red ", "Red", "blue", "Blue", events.ChatRoom, `"level"`, `"role"`),
	}
	for _, c := range everybody {
		where := c.name[strings.LastIndex(c.name, " ")+1:]
		if c.name == "ann in red again" {
			where = "red"
		}
		for _, text := range c.all() {
			for _, word := range foreign[where] {
				if strings.Contains(text, word) {
					t.Errorf("%s got something with %q: %s", c.name, word, text)
				}
			}
		}
	}
	for _, c := range blue[1:] {
		if states := strings.Count(strings.Join(c.all(), "\n"), events.ChatRoom); states != 1 {
			t.Errorf("%s was told about the ban of somebody else", c.name)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	outside := strings.Join(s.outside, "\n")
	if !strings.Contains(outside, "main message by fay") || !strings.Contains(outside, "mainEve") {
		t.Errorf("plugins and webhooks miss the server's own chat: %s", outside)
	}
	for _, word := range foreign["own"] {
		if strings.Contains(outside, word) {
			t.Errorf("plugins or webhooks got something with %q: %s", word, outside)
		}
	}

	// What is only about the server's own chat.
	if count := s.chatMessageRepository.GetMessagesCount(); count != 4 {
		t.Errorf("the server's own chat has %d messages and actions", count)
	}
	for name, history := range map[string][]any{
		"history": s.chatMessageRepository.GetChatHistory(), "moderation": s.chatMessageRepository.GetChatModerationHistory(),
	} {
		data, _ := json.Marshal(history)
		if strings.Contains(string(data), "red message") || strings.Contains(string(data), "blue message") {
			t.Errorf("the %s of the server's own chat has %s", name, data)
		}
	}
	if clients := s.GetClients(); len(clients) != 2 {
		t.Errorf("the server's own chat has %d clients", len(clients))
	}
}

func TestWhoCanConnectToAChannel(t *testing.T) {
	s := newChatServer(t)
	_, token := s.person("ann")

	refused := func(query string, header http.Header) int {
		conn, response, err := s.connect(query, header)
		if err == nil {
			_ = conn.Close()
			return http.StatusSwitchingProtocols
		}
		if response == nil {
			t.Fatal(err)
		}
		return response.StatusCode
	}
	for query, want := range map[string]int{
		"channel=green&accessToken=" + token: http.StatusNotFound,
		"channel=green":                      http.StatusNotFound,
		"channel=main":                       http.StatusNotFound,
		"channel=red&accessToken=" + token:   http.StatusSwitchingProtocols,
	} {
		if got := refused(query, nil); got != want {
			t.Errorf("%s: status %d, want %d", strings.ReplaceAll(query, token, "..."), got, want)
		}
	}

	// A page of another website can connect, but the cookies that the browser
	// adds don't make it the visitor.
	cookies := http.Header{"Origin": {"https://elsewhere.example"}, "Cookie": {
		utils.ChatAccessTokenCookieName + "=" + token + "; djl_stream_session=" + token,
	}}
	conn, response, err := s.connect("channel=red", cookies)
	if err != nil {
		t.Fatal(err)
	}
	if state := s.listen("a page", conn).waitFor(events.ChatRoom); state.CanChat || state.Code != "signed_out" {
		t.Errorf("with cookies only: %+v", state)
	}
	if len(response.Cookies()) != 0 {
		t.Errorf("the answer sets %v", response.Cookies())
	}

	if err := s.authRepository.BanIPAddress("127.0.0.1", ""); err != nil {
		t.Fatal(err)
	}
	if got := refused("channel=red", nil); got != http.StatusForbidden {
		t.Errorf("from a banned address: status %d", got)
	}
}

func TestSocketsPerAddress(t *testing.T) {
	s := newChatServer(t)
	from := func(address string) (*websocket.Conn, int) {
		conn, response, err := s.connect("channel=red", http.Header{"X-Forwarded-For": {address}})
		if err != nil && response == nil {
			t.Fatal(err)
		}
		return conn, response.StatusCode
	}

	var last *websocket.Conn
	for i := range maxSocketsPerAddress {
		conn, status := from("203.0.113.7")
		if status != http.StatusSwitchingProtocols {
			t.Fatalf("connection %d: status %d", i+1, status)
		}
		t.Cleanup(func() { _ = conn.Close() })
		last = conn
	}
	if _, status := from("203.0.113.7"); status != http.StatusTooManyRequests {
		t.Errorf("one too many: status %d", status)
	}
	if conn, status := from("203.0.113.8"); status != http.StatusSwitchingProtocols {
		t.Errorf("another address: status %d", status)
	} else {
		_ = conn.Close()
	}
	// Nobody knows who this is, so it can't count for one.
	for range maxSocketsPerAddress + 1 {
		s.dial("somebody", "red", "")
	}

	_ = last.Close()
	eventually(t, func() bool {
		conn, status := from("203.0.113.7")
		if conn != nil {
			_ = conn.Close()
		}
		return status == http.StatusSwitchingProtocols
	})
}

// Guests can come from as many addresses as somebody has. They must not take the
// places of people with an account, or those of the server's own chat.
func TestGuestsKeepOutNobody(t *testing.T) {
	s := newChatServer(t)
	s.maxSocketConnectionLimit = 6
	_, token := s.person("ann")
	_, anonymous, err := s.userRepository.CreateAnonymousUser("anonymous")
	if err != nil {
		t.Fatal(err)
	}
	next := 0
	connect := func(query string) int {
		next++
		conn, response, err := s.connect(query, http.Header{"X-Forwarded-For": {fmt.Sprint("203.0.113.", next)}})
		if err == nil {
			t.Cleanup(func() { _ = conn.Close() })
		} else if response == nil {
			t.Fatal(err)
		}
		return response.StatusCode
	}

	// Somebody without an account is a guest, with or without a token.
	for i, query := range []string{"channel=red", "channel=blue&accessToken=" + anonymous, "channel=red&accessToken=over"} {
		if status := connect(query); status != http.StatusSwitchingProtocols {
			t.Fatalf("guest %d: status %d", i+1, status)
		}
	}
	for _, query := range []string{"channel=red", "channel=blue&accessToken=" + anonymous} {
		if status := connect(query); status != http.StatusServiceUnavailable {
			t.Errorf("one guest too many with %q: status %d", strings.ReplaceAll(query, anonymous, "..."), status)
		}
	}

	for _, query := range []string{"channel=red&accessToken=" + token, "accessToken=" + anonymous, "channel=blue&accessToken=" + token} {
		if status := connect(query); status != http.StatusSwitchingProtocols {
			t.Errorf("somebody else is kept out by guests: status %d", status)
		}
	}
	eventually(t, func() bool { return len(s.GetClients()) == 1 })
	if status := connect("channel=red&accessToken=" + token); status != http.StatusServiceUnavailable {
		t.Errorf("one more than there can be: status %d", status)
	}
}

// The same holds for those who share an address, or whose address is hidden.
func TestGuestsHaveTheirOwnLimitPerAddress(t *testing.T) {
	for address, limit := range map[string]int{"203.0.113.7": maxSocketsPerAddress, "": maxSocketsShared} {
		s := newChannels(t)
		s.maxSocketConnectionLimit = 1_000_000
		guest, person := newSeat(guestSocket, []string{address}), newSeat(memberSocket, []string{address})
		for i := range limit {
			if status := s.admit(guest); status != 0 {
				t.Fatalf("%q: guest %d: status %d", address, i+1, status)
			}
		}
		if status := s.admit(guest); status != http.StatusTooManyRequests {
			t.Errorf("%q: one guest too many: status %d", address, status)
		}
		if status := s.admit(person); status != 0 {
			t.Errorf("%q: somebody with an account: status %d", address, status)
		}
		s.channels.release(guest)
		if status := s.admit(guest); status != 0 {
			t.Errorf("%q: after a guest left: status %d", address, status)
		}
	}
}

// Somebody who can make up addresses gets no more than all visitors together who
// can't be told apart, and an account no more than its own share anywhere.
func TestNoSocketsWithoutEnd(t *testing.T) {
	s := newChannels(t)
	s.maxSocketConnectionLimit = 1_000_000
	open := func(limit int, place func(i int) seat) {
		t.Helper()
		for i := range limit {
			if status := s.admit(place(i)); status != 0 {
				t.Fatalf("connection %d: status %d", i+1, status)
			}
		}
		if status := s.admit(place(limit)); status != http.StatusTooManyRequests {
			t.Errorf("connection %d: status %d", limit+1, status)
		}
	}
	open(maxSocketsShared, func(i int) seat { return newSeat(guestSocket, []string{fmt.Sprint("made up ", i), ""}) })
	open(maxSocketsPerPerson, func(i int) seat {
		return append(newSeat(memberSocket, []string{fmt.Sprint("address ", i)}), origin{kind: personSocket, name: "ann"})
	})
	open(maxSocketsPerAddress, func(int) seat { return newSeat(ownSocket, []string{"203.0.113.7"}) })

	// Being refused counts for nothing.
	if got := s.channels.sockets[origin{kind: memberSocket, name: fmt.Sprint("address ", maxSocketsPerPerson)}]; got != 0 {
		t.Errorf("a refused connection counts %d for its address", got)
	}
	if want := uint64(maxSocketsShared + maxSocketsPerPerson + maxSocketsPerAddress); s.channels.total != want {
		t.Errorf("%d connections, want %d", s.channels.total, want)
	}
}

// Connections to the server's own chat make room again when they end.
func TestOwnChatHasALimitPerAddress(t *testing.T) {
	s := newChatServer(t)
	_, token, err := s.userRepository.CreateAnonymousUser("somebody")
	if err != nil {
		t.Fatal(err)
	}
	from := func() (*websocket.Conn, int) {
		conn, response, err := s.connect("accessToken="+token, http.Header{"X-Forwarded-For": {"203.0.113.7"}})
		if err != nil && response == nil {
			t.Fatal(err)
		}
		return conn, response.StatusCode
	}
	var last *websocket.Conn
	for i := range maxSocketsPerAddress {
		conn, status := from()
		if status != http.StatusSwitchingProtocols {
			t.Fatalf("connection %d: status %d", i+1, status)
		}
		last = conn
	}
	if _, status := from(); status != http.StatusTooManyRequests {
		t.Errorf("one more: status %d", status)
	}
	_ = last.Close()
	eventually(t, func() bool {
		_, status := from()
		return status == http.StatusSwitchingProtocols
	})
}

// A moderator of the server's own chat can't keep anybody out of a channel.
func TestBansFromTheOwnChatStayThere(t *testing.T) {
	s := newChatServer(t)
	_, token := s.person("ann")
	if err := s.authRepository.BanIPAddressFromOwnChat("127.0.0.1", ""); err != nil {
		t.Fatal(err)
	}
	status := func(query string) int {
		_, response, err := s.connect(query, nil)
		if err != nil && response == nil {
			t.Fatal(err)
		}
		return response.StatusCode
	}
	if got := status("channel=red&accessToken=" + token); got != http.StatusSwitchingProtocols {
		t.Errorf("the chat of a channel: status %d", got)
	}
	if got := status("accessToken=" + token); got != http.StatusForbidden {
		t.Errorf("the server's own chat: status %d", got)
	}
}

func TestRoomsAreGoneWithTheLastClient(t *testing.T) {
	s := newChatServer(t)
	_, token := s.person("ann")
	for _, c := range []*socket{s.dial("ann", "red", token), s.dial("a guest", "red", ""), s.dial("a guest", "blue", "")} {
		c.waitFor(events.ChatRoom)
		_ = c.conn.Close()
	}
	eventually(t, func() bool {
		s.channels.mu.Lock()
		defer s.channels.mu.Unlock()
		return len(s.channels.open) == 0 && len(s.channels.sockets) == 0 && s.channels.total == 0 && s.channels.guests == 0
	})
}

func TestBlockingSomebodyWorksInEveryRoom(t *testing.T) {
	s := newChatServer(t)
	user, token := s.person("ann")
	_, otherToken := s.person("bob")
	sockets := []*socket{s.dial("ann in red", "red", token), s.dial("ann in blue", "blue", token), s.dial("ann in the server's own", "", token)}
	other := s.dial("bob in red", "red", otherToken)
	for _, c := range sockets[:2] {
		c.waitFor(events.ChatRoom)
	}
	sockets[2].waitFor(events.ConnectedUserInfo)
	// Being connected is not being in the room yet.
	other.waitFor(events.ChatRoom)
	sockets[0].say("hello from ann")
	other.waitFor("hello from ann")

	// As the admin does it.
	if err := s.userRepository.SetEnabled(user.ID, false, ""); err != nil {
		t.Fatal(err)
	}
	ids, err := s.chatMessageRepository.GetMessageIdsForUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetMessagesVisibility(ids, false, nil); err != nil {
		t.Fatal(err)
	}
	clients, err := s.GetClientsForUser(user.ID)
	if err != nil || len(clients) != 3 {
		t.Fatalf("%d clients: %v", len(clients), err)
	}
	s.DisconnectClients(clients)

	for _, c := range sockets {
		c.waitFor(events.ErrorUserDisabled)
		eventually(t, c.isClosed)
	}
	other.waitFor(events.VisibiltyUpdate, ids[0])
	if other.isClosed() {
		t.Error("somebody else was disconnected")
	}

	again := s.dial("ann again", "red", token)
	again.waitFor(events.ErrorUserDisabled)
	eventually(t, again.isClosed)
}

func TestDisconnectUser(t *testing.T) {
	s := newChatServer(t)
	user, token := s.person("ann")
	_, otherToken := s.person("bob")
	other := s.dial("bob", "red", otherToken)
	sockets := []*socket{s.dial("ann in red", "red", token), s.dial("ann in blue", "blue", token), s.dial("ann in the server's own", "", token)}
	for _, c := range sockets {
		c.waitFor("{")
	}
	eventually(t, func() bool { return len(s.GetClients()) == 1 })

	// As when the account is suspended.
	s.rooms.setMember("red", user.ID, func(member *models.ChatMember) { member.Suspended = true })
	s.DisconnectUser(user.ID)
	for _, c := range sockets {
		eventually(t, c.isClosed)
	}
	if other.isClosed() {
		t.Error("somebody else was disconnected")
	}
	if state := s.dial("ann again", "red", token).waitFor(events.ChatRoom); state.CanChat || state.Code != "suspended" {
		t.Errorf("after coming back: %+v", state)
	}
	s.DisconnectUser("nobody")

	// The channel is gone.
	s.rooms.mu.Lock()
	delete(s.rooms.rooms, "red")
	s.rooms.mu.Unlock()
	s.RoomChanged("red")
	eventually(t, other.isClosed)
}

func TestDisconnectToken(t *testing.T) {
	s := newChatServer(t)
	user, token := s.person("ann")
	otherToken := "another-browser-of-ann"
	if err := s.userRepository.AddAccessTokenForUser(otherToken, user.ID); err != nil {
		t.Fatal(err)
	}
	here := s.dial("ann elsewhere", "red", otherToken)
	guest := s.dial("a guest", "red", "")
	ended := []*socket{s.dial("ann in red", "red", token), s.dial("ann in blue", "blue", token), s.dial("ann in the server's own", "", token)}
	for _, c := range append(ended, here, guest) {
		c.waitFor("{")
	}
	eventually(t, func() bool { return len(s.GetClients()) == 1 })

	// Guests in the chat of a channel are nobody.
	if connected := s.ConnectedUsers(); !slices.Equal(connected, []string{user.ID, user.ID, user.ID, user.ID}) {
		t.Errorf("%v are connected, and not ann with four connections", connected)
	}

	s.DisconnectToken("")
	s.DisconnectToken("nobody has this")
	s.DisconnectToken(token)
	for _, c := range ended {
		eventually(t, c.isClosed)
	}
	if here.isClosed() || guest.isClosed() {
		t.Error("another browser was disconnected")
	}
}

func TestFloodsEndAConnection(t *testing.T) {
	s := newChatServer(t)
	_, token := s.person("ann")
	for name, token := range map[string]string{"ann": token, "a guest": ""} {
		c := s.dial(name, "red", token)
		c.waitFor(events.ChatRoom)
		for range frameBurst * 3 {
			if c.conn.WriteMessage(websocket.TextMessage, chatFrame("hello")) != nil {
				break
			}
		}
		eventually(t, c.isClosed)
	}

	big := s.dial("ann", "red", token)
	big.waitFor(events.ChatRoom)
	big.say(strings.Repeat("x", 2000))
	big.waitFor(events.ChatRefused, "too_long", "500")
	_ = big.conn.WriteMessage(websocket.TextMessage, chatFrame(strings.Repeat("x", maxChannelFrame)))
	eventually(t, big.isClosed)
}

// A client that stopped reading must not keep the others in its room, or in
// another, from getting messages.
func TestSlowClientHoldsUpNobody(t *testing.T) {
	s := newChatServer(t)
	_, token := s.person("ann")
	_, blueToken := s.person("bob")
	ann, bob := s.dial("ann", "red", token), s.dial("bob", "blue", blueToken)
	ann.waitFor(events.ChatRoom)
	bob.waitFor(events.ChatRoom)

	stuck := &Client{
		server: s.Service, send: make(chan []byte), Id: 5000,
		channelClient: channelClient{channelID: "red"},
	}
	s.admit(stuck.place)
	s.channels.enter(stuck)

	ann.say("hello red")
	bob.say("hello blue")
	ann.waitFor("hello red")
	bob.waitFor("hello blue")
	eventually(t, func() bool { return len(s.channels.room("red").everybody()) == 1 })
}

func TestManyPeopleAtOnce(t *testing.T) {
	s := newChatServer(t)
	s.rooms.set("red", func(settings *models.ChatSettings) { settings.Protection = models.ChatProtectionLow })
	const people = 12
	var wg sync.WaitGroup
	for i := range people {
		user, token := s.person(fmt.Sprint("person", i))
		wg.Go(func() {
			for round := range 3 {
				c := s.dial(user.DisplayName, []string{"red", "blue", ""}[round], token)
				c.waitFor(`"type"`)
				c.say(fmt.Sprintf("%s says %d", user.DisplayName, round))
				if round < 2 {
					s.MemberChanged("red", user.ID)
					s.RoomChanged("blue")
					c.waitFor(fmt.Sprintf("%s says %d", user.DisplayName, round))
				}
				if _, err := s.ChannelHistory("red"); err != nil {
					t.Error(err)
				}
				s.chatMessageRepository.GetChatModerationHistory()
				_ = c.conn.Close()
			}
		})
	}
	wg.Wait()
	for _, channelID := range []string{"red", "blue"} {
		if history, err := s.ChannelHistory(channelID); err != nil || len(history) != people {
			t.Errorf("%s has %d messages: %v", channelID, len(history), err)
		}
	}
}
