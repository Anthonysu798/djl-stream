package recordings

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/nareix/joy5/av"
	"github.com/nareix/joy5/codec/aac"
	"github.com/nareix/joy5/codec/h264"

	"github.com/Anthonysu798/djl-stream/services/recordings/mp4"
)

const (
	// A fragment ends at the first keyframe after shortFragment, and at the
	// latest after longFragment or largeFragment. It is what a crash can cost.
	shortFragment = 1000
	longFragment  = 4000
	largeFragment = 8 << 20

	// mostSamples is how many frames a fragment has at most, and longestPart
	// how many a file has. That is more than ten hours of video, and bounds the
	// memory for its index.
	mostSamples = 10_000
	longestPart = 4_000_000

	// frameSamples is how much sound one AAC frame has.
	frameSamples = 1024

	// usualFrame is the length of a picture when there is no other to compare
	// it with, in milliseconds.
	usualFrame = 33
	// audioFrame is about how long an AAC frame lasts, in milliseconds.
	audioFrame = 21
	// longFrame is where a pause begins, in milliseconds.
	longFrame = 1000

	// mostShift is how much earlier or later than its turn a picture can be
	// shown, in milliseconds. More is a mistake.
	mostShift = 10_000
)

// format is what comes in, as described by the broadcasting software. A nil
// audio means that there is no sound.
type format struct {
	video, audio []byte
}

func (f format) equal(other format) bool {
	return bytes.Equal(f.video, other.video) && bytes.Equal(f.audio, other.audio)
}

// tracks reads the size of the picture and the rate of the sound.
func (f format) tracks() (mp4.Video, *mp4.Audio, error) {
	codec, err := h264.FromDecoderConfig(f.video)
	if err != nil {
		return mp4.Video{}, nil, fmt.Errorf("unable to read the video format: %w", err)
	}
	video := mp4.Video{Config: f.video, Width: codec.W, Height: codec.H}
	if f.audio == nil {
		return video, nil, nil
	}

	config, err := aac.ParseMPEG4AudioConfigBytes(f.audio)
	if err != nil {
		return mp4.Video{}, nil, fmt.Errorf("unable to read the audio format: %w", err)
	}
	channels := config.ChannelLayout.Count()
	if channels == 0 {
		channels = 2
	}
	return video, &mp4.Audio{Config: f.audio, SampleRate: config.SampleRate, Channels: channels}, nil
}

// part is one file. Times are in milliseconds from its start, except for the
// audio, which counts in units of its sample rate.
type part struct {
	name   string
	file   *os.File
	writer *mp4.Writer
	format format
	rate   int64

	video, audio track
	// audioAt is where the last placed sound begins, in units of its rate.
	audioAt int64

	// broken is set after a gap. The next keyframe follows right on what is
	// there already.
	broken bool
	// restarted is when that keyframe arrived.
	restarted time.Time
	// lift is how much later everything is, to make up for pictures that are
	// shown before their turn.
	lift int64
	// audioFrom leaves out sound from before the first picture.
	audioFrom int64
	// lastShown is when the latest picture is shown.
	lastShown int64

	fragment      mp4.Fragment
	fragmentBytes int
	fragmentFrom  int64

	// failed is set once something could not be written. The tracks would no
	// longer match if more was added.
	failed error
}

func newPart(name string, file *os.File, format format, info mp4.Info) (*part, error) {
	video, audio, err := format.tracks()
	if err != nil {
		return nil, err
	}
	writer, err := mp4.Create(file, info, video, audio)
	if err != nil {
		return nil, err
	}
	p := &part{name: name, file: file, writer: writer, format: format, broken: true}
	p.video.length, p.audio.length = usualFrame, audioFrame
	if audio != nil {
		p.rate = int64(audio.SampleRate)
	}
	return p, nil
}

// end is when all that has a certain place has been played.
func (p *part) end() int64 {
	var end int64
	if p.video.placed != nil {
		end = p.video.placed.at + p.video.length
	}
	if p.audio.placed != nil {
		end = max(end, (p.audioAt+frameSamples)*1000/p.rate)
	}
	return end
}

// interrupt makes what comes next follow without a pause, from its first
// keyframe on.
func (p *part) interrupt() error {
	p.settle()
	p.broken = true
	return p.flush()
}

// settle places the frames that still wait for another one.
func (p *part) settle() {
	for _, t := range []*track{&p.video, &p.audio} {
		if t.next == nil {
			continue
		}
		t.settle()
		_ = p.place(t) // An error stays, and comes up with the next flush.
	}
}

// add puts a packet into the file. After errClockBroke the file has to end.
func (p *part) add(packet av.Packet, arrived time.Time) error {
	label := uint32(packet.Time.Milliseconds()) //nolint:gosec // G115: comes from 32 bits
	f := &frame{Sample: mp4.Sample{Data: packet.Data, Keyframe: packet.IsKeyFrame}, arrived: arrived}

	if packet.Type == av.H264 {
		if p.broken && !packet.IsKeyFrame {
			return nil
		}
		f.later = packet.CTime.Milliseconds()
		if f.later > mostShift || f.later < -mostShift {
			f.later = 0
		}
		if p.broken {
			p.restart(label, f.later, arrived)
		}
		f.later += p.lift
		return p.push(&p.video, f, label)
	}

	if p.broken || p.rate == 0 {
		return nil
	}
	if !p.audio.isAligned {
		picture := p.video.placed
		if picture == nil || picture.arrived.Before(p.restarted) {
			picture = p.video.next
		}
		p.audio.follow(&p.video, picture, label, arrived)
		p.audio.at += p.lift
	}
	// None waits until the first one that is late enough.
	if at := p.audio.read(label); p.audio.next == nil && at < p.audioFrom {
		p.audio.align(label, at)
		return nil
	}
	return p.push(&p.audio, f, label)
}

