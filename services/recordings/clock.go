package recordings

import (
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/services/recordings/mp4"
)

// The broadcasting software labels every packet with a time, and the labels alone
// say where a packet goes in the file. So picture and sound stay together, and a
// pause is a pause, whatever the other track does meanwhile. A single wrong label
// is found by comparing it with the ones before and after it. When the clock
// itself breaks, the labels say nothing anymore, and the file ends.
const (
	// squeeze is how far back a clock can step, in milliseconds, without ending
	// the file. The packets are put closer together until it has caught up.
	squeeze = 100

	// unconfirmed is how much further than the time that really passed a label
	// can jump, in milliseconds. A slow network delivers packets late, but not
	// that late: before that, the connection counts as lost.
	unconfirmed = 15_000

	// oneClock is how far the first labels of picture and sound can be from each
	// other, in milliseconds, if they come from one clock.
	oneClock = 10_000
)

// errClockBroke ends a file.
var errClockBroke = errors.New("the clock of the broadcasting software was set anew")

// frame is a packet on its way into the file. Times are in milliseconds.
type frame struct {
	mp4.Sample
	// at is where its label puts it.
	at      int64
	later   int64 // How much later than its turn it is shown.
	arrived time.Time
}

// track reads the labels of the pictures, or of the sound.
type track struct {
	// The last label, and where it is in the file.
	label     uint32
	at        int64
	isAligned bool

	// placed is the last frame whose place is certain. next waits for the one
	// after it.
	placed, next *frame
	// length is how long a frame usually lasts.
	length int64
}

// align sets where in the file a label is.
func (t *track) align(label uint32, at int64) {
	t.label, t.at, t.isAligned = label, at, true
}

// read returns where in the file a label is. Labels start again at zero after 49
// days, which the difference to the last one doesn't notice.
func (t *track) read(label uint32) int64 {
	return t.at + int64(int32(label-t.label)) //nolint:gosec // G115: meant to wrap
}

// follow aligns the sound with the pictures. Usually one clock labels both. If the
// first labels are too far apart for that, all there is to go by is that they
// arrive together: picture is one that is where it belongs.
func (t *track) follow(video *track, picture *frame, label uint32, arrived time.Time) {
	at := video.read(label)
	expected := picture.at + arrived.Sub(picture.arrived).Milliseconds()
	if at-expected > oneClock || expected-at > oneClock {
		at = expected
	}
	t.align(label, at)
}

// ahead returns how much further the label of a frame has moved than the time that
// passed since the last frame with a certain place.
func (t *track) ahead(f *frame) int64 {
	return f.at - t.placed.at - f.arrived.Sub(t.placed.arrived).Milliseconds()
}

// confirm decides where the frame that waits goes, now that there is one after it.
func (t *track) confirm(after *frame) error {
	next := t.next
	if t.placed == nil {
		if next.at > after.at {
			next.at = max(0, after.at-t.length)
		}
		return nil
	}
	last := t.placed.at
	isBack := next.at < last
	isJump := t.ahead(next) > unconfirmed

	switch {
	case isBack && after.at < last:
		// Both say so. It is the clock.
		if max(next.at, after.at) < last-squeeze {
			return errClockBroke
		}
		next.at = last
	case isJump && after.at >= next.at:
		return errClockBroke
	case isBack || isJump || (next.at > after.at && after.at >= last && t.isCloser(after)):
		// The one after it goes on as before, so this label was wrong.
		next.at = last + min(t.length, max(0, after.at-last))
	}
	return nil
}

// isCloser reports whether the frame after the one that waits agrees better with
// the time that passed.
func (t *track) isCloser(after *frame) bool {
	waits, comes := t.ahead(t.next), t.ahead(after)
	return max(comes, -comes) < max(waits, -waits)
}

// settle is confirm for the last frame before a gap or the end. Without one after
// it, its label has to agree with the time that passed.
func (t *track) settle() {
	if t.placed != nil && (t.next.at < t.placed.at || t.ahead(t.next) > longFrame) {
		t.next.at = t.placed.at + t.length
	}
}
