package models

import "time"

// PrivateStream says who may watch. While it is enabled, only people who know
// the password or have the guest link get in.
type PrivateStream struct {
	// SessionsSince is when SessionKey was made.
	SessionsSince time.Time
	PasswordHash  string
	// GuestKey is the secret in the guest link, or empty when there is no link.
	GuestKey string
	// SessionKey signs the cookies of everyone who is signed in. A new one
	// signs them all out.
	SessionKey []byte
	Enabled    bool
	// ShowLiveState tells visitors without the password whether the stream is
	// live.
	ShowLiveState bool
}
