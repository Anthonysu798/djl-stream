package recordings

import (
	"sync"

	"github.com/nareix/joy5/av"
)

// queueLimit is how much video can wait for the disk: more than half a minute of
// a broadcast with 6 Mbit/s.
const queueLimit = 32 << 20

// item is one thing for the recording to deal with, in the order in which it
// happened.
type item struct {
	packet av.Packet

	// connected marks the start of a connection. hasAudio tells whether it will
	// have sound.
	connected bool
	hasAudio  bool

	// gap marks video that was left out before this.
	gap bool
}

// queue takes the video from the broadcaster without ever making it wait. When
// the disk can't keep up, it leaves video out until the disk has caught up.
type queue struct {
	mu     sync.Mutex
	items  []item
	bytes  int
	full   bool
	closed bool

	// ready has something in it when there are items or the queue was closed.
	ready chan struct{}
}

func newQueue() *queue {
	return &queue{ready: make(chan struct{}, 1)}
}

func (q *queue) connect(hasAudio bool) {
	q.add(item{connected: true, hasAudio: hasAudio})
}

// push adds a packet, unless there is no room.
func (q *queue) push(packet av.Packet) {
	q.add(item{packet: packet})
}

func (q *queue) add(it item) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	if !it.isSmall() && !q.hasRoom(&it) {
		return
	}
	q.items = append(q.items, it)
	q.bytes += len(it.packet.Data)
	q.signal()
}

// isSmall is true for what must not be lost: connections and descriptions of
// the video.
func (it *item) isSmall() bool {
	return it.connected || it.packet.Type == av.H264DecoderConfig || it.packet.Type == av.AACDecoderConfig
}

// hasRoom reports whether a frame can be added. It needs mu.
func (q *queue) hasRoom(it *item) bool {
	if !q.full {
		q.full = q.bytes+len(it.packet.Data) > queueLimit
		return !q.full
	}
	// Video can only start again at a keyframe.
	if q.bytes > 0 || it.packet.Type != av.H264 || !it.packet.IsKeyFrame {
		return false
	}
	q.full = false
	it.gap = true
	return true
}

// take returns all items, and whether these are the last ones.
func (q *queue) take() ([]item, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	items := q.items
	q.items = nil
	return items, q.closed
}

// done says that these items were dealt with.
func (q *queue) done(items []item) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range items {
		q.bytes -= len(items[i].packet.Data)
	}
}

// isBehind reports whether video is being left out right now.
func (q *queue) isBehind() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.full
}

func (q *queue) close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.signal()
}

func (q *queue) signal() {
	select {
	case q.ready <- struct{}{}:
	default:
	}
}
