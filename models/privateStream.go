package models

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// GuestSessionPrefix is what the sessions of guests start with.
const GuestSessionPrefix = "guest:"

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

// GuestSession names the current guest link in the sessions and notifications of
// those who came with it, so that both end with the link. It is empty when there
// is no link.
func (p PrivateStream) GuestSession() string {
	if p.GuestKey == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(p.GuestKey))
	return GuestSessionPrefix + hex.EncodeToString(sum[:8])
}
