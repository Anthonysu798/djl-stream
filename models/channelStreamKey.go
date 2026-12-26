package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

const (
	channelStreamKeyPrefix = "djl_"
	channelStreamKeyLength = 32
	// channelStreamKeyAlphabet has 32 characters, so that a random byte picks
	// each of them equally often. The ones that look alike are not in it.
	channelStreamKeyAlphabet = "abcdefghijkmnpqrstuvwxyz23456789"
)

// NewChannelStreamKey returns a stream key nobody has.
func NewChannelStreamKey() string {
	key := make([]byte, channelStreamKeyLength)
	// It never fails, see crypto/rand.
	_, _ = rand.Read(key)
	for i, b := range key {
		key[i] = channelStreamKeyAlphabet[int(b)%len(channelStreamKeyAlphabet)]
	}
	return channelStreamKeyPrefix + string(key)
}

// HashChannelStreamKey returns what a channel is looked up by when a stream
// arrives.
func HashChannelStreamKey(streamKey string) string {
	hash := sha256.Sum256([]byte(streamKey))
	return hex.EncodeToString(hash[:])
}
