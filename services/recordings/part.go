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

	// overlap is how much earlier than its turn a sound can be, in
	// milliseconds. More would have to be squeezed in.
	overlap = 30

	// frameSamples is how much sound one AAC frame has.
	frameSamples = 1024

	// usualFrame is the length of a picture when there is no other to compare
	// it with, in milliseconds.
	usualFrame = 33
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

	clocks clocks

	// broken is set after a gap. The next keyframe follows right on what is
	// there already.
	broken bool
	// audioFrom leaves out sound from before the first picture.
	audioFrom int64

	// The length of a frame is only known once the next one is there.
	video, audio     *mp4.Sample
	videoAt, audioAt int64
	// videoLength is how long a picture usually lasts.
	videoLength int64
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
	p := &part{name: name, file: file, writer: writer, format: format, broken: true, videoLength: usualFrame}
	if audio != nil {
		p.rate = int64(audio.SampleRate)
	}
	return p, nil
}

// end is when all that has arrived has been played.
func (p *part) end() int64 {
	var end int64
	if p.video != nil {
		end = p.videoAt + p.videoLength
	}
	if p.audio != nil {
		end = max(end, (p.audioAt+frameSamples)*1000/p.rate)
	}
	return end
}

// interrupt makes what comes next follow without a pause, from its first
// keyframe on.
func (p *part) interrupt() error {
	p.broken = true
	return p.flush()
}

func (p *part) addVideo(packet av.Packet) error {
	if p.broken && !packet.IsKeyFrame {
		return nil
	}
	sent := packet.Time.Milliseconds()
	later := packet.CTime.Milliseconds()
	if distance(later, 0) > jump {
		later = 0
	}

	var at, shown int64
	if p.broken {
		later = p.restart(sent, later)
		at = p.clocks.video.last
		shown = at
	} else {
		later += p.clocks.lift
		at, shown = p.clocks.placeVideo(sent, p.videoLength)
	}

	if p.video != nil {
		length := at - p.videoAt
		if length <= near {
			p.videoLength = length
		}
		p.endVideo(length)
		if err := p.flushIfDue(packet.IsKeyFrame); err != nil {
			return err
		}
	}
	// Moving a frame that came too early must not change when it is shown.
	shown += later
	p.lastShown = max(p.lastShown, shown)
	p.videoAt = at
	p.video = &mp4.Sample{
		Offset:   toInt32(shown - at),
		Keyframe: packet.IsKeyFrame,
		Data:     packet.Data,
	}
	return nil
}

// restart places the first picture, or the first one after a gap. It returns how
// much later than its turn it is shown.
func (p *part) restart(sent, later int64) int64 {
	p.broken = false
	from := p.end()
	if p.video == nil {
		// Nothing can be shown before the file begins.
		p.clocks.lift = max(0, -later)
		later += p.clocks.lift
		p.audioFrom = later
	} else {
		later += p.clocks.lift
		// Frames are not always shown in the order in which they arrive. The
		// last ones have to be over before this one is shown.
		from = max(from, p.lastShown+p.videoLength-later)
		p.audioFrom = from
	}
	p.clocks.start(sent, from)
	return later
}

func (p *part) endVideo(length int64) {
	p.video.Duration = toUint32(length)
	p.fragment.Video = append(p.fragment.Video, *p.video)
	p.fragmentBytes += len(p.video.Data)
}

func (p *part) addAudio(packet av.Packet) error {
	if p.broken || p.rate == 0 {
		return nil
	}
	at := p.clocks.placeAudio(packet.Time.Milliseconds())
	if at < p.audioFrom || (p.audio != nil && at < p.audioAt*1000/p.rate-overlap) {
		return nil
	}
	sample := &mp4.Sample{Data: packet.Data}
	units := at * p.rate / 1000
	if p.audio == nil {
		p.writer.SetAudioDelay(uint64(units)) //nolint:gosec // G115: not negative
		p.audioAt = units
		p.audio = sample
		return nil
	}
	length := audioLength(units-p.audioAt, p.rate)
	p.endAudio(length)
	p.audioAt += length
	p.audio = sample
	return p.flushIfDue(false)
}

func (p *part) endAudio(length int64) {
	p.audio.Duration = toUint32(length)
	p.fragment.Audio = append(p.fragment.Audio, *p.audio)
	p.fragmentBytes += len(p.audio.Data)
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

	if p.video != nil {
		p.endVideo(p.videoLength)
		if p.audio != nil {
			p.endAudio(frameSamples)
		}
		p.video, p.audio = nil, nil
		_ = p.flush()
	}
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
