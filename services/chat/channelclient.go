package chat

import (
	"errors"
	"net/http"
	"reflect"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
	"golang.org/x/time/rate"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// maxChannelFrame has room for a message that is far too long, so that its
	// sender can be told. Whoever sends more is disconnected.
	maxChannelFrame = 32 * 1024

	// framesPerSecond and frameBurst are more than anybody can type. Whoever
	// sends more is disconnected, before anything looks at what it is.
	framesPerSecond = 5
	frameBurst      = 20

	// recheckEvery is how often somebody who can't write is looked at again when
	// nothing tells the chat about a change, as with levels and email addresses.
	recheckEvery = time.Minute
)

// channelClient is the part of a Client that is in the chat of a channel.
type channelClient struct {
	// room is nil for a client of the server's own chat.
	room      *channelRoom
	channelID string
	place     seat
	// announced is whether the room was told that the user is here.
	announced bool

	stateMu sync.Mutex
	// state is what the client was last told about the room.
	state *events.ChatRoomEvent
	// recheck tells the client when it can write. It belongs to Client.mu.
	recheck *time.Timer
}

// handleChannelConnection connects somebody to the chat of a channel. Who they
// are is only taken from the token in the address. A browser sends cookies along
// with a connection that any other website makes.
func (s *Service) handleChannelConnection(w http.ResponseWriter, r *http.Request, channelID string) {
	ipAddress := utils.GetIPAddressFromRequest(r)
	if blocked, err := s.authRepository.IsIPAddressBannedEverywhere(ipAddress); blocked {
		w.WriteHeader(http.StatusForbidden)
		return
	} else if err != nil {
		log.Errorln("error determining if IP address is blocked: ", err)
	}

	accessToken := r.URL.Query().Get("accessToken")
	user, err := s.channelVisitor(channelID, accessToken)
	if errors.Is(err, models.ErrChannelNotFound) {
		http.Error(w, "there is no such channel", http.StatusNotFound)
		return
	} else if err != nil {
		log.Errorln("unable to look up a visitor of a chat:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	place := newSeat(guestSocket, utils.RateLimitKeys(r))
	if user != nil {
		place = append(newSeat(memberSocket, utils.RateLimitKeys(r)), origin{kind: personSocket, name: user.ID})
	}
	if status := s.admit(place); status != 0 {
		log.Debugln("there is no room for another connection to the chat of a channel")
		http.Error(w, events.ErrorMaxConnectionsExceeded, status)
		return
	}
	entered := false
	defer func() {
		if !entered {
			s.channels.release(place)
		}
	}()

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Debugln(err)
		return
	}
	if user != nil && user.DisabledAt != nil {
		_ = conn.WriteJSON(events.EventPayload{payloadKeyType: events.ErrorUserDisabled})
		_ = conn.Close()
		return
	}

	entered = true
	s.enterRoom(&Client{
		server:      s,
		conn:        conn,
		User:        user,
		IPAddress:   ipAddress,
		accessToken: accessToken,
		send:        make(chan []byte, 256),
		UserAgent:   r.UserAgent(),
		ConnectedAt: time.Now(),
		channelClient: channelClient{
			channelID: channelID,
			place:     place,
		},
	})
}

// channelVisitor returns whose token it is, or nil for somebody who can only
// read: without a token, with one that is over, or without an account.
func (s *Service) channelVisitor(channelID, accessToken string) (*models.User, error) {
	if _, err := s.roomInfo(channelID); err != nil {
		return nil, err
	}
	if accessToken == "" {
		return nil, nil
	}
	user := s.userRepository.GetUserByToken(accessToken)
	if user == nil || user.DisabledAt != nil {
		return user, nil
	}
	if member, err := s.member(channelID, user.ID); err != nil || member == nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) enterRoom(c *Client) {
	s.mu.Lock()
	c.Id = s.seq
	s.seq++
	s.mu.Unlock()

	// First of all, before any message.
	state, _, err := s.stateOf(c)
	if err != nil {
		log.Debugln("unable to let somebody into a chat:", err)
		_ = c.conn.Close()
		s.channels.release(c.place)
		return
	}
	c.sendPayload(state)
	c.state = state
	c.announced = state.CanChat

	isNew := s.channels.enter(c)
	go c.writePump()
	go c.readChannelPump()

	// Something may have changed before the client was in the room.
	s.tellRoom(c, false)
	if isNew && c.announced {
		s.announce(c, events.UserJoined)
	}
}

// ChannelID returns the channel whose chat this is, models.MainChannelID for the
// server's own.
func (c *Client) ChannelID() string { return c.channelID }

// readChannelPump reads what a client sends to the chat of a channel. Messages
// are handled right here, so that one chat does not wait for another.
func (c *Client) readChannelPump() {
	defer c.close()

	frames := rate.NewLimiter(framesPerSecond, frameBurst)
	c.conn.SetReadLimit(maxChannelFrame)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { return c.conn.SetReadDeadline(time.Now().Add(pongWait)) })
	for {
		kind, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if !frames.Allow() {
			log.Debugln("disconnecting client", c.Id, "because it floods a chat")
			return
		}
		if kind == websocket.TextMessage {
			c.server.channelFrameReceived(c, data)
		}
	}
}

// tellRoom tells a client the rules of its room and whether it can write there.
// Unless it has to be told, it only is when something is different.
func (s *Service) tellRoom(c *Client, always bool) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	state, wait, err := s.stateOf(c)
	if errors.Is(err, models.ErrChannelNotFound) {
		go c.close()
		return
	} else if err != nil {
		log.Errorln("unable to look up the rules of a chat:", err)
		return
	}
	if always || !reflect.DeepEqual(c.state, state) {
		c.sendPayload(state)
	}
	c.state = state
	s.recheckLater(c, wait)
}

// stateOf returns what a client has to know about its room, and when to look
// again whether it can write there. That is zero when nothing will change.
func (s *Service) stateOf(c *Client) (state *events.ChatRoomEvent, wait time.Duration, err error) {
	info, member, err := s.lookUp(c)
	if err != nil {
		return nil, 0, err
	}

	refused := standing(info.Settings, member, s.channels.now())
	state = &events.ChatRoomEvent{
		Type:      events.ChatRoom,
		ChannelID: info.ChannelID,
		CanChat:   refused == nil,
		Rules:     events.ChatRulesFrom(info.Settings),
	}
	if refused != nil {
		state.Code = refused.code
	}
	if member == nil {
		return state, 0, nil
	}

	state.Role = member.Role
	if refused != nil {
		if wait = refused.wait; wait == 0 {
			wait = recheckEvery
		}
		if refused.code == events.RefusedBanned {
			state.Until = member.BannedUntil
		}
	}
	return state, wait, nil
}

func (s *Service) lookUp(c *Client) (*roomInfo, *models.ChatMember, error) {
	info, err := s.roomInfo(c.channelID)
	if err != nil || c.User == nil {
		return info, nil, err
	}
	member, err := s.member(c.channelID, c.User.ID)
	return info, member, err
}

// recheckLater looks again after wait at whether a client can write.
func (s *Service) recheckLater(c *Client, wait time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.recheck != nil {
		c.recheck.Stop()
		c.recheck = nil
	}
	if wait > 0 && c.send != nil {
		c.recheck = time.AfterFunc(wait, func() { s.tellRoom(c, false) })
	}
}
