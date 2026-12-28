package models

import (
	"time"

	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	moderatorScopeKey = "MODERATOR"
)

type User struct {
	CreatedAt       time.Time  `json:"createdAt"`
	DisabledAt      *time.Time `json:"disabledAt,omitempty"`
	DisabledReason  string     `json:"-"`
	NameChangedAt   *time.Time `json:"nameChangedAt,omitempty"`
	AuthenticatedAt *time.Time `json:"-"`
	TimeoutUntil    *time.Time `json:"-"`
	ID              string     `json:"id"`
	DisplayName     string     `json:"displayName"`
	PreviousNames   []string   `json:"previousNames"`
	Scopes          []string   `json:"scopes,omitempty"`
	AuthProviders   []string   `json:"authProviders,omitempty"`
	DisplayColor    int        `json:"displayColor"`
	IsBot           bool       `json:"isBot"`
	Authenticated   bool       `json:"authenticated"`
}

// UserWithDisabledReason includes the moderation-only reason and timeout that
// must not appear in public chat or webhook payloads.
type UserWithDisabledReason struct {
	*User
	TimeoutUntil   *time.Time `json:"timeoutUntil,omitempty"`
	DisabledReason string     `json:"disabledReason,omitempty"`
	// Account is for somebody who signed up. They are deleted together with the
	// account, and only there.
	Account *UserAccount `json:"account,omitempty"`
}

// UserAccount says whose account a chat user belongs to. People choose the name
// that the chat shows, also one that is the username of somebody else, so nothing
// must be done to an account because of that name.
type UserAccount struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// UserWithDisabledReasonFrom exposes the moderation-only details to
// authenticated admin and moderator endpoints.
func UserWithDisabledReasonFrom(user *User) *UserWithDisabledReason {
	if user == nil {
		return nil
	}
	return &UserWithDisabledReason{User: user, DisabledReason: user.DisabledReason, TimeoutUntil: user.ActiveTimeout()}
}

// UsersWithDisabledReasonsFrom converts a collection for authenticated admin
// endpoints.
func UsersWithDisabledReasonsFrom(users []*User) []*UserWithDisabledReason {
	result := make([]*UserWithDisabledReason, 0, len(users))
	for _, user := range users {
		result = append(result, UserWithDisabledReasonFrom(user))
	}
	return result
}

// IsEnabled will return if this single user is enabled.
func (u *User) IsEnabled() bool {
	return u.DisabledAt == nil
}

// ActiveTimeout returns when the user may write in chat again, or nil if they
// already can.
func (u *User) ActiveTimeout() *time.Time {
	if u.TimeoutUntil == nil || !u.TimeoutUntil.After(time.Now()) {
		return nil
	}
	return u.TimeoutUntil
}

// IsModerator will return if the user has moderation privileges.
func (u *User) IsModerator() bool {
	_, hasModerationScope := utils.FindInSlice(u.Scopes, moderatorScopeKey)
	return hasModerationScope
}
