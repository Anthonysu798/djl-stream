package rtmp

import (
	"io"
	"sync/atomic"

	"github.com/nareix/joy5/av"
)

// EndReason says why no more video comes from an inbound connection.
type EndReason int32

const (
	// StillConnected is the reason of a connection that has not ended.
	StillConnected EndReason = iota
	// ConnectionLost means that the video stopped without a word, as it does
	// when the network fails or the broadcasting software crashes.
	ConnectionLost
	// EndedBySoftware means that the broadcasting software said that it is done.
	EndedBySoftware
	// EndedByServer means that this server ended the connection on purpose.
	EndedByServer
)

// Broadcast is one inbound connection with a valid stream key.
type Broadcast struct {
	// Video is the inbound video and audio as FLV.
	Video *io.PipeReader

	// StreamKey is the key the broadcasting software connected with.
	StreamKey string

	// Address is where the software is, without the port.
	Address string

	// HasAudio tells whether audio comes in next to the video.
	HasAudio bool

	// OnPacket gets every packet once the transcoder has it. It is called by the
	// goroutine that reads the connection, so it must not wait for anything. It
	// has to be set before the callback that reports the broadcast returns.
	OnPacket func(av.Packet)

	reason atomic.Int32
}

// EndReason returns why the connection ended, or StillConnected.
func (b *Broadcast) EndReason() EndReason {
	return EndReason(b.reason.Load())
}

// End records why the connection ended. The first reason stays.
func (b *Broadcast) End(reason EndReason) {
	b.reason.CompareAndSwap(int32(StillConnected), int32(reason))
}
