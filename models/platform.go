package models

import (
	"errors"
	"time"
)

// MainChannelID is the channel of the server itself: the stream that is set up
// in the admin. It has no account.
const MainChannelID = ""

// MainChannelHandle is the address of the server's own channel.
const MainChannelHandle = "main"

// Errors that the services of the platform share.
var (
	ErrAccountNotFound = errors.New("there is no such account")
	ErrChannelNotFound = errors.New("there is no such channel")
)

// Account is a person who signed up.
type Account struct {
	ID string
	// UserID is who the person is in chat.
	UserID   string
	Username string
	Email    string
	// EmailVerifiedAt is nil until the person has proven the address.
	EmailVerifiedAt *time.Time
	// ConfirmBy is when the address has to be proven, or the account is deleted. It
	// is in the time that the site has been on, see siteclockrepository, and nil for
	// an account that stays, and until a code was sent.
	ConfirmBy *time.Duration
	Bio       string
	Links     []SocialHandle
	// Avatar and Banner are file names within the media directory.
	Avatar          string
	Banner          string
	Language        string
	Theme           string
	CreatedAt       time.Time
	SuspendedAt     *time.Time
	SuspendedReason string
}

// AccountSession is a browser that somebody is signed in with.
type AccountSession struct {
	ID        string
	AccountID string
	// ChatToken opens the chat for this browser alone.
	ChatToken  string
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
	UserAgent  string
	IPAddress  string
}

// Category is what a stream is about.
type Category struct {
	ID   string
	Slug string
	Name string
}

// Channel is where an account streams.
type Channel struct {
	ID        string
	AccountID string
	// OwnerUserID is the chat user of the account.
	OwnerUserID string
	// Handle is the username of the account, and the address of the channel.
	Handle     string
	Avatar     string
	Title      string
	Category   *Category
	Language   string
	Tags       []string
	Mature     bool
	Chat       ChatSettings
	Followers  int
	LastLiveAt *time.Time
	CreatedAt  time.Time
	// Suspended is set while the account is.
	Suspended bool
	// EmailVerified is whether the owner has proven the email address.
	EmailVerified bool
	// SearchEngines is whether search engines may show the channel. The site
	// itself lists it either way.
	SearchEngines bool
}

// ChatProtection is how strict a chat is with what looks like spam.
type ChatProtection string

// The levels of protection.
const (
	ChatProtectionOff    ChatProtection = "off"
	ChatProtectionLow    ChatProtection = "low"
	ChatProtectionMedium ChatProtection = "medium"
	ChatProtectionHigh   ChatProtection = "high"
)

// FollowersOnlyOff is the FollowersOnlyMinutes of a chat that is open to
// people who don't follow the channel.
const FollowersOnlyOff = -1

// ChatSettings are the chat rules of one channel. They are stored as JSON.
type ChatSettings struct {
	Protection      ChatProtection `json:"protection"`
	SlowModeSeconds int            `json:"slowModeSeconds"`
	// FollowersOnlyMinutes is how long somebody must have followed the channel
	// to chat, or FollowersOnlyOff.
	FollowersOnlyMinutes int      `json:"followersOnlyMinutes"`
	MinAccountAgeMinutes int      `json:"minAccountAgeMinutes"`
	MinLevel             int      `json:"minLevel"`
	AllowLinks           bool     `json:"allowLinks"`
	BlockedWords         []string `json:"blockedWords"`
	Rules                string   `json:"rules"`
}

// DefaultChatSettings are the rules of a channel that has not set its own.
func DefaultChatSettings() ChatSettings {
	return ChatSettings{
		Protection:           ChatProtectionMedium,
		FollowersOnlyMinutes: FollowersOnlyOff,
		AllowLinks:           true,
	}
}

// ChatRole is what somebody may do in a chat.
type ChatRole string

// The roles in a chat. Everybody without one is a viewer.
const (
	ChatRoleOwner     ChatRole = "owner"
	ChatRoleModerator ChatRole = "moderator"
)

// ChatRoom is the chat of a channel.
type ChatRoom struct {
	ChannelID   string
	Handle      string
	OwnerUserID string
	Settings    ChatSettings
}

// ChatMember is what a chat has to know about somebody with an account.
type ChatMember struct {
	AccountID        string
	Username         string
	Role             ChatRole
	Level            int
	AccountCreatedAt time.Time
	// FollowedAt is nil for somebody who does not follow the channel.
	FollowedAt *time.Time
	// MayChat is false until the email address is verified, when this server
	// asks for that.
	MayChat   bool
	Suspended bool
	// Banned stays true after BannedUntil has passed only if that is nil.
	Banned      bool
	BannedUntil *time.Time
}

// LiveChannel is a channel that is on the air.
type LiveChannel struct {
	ChannelID   string
	BroadcastID string
	StartedAt   time.Time
	Viewers     int
	PeakViewers int
	// Reconnecting is set while the connection of the creator is lost.
	Reconnecting bool
	// HasThumbnail is set once there is a picture of the stream.
	HasThumbnail bool
}

// ChannelDirectory finds channels.
type ChannelDirectory interface {
	// ChannelByStreamKey returns ErrChannelNotFound for a key nobody has.
	ChannelByStreamKey(streamKey string) (*Channel, error)
	ChannelByID(channelID string) (*Channel, error)
}

// LiveChannels knows which channels are on the air.
type LiveChannels interface {
	// Live returns them in no particular order, without the server's own.
	Live() []LiveChannel
	LiveChannel(channelID string) (LiveChannel, bool)
	// End takes a channel off the air and reports whether it was on.
	End(channelID string) bool
}

// Gate keeps out who the operator has blocked. It has nothing to do with bans
// from chat.
type Gate interface {
	// MaySignUp takes an email address and where the person is.
	MaySignUp(email, ipAddress string) (bool, error)
	// MayGoLive takes the owner of a channel and where the video comes from.
	MayGoLive(accountID, ipAddress string) (bool, error)
}

// ChatRooms tells a chat about its channels and the people in them.
type ChatRooms interface {
	// ChatRoom returns ErrChannelNotFound for a channel that does not exist.
	ChatRoom(channelID string) (*ChatRoom, error)
	// ChatMember returns ErrAccountNotFound for a chat user without an account.
	ChatMember(channelID, userID string) (*ChatMember, error)
}

// Activity gives people experience for what they do. The limits per day are its
// own business: callers report everything.
type Activity interface {
	// Chatted reports a message that was accepted.
	Chatted(accountID string)
	// Watched reports a signed-in viewer. It comes every 30 seconds.
	Watched(accountID string)
	Followed(accountID, channelID string)
	// Streamed reports the owner of a live channel. It comes every minute.
	Streamed(accountID string)
}
