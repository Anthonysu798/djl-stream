package events

import (
	"time"

	"github.com/Anthonysu798/djl-stream/models"
)

// What only the chats of the channels send. The server's own chat has none of it.

const (
	// ChatRefused tells somebody that their message was not accepted.
	ChatRefused EventType = "CHAT_REFUSED"
	// ChatRoom tells somebody the rules of a chat and whether they can write in it.
	ChatRoom EventType = "CHAT_ROOM"
)

// RefusalCode is why somebody can't write, or can't write this. The web
// interface translates it.
type RefusalCode string

// The reasons.
const (
	RefusedSlowMode        RefusalCode = "slow_mode"
	RefusedFollowersOnly   RefusalCode = "followers_only"
	RefusedAccountAge      RefusalCode = "account_age"
	RefusedLevel           RefusalCode = "level"
	RefusedBanned          RefusalCode = "banned"
	RefusedEmailUnverified RefusalCode = "email_unverified"
	RefusedLinks           RefusalCode = "links"
	RefusedBlockedWord     RefusalCode = "blocked_word"
	RefusedTooFast         RefusalCode = "too_fast"
	RefusedRepeated        RefusalCode = "repeated"
	RefusedTooLong         RefusalCode = "too_long"
	RefusedSpam            RefusalCode = "spam"
	RefusedSignedOut       RefusalCode = "signed_out"
	RefusedSuspended       RefusalCode = "suspended"
)

// ChatRefusedEvent answers a message that was not accepted. Only its sender
// gets it.
type ChatRefusedEvent struct {
	Type EventType   `json:"type"`
	Code RefusalCode `json:"code"`
	// RetryAfter is in how many seconds the same message could be accepted.
	RetryAfter int `json:"retryAfter,omitempty"`
	// Needed is the number that was not reached: minutes, a level, or for a
	// message that is too long the most characters it can have.
	Needed int `json:"needed,omitempty"`
}

// ChatRules are the rules of a chat as visitors see them.
type ChatRules struct {
	Protection           models.ChatProtection `json:"protection"`
	SlowModeSeconds      int                   `json:"slowModeSeconds"`
	FollowersOnlyMinutes int                   `json:"followersOnlyMinutes"`
	MinAccountAgeMinutes int                   `json:"minAccountAgeMinutes"`
	MinLevel             int                   `json:"minLevel"`
	AllowLinks           bool                  `json:"allowLinks"`
	Rules                string                `json:"rules"`
}

// ChatRulesFrom leaves out the blocked words, which are for the owner and the
// moderators only.
func ChatRulesFrom(settings models.ChatSettings) ChatRules {
	return ChatRules{
		Protection:           settings.Protection,
		SlowModeSeconds:      settings.SlowModeSeconds,
		FollowersOnlyMinutes: settings.FollowersOnlyMinutes,
		MinAccountAgeMinutes: settings.MinAccountAgeMinutes,
		MinLevel:             settings.MinLevel,
		AllowLinks:           settings.AllowLinks,
		Rules:                settings.Rules,
	}
}

// ChatRoomEvent tells somebody about the chat they are in and what they may do
// there.
type ChatRoomEvent struct {
	Type      EventType `json:"type"`
	ChannelID string    `json:"channel"`
	CanChat   bool      `json:"canChat"`
	// Code is why they can't write.
	Code RefusalCode     `json:"code,omitempty"`
	Role models.ChatRole `json:"role,omitempty"`
	// Until is when a ban ends. A ban for good has none.
	Until *time.Time `json:"until,omitempty"`
	Rules ChatRules  `json:"rules"`
}

// ChannelUser is somebody in the chat of a channel, with what the badges next to
// the name show.
type ChannelUser struct {
	*models.User
	Level int             `json:"level"`
	Role  models.ChatRole `json:"role,omitempty"`
}

// ChannelMessage is a message of a channel's chat.
type ChannelMessage struct {
	UserMessageEvent
	// Author takes the place of the user that every message has.
	Author ChannelUser `json:"user"`
}

// GetBroadcastPayload will return the object to send to everybody in the chat.
func (e *ChannelMessage) GetBroadcastPayload() EventPayload {
	payload := e.UserMessageEvent.GetBroadcastPayload()
	payload[payloadKeyUser] = e.Author
	return payload
}

// ChannelPresence is somebody who came to the chat of a channel or left it.
type ChannelPresence struct {
	Event
	Author ChannelUser
}

// GetBroadcastPayload will return the object to send to everybody in the chat.
func (e *ChannelPresence) GetBroadcastPayload() EventPayload {
	return EventPayload{
		payloadKeyType:      e.Type,
		"id":                e.ID,
		payloadKeyTimestamp: e.Timestamp,
		payloadKeyUser:      e.Author,
	}
}
