package chat

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"slices"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/chat/wordfilter"
)

// The chats of the channels. Each has a room of its own, with its own clients,
// messages, rules and moderators. The clients of the server's own chat are in
// Service.clients and never in a room, so nothing that is sent to one of them
// can reach another.

const (
	// lookupLifetime is how long what a channel and its people are is kept.
	// Changes are told through RoomChanged and MemberChanged, except for levels.
	lookupLifetime = 30 * time.Second

	// maxAnnouncedRoom is how many connections a chat can have for people to be
	// told who comes and goes. In a larger one nobody could read it, and each of
	// them would be sent to all the others.
	maxAnnouncedRoom = 200

	// maxSocketsPerAddress is generous, because a household or an office can
	// share an address. maxSocketsShared is for all visitors together who can't
	// be told apart, or whose address may be made up, see utils.RateLimitKeys. It
	// ends once the operator names the proxy. Each kind of socket has these limits
	// for itself.
	maxSocketsPerAddress = 30
	maxSocketsShared     = 5000
	// maxSocketsPerPerson is for one account in the chats of all channels.
	maxSocketsPerPerson = 20
)

// channelRooms has the open rooms.
type channelRooms struct {
	mu   sync.Mutex
	open map[string]*channelRoom
	// sockets counts the connections of each origin, total all of them with those
	// to the server's own chat, and guests those of guests.
	sockets map[origin]int
	total   uint64
	guests  uint64

	infos   *shortCache[string, *roomInfo]
	members *shortCache[memberKey, *models.ChatMember]
	memory  *memory

	// partDelay is how long somebody can be away without having left.
	partDelay time.Duration
	now       func() time.Time
}

type memberKey struct{ channelID, userID string }

// socketKind keeps those who must not keep each other out apart.
type socketKind int

const (
	// guestSocket is in the chat of a channel and only reads.
	guestSocket socketKind = iota
	memberSocket
	// ownSocket is in the server's own chat.
	ownSocket
	// personSocket counts an account and not an address.
	personSocket
)

// origin is something that connections are counted for. name is an address, or
// empty for all visitors together who can't be told apart.
type origin struct {
	kind socketKind
	name string
}

// seat is the place that a connection takes.
type seat []origin

func newSeat(kind socketKind, addresses []string) seat {
	place := make(seat, 0, len(addresses)+1)
	for _, address := range addresses {
		place = append(place, origin{kind: kind, name: address})
	}
	return place
}

func (place seat) isGuest() bool {
	return len(place) > 0 && place[0].kind == guestSocket
}

// roomInfo is what a channel says about its chat, with the words prepared.
type roomInfo struct {
	models.ChatRoom
	blockedWords *wordfilter.Filter
}

// channelRoom is a chat that somebody is connected to.
type channelRoom struct {
	id string

	mu      sync.Mutex
	clients map[uint]*Client
	// users counts the connections of each person.
	users   map[string]int
	parting map[string]*pendingUserPart
	// lines are the longer texts of the last minute.
	lines []line

	// sending keeps the messages in the same order for everybody.
	sending sync.Mutex
}

func newChannelRoom(id string) *channelRoom {
	return &channelRoom{id: id, clients: map[uint]*Client{}, users: map[string]int{}, parting: map[string]*pendingUserPart{}}
}

// HideChannelMessages hides or shows messages of one channel, and leaves
// messages of other channels alone.
func (s *Service) HideChannelMessages(channelID string, ids []string, visible bool) error {
	changed, err := s.chatMessageRepository.SetChannelMessageVisibility(channelID, ids, visible)
	if err != nil || len(changed) == 0 {
		return err
	}

	event := events.SetMessageVisibilityEvent{MessageIDs: changed, Visible: visible}
	event.Event.SetDefaults()
	event.ChannelID = channelID
	if channelID == models.MainChannelID {
		err = s.Broadcast(event.GetBroadcastPayload())
		s.webhooks.SendChatEventSetMessageVisibility(event)
		return err
	}
	return s.sendToChannel(channelID, event.GetBroadcastPayload())
}

// RoomChanged makes the chat of a channel read its settings again and tells the
// people in it.
func (s *Service) RoomChanged(channelID string) {
	s.channels.infos.forget(channelID)

	// Not here, because the caller may be in the middle of using the database.
	go func() {
		if room := s.channels.room(channelID); room != nil {
			for _, client := range room.everybody() {
				s.tellRoom(client, true)
			}
		}
	}()
}

