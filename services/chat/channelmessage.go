package chat

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
)

// maxChannelMessageLength is how many characters a message can have.
const maxChannelMessageLength = 500

// standing checks whether somebody may write in a chat at all, whatever it is.
// member is nil for somebody without an account.
//
// The first three are rules of this server and hold for everybody. The others
// are the channel's, and its owner and moderators are exempt from them.
func standing(rules models.ChatSettings, member *models.ChatMember, now time.Time) *refusal {
	switch {
	case member == nil:
		return &refusal{code: events.RefusedSignedOut}
	case member.Suspended:
		return &refusal{code: events.RefusedSuspended}
	case !member.MayChat:
		return &refusal{code: events.RefusedEmailUnverified}
	case isExempt(member):
		return nil
	}

	if member.Banned {
		if member.BannedUntil == nil {
			return &refusal{code: events.RefusedBanned}
		}
		if left := member.BannedUntil.Sub(now); left > 0 {
			return &refusal{code: events.RefusedBanned, wait: left}
		}
	}
	if needed := rules.FollowersOnlyMinutes; needed > models.FollowersOnlyOff {
		if member.FollowedAt == nil {
			return &refusal{code: events.RefusedFollowersOnly, needed: needed}
		}
		if left := minutesLeft(*member.FollowedAt, needed, now); left > 0 {
			return &refusal{code: events.RefusedFollowersOnly, needed: needed, wait: left}
		}
	}
	if left := minutesLeft(member.AccountCreatedAt, rules.MinAccountAgeMinutes, now); rules.MinAccountAgeMinutes > 0 && left > 0 {
		return &refusal{code: events.RefusedAccountAge, needed: rules.MinAccountAgeMinutes, wait: left}
	}
	if member.Level < rules.MinLevel {
		return &refusal{code: events.RefusedLevel, needed: rules.MinLevel}
	}
	return nil
}

func isExempt(member *models.ChatMember) bool {
	return member.Role == models.ChatRoleOwner || member.Role == models.ChatRoleModerator
}

func minutesLeft(since time.Time, minutes int, now time.Time) time.Duration {
	return since.Add(time.Duration(minutes) * time.Minute).Sub(now)
}

// channelFrameReceived handles what a client sent to the chat of a channel.
func (s *Service) channelFrameReceived(c *Client, data []byte) {
	var frame struct {
		Type events.EventType `json:"type"`
		Body string           `json:"body"`
	}
	err := json.Unmarshal(data, &frame)
	switch {
	case frame.Type == events.PONG:
		return
	case c.User == nil:
		c.sendPayload((&refusal{code: events.RefusedSignedOut}).event())
		return
	case err != nil || frame.Type != events.MessageSent:
		// Names and colors are those of the account.
		log.Debugln("a client sent something that is not a message to the chat of a channel")
		return
	}

	refused, err := s.channelMessageSent(c, frame.Body)
	if errors.Is(err, models.ErrChannelNotFound) {
		go c.close()
		return
	} else if err != nil {
		log.Errorln("unable to handle a message for the chat of a channel:", err)
		return
	}
	if refused != nil {
		c.sendPayload(refused.event())
		// The client may not know yet that it can't write any more.
		s.tellRoom(c, false)
	}
}

// channelMessageSent sends a message to everybody in a channel's chat, or
// returns why it doesn't.
func (s *Service) channelMessageSent(c *Client, body string) (*refusal, error) {
	info, member, err := s.lookUp(c)
	if err != nil {
		return nil, err
	}
	now := s.channels.now()
	if refused := standing(info.Settings, member, now); refused != nil {
		return refused, nil
	}
	if utf8.RuneCountInString(strings.TrimSpace(body)) > maxChannelMessageLength {
		return &refusal{code: events.RefusedTooLong, needed: maxChannelMessageLength}, nil
	}

	text, hidden := cleanText(body)
	message := newWritten(text, hidden)
	if message.isEmpty() {
		if hidden > 0 {
			return &refusal{code: events.RefusedSpam}, nil
		}
		return nil, nil
	}
	if refused := message.check(info, isExempt(member)); refused != nil {
		return refused, nil
	}

	// Read from the database every time, so that somebody who was blocked or
	// signed out can't go on writing.
	user := s.userRepository.GetUserByToken(c.accessToken)
	if user == nil || user.ID != c.User.ID {
		return &refusal{code: events.RefusedSignedOut}, nil
	}
	if user.DisabledAt != nil {
		s.DisconnectClients([]*Client{c})
		return nil, nil
	}

	if !isExempt(member) {
		said := line{at: now, channelID: c.channelID, userID: user.ID, text: likeness(message.readable)}
		if refused := s.channels.memory.talker(user.ID, now).admit(c.room, said, info.Settings); refused != nil {
			return refused, nil
		}
	}
	return nil, s.publish(c, user, member, message)
}