func (p *part) push(t *track, f *frame, label uint32) error {
	f.at = t.read(label)
	t.align(label, f.at)
	if t.next != nil {
		if err := t.confirm(f); err != nil {
			// What waits can belong to the new clock already.
			p.video.next, p.audio.next = nil, nil
			return err
		}
		if err := p.place(t); err != nil {
			return err
		}
	}
	t.next = f
	return nil
}

// restart aligns the first picture, or the first one after a gap.
func (p *part) restart(label uint32, later int64, arrived time.Time) {
	p.broken = false
	from := p.end()
	if p.video.placed == nil {
		// Nothing can be shown before the file begins.
		p.lift = max(0, -later)
		p.audioFrom = later + p.lift
	} else {
		// Frames are not always shown in the order in which they arrive. The
		// last ones have to be over before this one is shown.
		from = max(from, p.lastShown+p.video.length-later-p.lift)
		p.audioFrom = from
	}
	p.restarted = arrived
	p.video.align(label, from)
	p.audio.isAligned = false
}

// place moves the frame that waits to its place. Now it is known how long the one
// before it lasts, which goes into the file.
func (p *part) place(t *track) error {
	f, last := t.next, t.placed
	t.next = nil
	if t == &p.audio {
		p.placeAudio(f)
		return p.flushIfDue(false)
	}

	shown := f.at + f.later
	if last != nil {
		f.at = max(f.at, last.at+1)
		length := f.at - last.at
		if length <= longFrame {
			t.length = length
		}
		p.write(last, length)
	}
	// Moving a picture doesn't change when it is shown.
	f.Offset = toInt32(shown - f.at)
	p.lastShown = max(p.lastShown, shown)
	t.placed = f
	return p.flushIfDue(f.Keyframe)
}

func (p *part) placeAudio(f *frame) {
	units := f.at * p.rate / 1000
	if last := p.audio.placed; last != nil {
		length := audioLength(units-p.audioAt, p.rate)
		p.audioAt += length
		p.write(last, length)
	} else {
		p.writer.SetAudioDelay(uint64(units)) //nolint:gosec // G115: not negative
		p.audioAt = units
	}
	p.audio.placed = f
}

// write adds a frame to the fragment.
func (p *part) write(f *frame, length int64) {
	f.Duration = toUint32(length)
	if f == p.video.placed {
		p.fragment.Video = append(p.fragment.Video, f.Sample)
	} else {
		p.fragment.Audio = append(p.fragment.Audio, f.Sample)
	}
	p.fragmentBytes += len(f.Data)
}

// audioLength returns how long a frame of sound lasts when the next one arrives
// after this many units. Every frame has the same amount of sound, and the times
// are only exact to a millisecond, so small differences mean nothing. If they add
// up, the clocks differ and the sound follows slowly. A large one is a gap.
func audioLength(arrived, rate int64) int64 {
	const step = 16
	difference := arrived - frameSamples
	switch {
	case difference > rate/20 || difference < -rate/20:
		return max(1, arrived)
	case difference > rate/500:
		return frameSamples + step
	case difference < -rate/500:
		return frameSamples - step
	default:
		return frameSamples
	}
}

func (p *part) flushIfDue(atKeyframe bool) error {
	length := p.end() - p.fragmentFrom
	if len(p.fragment.Video)+len(p.fragment.Audio) >= mostSamples {
		return p.flush()
	}
	if length >= longFragment || p.fragmentBytes >= largeFragment || (atKeyframe && length >= shortFragment) {
		return p.flush()
	}
	return nil
}

// isLong reports whether the file should not get much longer.
func (p *part) isLong() bool {
	return p.writer.Samples() >= longestPart
}

// flush writes all frames whose length is known.
func (p *part) flush() error {
	if p.failed != nil {
		return p.failed
	}
	p.failed = p.writer.WriteFragment(p.fragment)
	p.fragment.Video = p.fragment.Video[:0]
	p.fragment.Audio = p.fragment.Audio[:0]
	p.fragmentBytes = 0
	p.fragmentFrom = p.end()
	return p.failed
}

// finish writes what is left and closes the file. A file without any video is
// deleted, and errEmpty returned. The file can be used after any other error.
func (p *part) finish(title string) error {
	defer p.file.Close()

	p.settle()
	if p.video.placed != nil {
		p.write(p.video.placed, p.video.length)
	}
	if p.audio.placed != nil {
		p.write(p.audio.placed, frameSamples)
	}
	_ = p.flush()
	if p.writer.IsEmpty() {
		return errors.Join(errEmpty, p.failed, os.Remove(p.file.Name()))
	}
	return errors.Join(p.failed, p.writer.Finish(title))
}

// errEmpty is returned for a recording that ended before it had any video.
var errEmpty = errors.New("nothing was recorded")

func toInt32(v int64) int32 {
	return int32(min(max(v, math.MinInt32), math.MaxInt32)) //nolint:gosec // G115: limited right here
}

func toUint32(v int64) uint32 {
	return uint32(min(max(v, 0), math.MaxUint32)) //nolint:gosec // G115: limited right here
}

// recordedLength is the length of the complete part of the file.
func (p *part) recordedLength() time.Duration {
	return p.writer.Duration()
}
