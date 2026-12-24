package recordings

import (
	"slices"
	"sync"
	"time"

	"github.com/nareix/joy5/av"
)

// queueLimit is how much video can wait for the disk: more than half a minute of
// a broadcast with 6 Mbit/s.
const queueLimit = 32 << 20

// itemCost is what an item takes in memory next to its content, counted
// generously. Without it, tiny packets would take far more than the limit.
const itemCost = 512

// item is one thing for the recording to deal with, in the order in which it
// happened.
type item struct {
	packet av.Packet
	// arrived is when the packet came from the broadcaster, however long it
	// waits here.
	arrived time.Time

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
	mu    sync.Mutex
	items []item
	bytes int
	// taken is how many items are being dealt with.
	taken  int
	full   bool
	closed bool

	// source is the connection that packets are taken from.
	source *connection

	// ready has something in it when there are items or the queue was closed.
	ready chan struct{}
}

func newQueue() *queue {
	return &queue{ready: make(chan struct{}, 1)}
}

// connect begins with the packets of a connection. Those of others are ignored
// from now on.
func (q *queue) connect(source *connection, hasAudio bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.source = source
	q.add(item{connected: true, hasAudio: hasAudio})
}

// push adds a packet, unless there is no room.
func (q *queue) push(source *connection, packet av.Packet, arrived time.Time) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.source == source {
		q.add(item{packet: packet, arrived: arrived})
	}
}

// add needs mu.
func (q *queue) add(it item) {
	if q.closed {
		return
	}
	if it.isSmall() {
		q.dropReplaced(&it)
	} else if !q.hasRoom(&it) {
		return
	}
	q.items = append(q.items, it)
	q.bytes += it.cost()
	q.signal()
}

func (it *item) cost() int {
	return len(it.packet.Data) + itemCost
}

// isSmall is true for what must not be lost: connections and descriptions of
// the video.
func (it *item) isSmall() bool {
	return it.connected || it.packet.Type == av.H264DecoderConfig || it.packet.Type == av.AACDecoderConfig
}

// dropReplaced removes what doesn't matter anymore because of it: at the end of
// the queue, only the latest connection and description count. So they can't
// pile up while there is no room for frames.
func (q *queue) dropReplaced(it *item) {
	for i := len(q.items) - 1; i >= 0 && q.items[i].isSmall(); i-- {
		if it.connected || (!q.items[i].connected && q.items[i].packet.Type == it.packet.Type) {
			q.bytes -= q.items[i].cost()
			q.items = slices.Delete(q.items, i, i+1)
		} else if q.items[i].connected {
			return
		}
	}
}

// hasRoom reports whether a frame can be added. It needs mu.
func (q *queue) hasRoom(it *item) bool {
	if !q.full {
		q.full = q.bytes+it.cost() > queueLimit
		return !q.full
	}
	// Video can only start again at a keyframe, and once the frames before it are
	// written.
	if q.hasFrames() || it.packet.Type != av.H264 || !it.packet.IsKeyFrame {
		return false
	}
	q.full = false
	it.gap = true
	return true
}

// hasFrames reports whether any frame still waits. It needs mu.
func (q *queue) hasFrames() bool {
	return q.taken > 0 || slices.ContainsFunc(q.items, func(it item) bool { return !it.isSmall() })
}

// take returns all items, and whether these are the last ones.
func (q *queue) take() ([]item, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	items := q.items
	q.items = nil
	q.taken = len(items)
	return items, q.closed
}

// done says that these items were dealt with.
func (q *queue) done(items []item) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.taken = 0
	for i := range items {
		q.bytes -= items[i].cost()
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