// MemberChanged makes the chat of a channel look at somebody again, after a
// ban, a new role or a follow.
func (s *Service) MemberChanged(channelID, userID string) {
	s.channels.members.forget(memberKey{channelID, userID})

	go func() {
		if room := s.channels.room(channelID); room != nil {
			for _, client := range room.clientsOf(userID) {
				s.tellRoom(client, true)
			}
		}
	}()
}

// PersonChanged makes the chats of all channels look at somebody again, after
// something about the account changed.
func (s *Service) PersonChanged(userID string) {
	s.channels.members.forgetWhere(func(key memberKey) bool { return key.userID == userID })

	go func() {
		for _, client := range s.channels.clientsForUser(userID) {
			s.tellRoom(client, true)
		}
	}()
}

// DisconnectUser closes every chat connection of somebody, in all channels. When
// they come back, the chats look at them again.
func (s *Service) DisconnectUser(userID string) {
	s.channels.members.forgetWhere(func(key memberKey) bool { return key.userID == userID })

	clients, err := s.GetClientsForUser(userID)
	if err != nil {
		return
	}
	for _, client := range clients {
		go client.close()
	}
}

// DisconnectToken closes the chat connections that were opened with a token, in
// all channels, after the browser that had it was signed out. Other browsers of
// the same person stay.
func (s *Service) DisconnectToken(token string) {
	// Guests have none.
	if token == "" {
		return
	}
	for _, client := range slices.Concat(s.GetClients(), s.channels.everybody()) {
		if client.accessToken == token {
			go client.close()
		}
	}
}

// roomInfo returns what a channel says about its chat, or
// models.ErrChannelNotFound.
func (s *Service) roomInfo(channelID string) (*roomInfo, error) {
	return s.channels.infos.get(channelID, func() (*roomInfo, error) {
		if s.rooms == nil {
			return nil, models.ErrChannelNotFound
		}
		room, err := s.rooms.ChatRoom(channelID)
		if err != nil {
			return nil, err
		}
		return &roomInfo{ChatRoom: *room, blockedWords: wordfilter.New(room.Settings.BlockedWords)}, nil
	})
}

// member returns what a user is in a channel, or nil for one without an account.
func (s *Service) member(channelID, userID string) (*models.ChatMember, error) {
	member, err := s.channels.members.get(memberKey{channelID, userID}, func() (*models.ChatMember, error) {
		return s.rooms.ChatMember(channelID, userID)
	})
	if errors.Is(err, models.ErrAccountNotFound) {
		return nil, nil
	}
	return member, err
}

// limitOf is how many connections an origin can have.
func (s *Service) limitOf(from origin) int {
	switch {
	case from.kind == personSocket:
		return maxSocketsPerPerson
	case from.name != "":
		return maxSocketsPerAddress
	case from.kind == ownSocket:
		// The server's own chat may be all that somebody runs, behind a proxy that
		// was never named. It gets half of all connections, so that some are left
		// for the channels.
		return max(maxSocketsShared, int(min(s.maxSocketConnectionLimit/2, math.MaxInt32)))
	}
	return maxSocketsShared
}

// admit counts a connection to a chat, or returns the HTTP status that says why
// there is no room for it. Anybody can be a guest, as often as they have
// addresses, so that guests only get half of all connections.
func (s *Service) admit(place seat) (status int) {
	r := &s.channels
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.total >= s.maxSocketConnectionLimit || place.isGuest() && r.guests >= s.maxSocketConnectionLimit/2 {
		return http.StatusServiceUnavailable
	}
	for _, from := range place {
		if r.sockets[from] >= s.limitOf(from) {
			return http.StatusTooManyRequests
		}
	}
	for _, from := range place {
		r.sockets[from]++
	}
	r.total++
	if place.isGuest() {
		r.guests++
	}
	return 0
}

func (r *channelRooms) release(place seat) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.releaseLocked(place)
}

func (r *channelRooms) releaseLocked(place seat) {
	r.total--
	if place.isGuest() {
		r.guests--
	}
	for _, from := range place {
		if r.sockets[from]--; r.sockets[from] <= 0 {
			delete(r.sockets, from)
		}
	}
}