// publish stores a message before anybody sees it, so that whoever sees it can
// also hide it.
func (s *Service) publish(c *Client, user *models.User, member *models.ChatMember, message written) error {
	event := events.ChannelMessage{Author: channelUser(user, member)}
	event.Event.SetDefaults()
	event.Type = events.MessageSent
	event.ChannelID = c.channelID
	event.User = event.Author.User
	event.RawBody = message.text
	event.Body = message.rendered

	s.chatMessageRepository.SaveUserMessage(event.UserMessageEvent)
	if err := c.room.send(event.GetBroadcastPayload()); err != nil {
		return err
	}
	if s.activity != nil {
		s.activity.Chatted(member.AccountID)
	}
	return nil
}

// written is a message in the forms in which it is checked.
type written struct {
	text string
	// rendered is what is sent. readable is what people read in it, and
	// addresses where its links lead.
	rendered, readable, addresses string
	hidden                        int
}

func newWritten(text string, hidden int) written {
	rendered, readable, addresses := renderChannelMessage(text)
	return written{text: text, rendered: rendered, readable: readable, addresses: addresses, hidden: hidden}
}

func (w written) isEmpty() bool { return w.rendered == "" }

// check looks for what a chat does not allow in a message.
func (w written) check(info *roomInfo, exempt bool) *refusal {
	// Characters that cleanText takes out are only still here when they were
	// written as HTML, which nobody does by accident.
	if hasUnseen(w.readable) {
		return &refusal{code: events.RefusedSpam}
	}
	if exempt {
		return nil
	}

	switch {
	case !info.Settings.AllowLinks && hasLink(w.rendered, w.readable):
		return &refusal{code: events.RefusedLinks}
	case info.blockedWords.Blocks(w.readable) || info.blockedWords.Blocks(w.addresses):
		return &refusal{code: events.RefusedBlockedWord}
	case protectionOf(info.Settings.Protection).isFlood(w.rendered, w.readable, w.hidden):
		return &refusal{code: events.RefusedSpam}
	}
	return nil
}

// channelUser is somebody as the chat of a channel shows them. What is only
// about the server's own chat is left out: who moderates there, and the names
// that people had. member is nil for somebody whose account is gone.
func channelUser(user *models.User, member *models.ChatMember) events.ChannelUser {
	result := events.ChannelUser{User: &models.User{
		ID:            user.ID,
		DisplayName:   user.DisplayName,
		DisplayColor:  user.DisplayColor,
		CreatedAt:     user.CreatedAt,
		Authenticated: user.Authenticated,
		PreviousNames: []string{},
	}}
	if member != nil {
		// A name that was changed in the server's own chat does not count here.
		result.DisplayName = member.Username
		result.Level = member.Level
		result.Role = member.Role
	}
	return result
}

// ChannelHistory returns the latest visible messages of a channel, the oldest
// first.
func (s *Service) ChannelHistory(channelID string) ([]events.ChannelMessage, error) {
	messages, err := s.chatMessageRepository.GetChannelHistory(channelID)
	if err != nil {
		return nil, err
	}

	history := make([]events.ChannelMessage, len(messages))
	for i, message := range messages {
		member, err := s.member(channelID, message.User.ID)
		if err != nil {
			return nil, err
		}
		history[i] = events.ChannelMessage{UserMessageEvent: message, Author: channelUser(message.User, member)}
	}
	return history, nil
}
