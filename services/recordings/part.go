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

	// shortestPart is how long a file has to be to be kept, in milliseconds.
	shortestPart = 1000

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
	// picture and sound are the last ones that were placed. How long they last
	// is known once there is another one.
	picture, sound *frame
	// soundAt is where that sound begins, in units of its rate.
	soundAt int64
	// early is sound that waits until the pictures are aligned.
	early []*frame

	// broken is set after a gap. The next keyframe follows right on what is
	// there already.
	broken bool
	// lift is how much later everything is, to make up for pictures that are
	// shown before their turn.
	lift int64
	// soundFrom leaves out sound from before the first picture. It is 0 once
	// there was some.
	soundFrom int64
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
	if p.picture != nil {
		end = p.picture.at + p.video.length
	}
	if p.sound != nil {
		end = max(end, (p.soundAt+frameSamples)*1000/p.rate)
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

// settle places everything that still waits.
func (p *part) settle() {
	if !p.video.isAligned && len(p.video.waiting) > 0 {
		p.alignVideo(len(p.video.waiting) - 1)
	}
	if p.video.isAligned {
		p.placeVideo(p.video.giveUp())
		if !p.audio.isAligned && len(p.audio.waiting) > 0 {
			p.alignAudio(len(p.audio.waiting) - 1)
		}
	}
	if p.audio.isAligned {
		p.placeAudio(p.audio.giveUp())
	}
	p.dropWaiting()
	p.video.isAligned, p.audio.isAligned = false, false
}

func (p *part) dropWaiting() {
	p.video.waiting, p.audio.waiting, p.early = nil, nil, nil
}

// add puts a packet into the file. After errClockBroke the file has to end.
func (p *part) add(packet av.Packet, arrived time.Time) error {
	f := &frame{
		Sample:  mp4.Sample{Data: packet.Data, Keyframe: packet.IsKeyFrame},
		label:   uint32(packet.Time.Milliseconds()), //nolint:gosec // G115: comes from 32 bits
		arrived: arrived,
	}
	var err error
	if packet.Type == av.H264 {
		if f.later = packet.CTime.Milliseconds(); f.later > mostShift || f.later < -mostShift {
			f.later = 0
		}
		err = p.addVideo(f)
	} else if p.rate > 0 && !p.broken {
		err = p.addAudio(f)
	}
	if errors.Is(err, errClockBroke) {
		// What waits can belong to the new clock already.
		p.dropWaiting()
	}
	if err != nil {
		return err
	}
	return p.failed
}

func (p *part) addVideo(f *frame) error {
	if p.broken && !f.Keyframe {
		return nil
	}
	p.broken = false
	if p.video.isAligned {
		frames, err := p.video.take(f)
		p.placeVideo(frames)
		return err
	}
	p.video.waiting = append(p.video.waiting, f)
	if reference := p.video.reference(); reference >= 0 {
		p.alignVideo(reference)
		return p.addEarly()
	}
	return nil
}

func (p *part) addAudio(f *frame) error {
	switch {
	case p.audio.isAligned:
		frames, err := p.audio.take(f)
		p.placeAudio(frames)
		return err
	case !p.video.isAligned:
		p.early = append(p.early, f)
		if f.since(p.video.waiting[0]) < lastingTime {
			return nil
		}
		// There is no second picture for now.
		p.alignVideo(len(p.video.waiting) - 1)
		return p.addEarly()
	}
	p.audio.waiting = append(p.audio.waiting, f)
	if reference := p.audio.reference(); reference >= 0 {
		p.alignAudio(reference)
	}
	return nil
}

// addEarly adds the sound that arrived before the pictures were aligned.
func (p *part) addEarly() error {
	early := p.early
	p.early = nil
	for _, f := range early {
		if err := p.addAudio(f); err != nil {
			return err
		}
	}
	return nil
}

// alignVideo begins with the pictures, or goes on with them after a gap. Those
// before the reference have wrong labels and go right before it.
func (p *part) alignVideo(reference int) {
	t := &p.video
	frames, from := t.waiting, p.end()
	t.waiting = nil
	if p.picture == nil {
		// Nothing can be shown before the file begins.
		p.lift = max(0, -frames[0].later)
		p.soundFrom = frames[0].later + p.lift
	} else {
		// Frames are not always shown in the order in which they arrive. The
		// last ones have to be over before this one is shown.
		from = max(from, p.lastShown+t.length-frames[0].later-p.lift)
		p.soundFrom = from
	}
	spread(frames, from-t.length, t.length)
	p.alignTrack(t, frames, reference)
	p.placeVideo(frames)
}

// alignAudio is alignVideo for the sound. The pictures say where it goes.
func (p *part) alignAudio(reference int) {
	t := &p.audio
	frames := t.waiting
	t.waiting = nil
	at := p.video.expect(frames[reference]) + p.lift
	spread(frames, at-int64(reference+1)*t.length, t.length)
	p.alignTrack(t, frames, reference)
	p.placeAudio(frames)
}

// alignTrack aligns a track with a frame that has its place, and puts the ones
// after that where their labels are.
func (p *part) alignTrack(t *track, frames []*frame, reference int) {
	t.align(frames[reference].label, frames[reference].at)
	for _, f := range frames[reference+1:] {
		f.at = max(t.read(f.label), frames[reference].at)
		t.align(f.label, t.read(f.label))
	}
}

func (p *part) placeVideo(frames []*frame) {
	for _, f := range frames {
		p.video.last = f
		shown := f.at + f.later + p.lift
		if last := p.picture; last != nil {
			f.at = max(f.at, last.at+1)
			length := f.at - last.at
			if length <= longFrame {
				p.video.length = length
			}
			p.writePicture(length)
		}
		// Moving a picture doesn't change when it is shown.
		f.Offset = toInt32(shown - f.at)
		p.lastShown = max(p.lastShown, shown)
		p.picture = f
		p.flushIfDue(f.Keyframe)
	}
}

func (p *part) placeAudio(frames []*frame) {
	for _, f := range frames {
		p.audio.last = f
		if f.at < p.soundFrom {
			continue
		}
		p.soundFrom = 0
		units := f.at * p.rate / 1000
		if p.sound == nil {
			p.writer.SetAudioDelay(uint64(units)) //nolint:gosec // G115: not negative
			p.soundAt = units
		} else {
			length := audioLength(units-p.soundAt, p.rate)
			p.writeSound(length)
			p.soundAt += length
		}
		p.sound = f
		p.flushIfDue(false)
	}
}

func (p *part) writePicture(length int64) {
	p.picture.Duration = toUint32(length)
	p.fragment.Video = append(p.fragment.Video, p.picture.Sample)
	p.fragmentBytes += len(p.picture.Data)
}

func (p *part) writeSound(length int64) {
	p.sound.Duration = toUint32(length)
	p.fragment.Audio = append(p.fragment.Audio, p.sound.Sample)
	p.fragmentBytes += len(p.sound.Data)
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

// flushIfDue ends the fragment once it is long enough. An error stays in failed.
func (p *part) flushIfDue(atKeyframe bool) {
	length := p.end() - p.fragmentFrom
	if len(p.fragment.Video)+len(p.fragment.Audio) >= mostSamples || length >= longFragment ||
		p.fragmentBytes >= largeFragment || (atKeyframe && length >= shortFragment) {
		_ = p.flush()
	}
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

// finish writes what is left and closes the file. A file shorter than a second is
// deleted, and errEmpty returned. The file can be used after any other error.
func (p *part) finish(title string) error {
	defer p.file.Close()

	p.settle()
	length := p.end()
	if p.picture != nil {
		p.writePicture(p.video.length)
	}
	if p.sound != nil {
		p.writeSound(frameSamples)
	}
	_ = p.flush()
	if p.writer.IsEmpty() || length < shortestPart {
		// Windows doesn't delete a file that is open.
		_ = p.file.Close()
		return errors.Join(errEmpty, p.failed, os.Remove(p.file.Name()))
	}
	return errors.Join(p.failed, p.writer.Finish(title))
}

// errEmpty is returned for a recording that ended before there was enough of it.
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