// enter puts a client into the room of its channel, and reports whether its
// user was not there already or a moment ago.
func (r *channelRooms) enter(c *Client) (isNew bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	room := r.open[c.channelID]
	if room == nil {
		room = newChannelRoom(c.channelID)
		r.open[c.channelID] = room
	}

	room.mu.Lock()
	defer room.mu.Unlock()
	c.room = room
	if c.User != nil {
		isNew = room.users[c.User.ID] == 0
		room.users[c.User.ID]++
		if pending := room.parting[c.User.ID]; pending != nil {
			pending.timer.Stop()
			delete(room.parting, c.User.ID)
			isNew = false
		}
	}
	room.clients[c.Id] = c
	return isNew
}

// leaveRoom takes a client that has disconnected out of its room. The others are
// told if its user does not come back soon.
func (s *Service) leaveRoom(c *Client) {
	s.channels.mu.Lock()
	defer s.channels.mu.Unlock()
	s.channels.releaseLocked(c.place)

	room := c.room
	room.mu.Lock()
	defer room.mu.Unlock()
	delete(room.clients, c.Id)
	if c.User != nil {
		if room.users[c.User.ID]--; room.users[c.User.ID] == 0 {
			delete(room.users, c.User.ID)
		}
	}
	if len(room.clients) == 0 {
		for _, pending := range room.parting {
			pending.timer.Stop()
		}
		delete(s.channels.open, room.id)
		return
	}

	if !c.announced || room.users[c.User.ID] > 0 {
		return
	}
	pending := &pendingUserPart{}
	room.parting[c.User.ID] = pending
	pending.timer = time.AfterFunc(s.channels.partDelay, func() { s.userPartedRoom(c, pending) })
}

func (s *Service) userPartedRoom(c *Client, pending *pendingUserPart) {
	c.room.mu.Lock()
	current := c.room.parting[c.User.ID] == pending
	if current {
		delete(c.room.parting, c.User.ID)
	}
	c.room.mu.Unlock()

	if current {
		s.announce(c, events.UserParted)
	}
}

// announce tells a room that somebody came or left.
func (s *Service) announce(c *Client, eventType events.EventType) {
	if !s.configRepository.GetChatJoinPartMessagesEnabled() || c.room.size() > maxAnnouncedRoom {
		return
	}
	member, err := s.member(c.channelID, c.User.ID)
	if err != nil || member == nil {
		log.Debugln("unable to announce somebody in a chat:", err)
		return
	}

	event := events.ChannelPresence{Author: channelUser(c.User, member)}
	event.SetDefaults()
	event.Type = eventType
	event.ChannelID = c.channelID
	if err := c.room.send(event.GetBroadcastPayload()); err != nil {
		log.Errorln("error telling a chat who is there:", err)
	}
}

func (r *channelRoom) size() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.clients)
}

func (r *channelRoom) clientsOf(userID string) []*Client {
	return slices.DeleteFunc(r.everybody(), func(client *Client) bool {
		return client.User == nil || client.User.ID != userID
	})
}

func (r *channelRoom) everybody() []*Client {
	r.mu.Lock()
	defer r.mu.Unlock()
	clients := make([]*Client, 0, len(r.clients))
	for _, client := range r.clients {
		clients = append(clients, client)
	}
	return clients
}

// send gives everybody in the room a payload. A client that stopped reading is
// dropped and holds up nobody.
func (r *channelRoom) send(payload events.EventPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	r.sending.Lock()
	defer r.sending.Unlock()
	for _, client := range r.everybody() {
		if !client.trySend(data) {
			go client.close()
		}
	}
	return nil
}

func (r *channelRooms) room(channelID string) *channelRoom {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.open[channelID]
}

// clientsForUser returns the connections of somebody to the chats of all
// channels.
func (r *channelRooms) clientsForUser(userID string) []*Client {
	return slices.DeleteFunc(r.everybody(), func(client *Client) bool {
		return client.User == nil || client.User.ID != userID
	})
}

// everybody returns the connections to the chats of all channels.
func (r *channelRooms) everybody() []*Client {
	r.mu.Lock()
	rooms := make([]*channelRoom, 0, len(r.open))
	for _, room := range r.open {
		rooms = append(rooms, room)
	}
	r.mu.Unlock()

	var clients []*Client
	for _, room := range rooms {
		clients = append(clients, room.everybody()...)
	}
	return clients
}

func (s *Service) sendToChannel(channelID string, payload events.EventPayload) error {
	if room := s.channels.room(channelID); room != nil {
		return room.send(payload)
	}
	return nil
}
