package recordings

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/Anthonysu798/djl-stream/services/recordings/mp4"
)

// The broadcasting software labels every packet with a time, and the labels alone
// say where a packet goes in the file. So picture and sound stay together, and a
// pause is a pause, whatever the other track does meanwhile. A packet whose label
// doesn't fit waits until the next ones show what it was: either they go on as
// before, or the step lasts. When the clock itself broke, the labels say nothing
// anymore, and the file ends.
//
// All of these are in milliseconds.
const (
	// jitter is how much a label can be off without meaning anything.
	jitter = 100

	// longestSqueeze is how far back a clock can step without ending the file.
	// The packets are put closer together until it has caught up.
	longestSqueeze = 1000

	// longestLead is how much further than the time that really passed the
	// clock can jump. A slow network delivers packets late, but not that late:
	// before that, the connection counts as lost.
	longestLead = 15_000

	// oneClock is how far the first labels of picture and sound can be from each
	// other if they come from one clock. An offset of some seconds may be meant,
	// to make up for a delay in the studio, so the file has it as well.
	oneClock = 10_000

	// lastingPackets and lastingTime are when a step counts as one that lasts.
	lastingPackets = 5
	lastingTime    = 500
)

// errClockBroke ends a file.
var errClockBroke = errors.New("the clock of the broadcasting software was set anew")

// frame is a packet on its way into the file.
type frame struct {
	mp4.Sample
	label   uint32
	at      int64 // Where it goes, in milliseconds.
	later   int64 // How much later than its turn it is shown.
	arrived time.Time
}

func (f *frame) since(earlier *frame) int64 {
	return f.arrived.Sub(earlier.arrived).Milliseconds()
}

// track reads the labels of the pictures, or of the sound.
type track struct {
	// The last label, and where it is in the file.
	label     uint32
	at        int64
	isAligned bool

	// last is the last frame whose place is certain, and waiting are the ones
	// after it that don't fit. Before the track is aligned, all of them wait.
	last    *frame
	waiting []*frame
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

// expect returns where in the file a sound is that has this label. Usually one
// clock labels both tracks. If they are too far apart for that, all there is to go
// by is that they arrive together.
func (t *track) expect(sound *frame) int64 {
	at := t.read(sound.label)
	if arrived := t.last.at + sound.since(t.last); at-arrived > oneClock || arrived-at > oneClock {
		return arrived
	}
	return at
}

// reference returns which of the first frames to align the track with, or -1 if
// that needs another one. No label is believed until the next one goes on from it.
func (t *track) reference() int {
	n := len(t.waiting)
	if n < 2 {
		return -1
	}
	step := func(i int) int64 { return int64(int32(t.waiting[i].label - t.waiting[i-1].label)) } //nolint:gosec // G115: meant to wrap
	if s := step(n - 1); s >= -jitter && s-t.waiting[n-1].since(t.waiting[n-2]) <= jitter {
		return n - 2
	}
	if n < lastingPackets {
		return -1
	}
	// They don't arrive when they should. What is left is that the latest ones
	// go on from each other.
	first := n - 1
	for first > 0 && step(first) >= 0 {
		first--
	}
	return first
}

// take reads the label of a frame. It returns the frames whose places are certain
// now, which are valid until the next call.
func (t *track) take(f *frame) ([]*frame, error) {
	t.align(f.label, t.read(f.label))
	f.at = t.at
	ahead := f.at - t.last.at - f.since(t.last)
	t.waiting = append(t.waiting, f)
	all := t.waiting

	switch isBack := f.at < t.last.at-jitter; {
	case !isBack && ahead <= jitter:
		// It goes on as before. The ones that waited go in between.
		f.at = max(f.at, t.last.at)
		if !isInOrder(t.last.at, all) {
			spread(all[:len(all)-1], t.last.at, min(t.length, (f.at-t.last.at)/int64(len(all))))
		}
	case len(all) < lastingPackets && f.since(all[0]) < lastingTime:
		return nil, nil
	case t.last.at+int64(len(all))*t.length-f.at > longestSqueeze || ahead > longestLead:
		return nil, errClockBroke
	default:
		// The labels are right, but none can be before the last one.
		for i := len(all) - 2; i >= 0; i-- {
			all[i].at = min(all[i].at, all[i+1].at)
		}
		for i := range all {
			all[i].at = max(all[i].at, t.last.at)
		}
	}
	t.waiting = all[:0]
	return all, nil
}

// giveUp returns the frames that still wait, right after the last one.
func (t *track) giveUp() []*frame {
	all := t.waiting
	t.waiting = nil
	spread(all, t.last.at, t.length)
	return all
}

func isInOrder(from int64, frames []*frame) bool {
	return frames[0].at >= from && slices.IsSortedFunc(frames, func(a, b *frame) int { return cmp.Compare(a.at, b.at) })
}

func spread(frames []*frame, from, length int64) {
	for i, f := range frames {
		f.at = from + int64(i+1)*length
	}
}
