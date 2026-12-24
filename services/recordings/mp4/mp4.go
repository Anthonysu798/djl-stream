// Package mp4 writes video that is encoded already into an MP4 file that can be
// played at any moment while it grows, and turns it into an ordinary one at the
// end.
//
// An ordinary MP4 has one index of all its frames. It can only be written once
// they are all there, so a file that was cut off can't be played. A fragmented
// MP4 has a small index every few seconds instead and survives that, but some
// editors don't open it. So the file is written in fragments, and Finish adds
// the ordinary index behind them. A placeholder at the start of the file then
// becomes the header of one large box around all the fragments, which hides
// their indexes. No video is copied, so this takes no time and no extra space.
//
//	while it grows: ftyp free moov moof mdat moof mdat ...
//	finished:       ftyp mdat(...........................) moov
//
// A file that was cut off is finished the same way, see Repair.
package mp4

import (
	"errors"
	"time"
)

// Video describes the H.264 track.
type Video struct {
	// Config is the decoder configuration, as RTMP and MP4 both store it.
	Config []byte
	Width  int
	Height int
}

// Audio describes the AAC track.
type Audio struct {
	// Config is the decoder configuration.
	Config     []byte
	SampleRate int
	Channels   int
}

// Info is what a file says about itself.
type Info struct {
	Title   string
	Created time.Time
	// Order is higher in a file that was made later, whatever the clock said
	// then. It also marks a file as one of ours, so it is never 0.
	Order uint64
}

// Sample is one encoded frame. Times are in milliseconds for video, and in
// units of the sample rate for audio.
type Sample struct {
	Duration uint32
	// Offset is how much later than its turn the frame is shown.
	Offset   int32
	Keyframe bool
	Data     []byte

	// length stands in for Data when a file is read.
	length uint32
}

func (s *Sample) size() uint32 {
	if s.Data == nil {
		return s.length
	}
	return size32(len(s.Data))
}

// Fragment is a few seconds of video and audio.
type Fragment struct {
	Video []Sample
	Audio []Sample
}

// file is the slice of *os.File that writing needs.
type file interface {
	WriteAt(b []byte, offset int64) (int, error)
	Truncate(size int64) error
	Sync() error
}

const (
	videoTrack = 1
	audioTrack = 2
)

// Writer writes one file. After an error only Finish is allowed.
type Writer struct {
	f     file
	info  Info
	video Video
	audio *Audio

	// end is where the next fragment goes. All before it is complete.
	end      int64
	sequence uint32
	buffer   []byte

	videoTable table
	audioTable table
}

// Create writes the start of a new file. A nil audio means that there is none.
func Create(f file, info Info, video Video, audio *Audio) (*Writer, error) {
	if len(video.Config) == 0 || video.Width <= 0 || video.Height <= 0 {
		return nil, errors.New("the format of the video is not known")
	}
	if audio != nil && (len(audio.Config) == 0 || audio.SampleRate <= 0) {
		return nil, errors.New("the format of the audio is not known")
	}
	if info.Order == 0 {
		return nil, errors.New("the file needs a number")
	}
	w := &Writer{f: f, info: info, video: video, audio: audio}

	var b builder
	b.fileType()
	b.placeholder()
	w.movie(&b, nil)
	if _, err := f.WriteAt(b.b, 0); err != nil {
		return nil, err
	}
	w.end = int64(len(b.b))
	return w, nil
}

// SetAudioDelay sets when the first audio plays, counted from the first video,
// in units of the sample rate. It has to be called before the first audio is
// written.
func (w *Writer) SetAudioDelay(delay uint64) {
	w.audioTable.delay = delay
}

// Size is the size of the complete part of the file.
func (w *Writer) Size() int64 {
	return w.end
}

// Duration is the length of the complete part of the file.
func (w *Writer) Duration() time.Duration {
	return time.Duration(w.milliseconds()) * time.Millisecond //nolint:gosec // G115: not that long
}

// milliseconds is how long the longer of the two tracks plays.
func (w *Writer) milliseconds() uint64 {
	duration := w.videoTable.duration
	if w.audio != nil {
		if end := w.audioShift() + w.toMilliseconds(w.audioTable.duration); w.audioTable.duration > 0 && end > int64(duration) { //nolint:gosec // G115: not that long
			duration = uint64(end) //nolint:gosec // G115: positive
		}
	}
	return duration
}

// audioShift is when the audio starts, seen from the first picture, in
// milliseconds.
func (w *Writer) audioShift() int64 {
	return w.toMilliseconds(w.audioTable.delay) - w.videoTable.firstShown()
}

func (w *Writer) toMilliseconds(audioUnits uint64) int64 {
	return int64(audioUnits * movieTimescale / uint64(w.audio.SampleRate)) //nolint:gosec // G115: not that long
}

// WriteFragment appends a fragment. On an error the file still ends with the
// fragment before it, once Finish was called.
func (w *Writer) WriteFragment(fragment Fragment) error {
	if len(fragment.Video)+len(fragment.Audio) == 0 {
		return nil
	}
	w.sequence++
	b := builder{b: w.buffer[:0]}
	videoAt, audioAt := w.fragment(&b, fragment)
	w.buffer = b.b

	if _, err := w.f.WriteAt(b.b, w.end); err != nil {
		return err
	}
	w.videoTable.add(uint64(w.end)+videoAt, fragment.Video) //nolint:gosec // G115: not negative
	w.audioTable.add(uint64(w.end)+audioAt, fragment.Audio) //nolint:gosec // G115: not negative
	w.end += int64(len(b.b))
	return nil
}

// Finish makes the file an ordinary MP4 with this title. If that fails, the file
// stays a fragmented one, which most players can play.
func (w *Writer) Finish(title string) error {
	w.info.Title = title

	// Whatever a failed write left behind.
	if err := w.f.Truncate(w.end); err != nil {
		return err
	}
	var index builder
	w.movie(&index, w.trackTables())
	if _, err := w.f.WriteAt(index.b, w.end); err != nil {
		return errors.Join(err, w.f.Truncate(w.end))
	}
	// The index has to be there before the header points to it, also when the
	// power fails in between.
	if err := w.f.Sync(); err != nil {
		return err
	}
	var header builder
	header.wrapper(w.end)
	if _, err := w.f.WriteAt(header.b, fileTypeSize); err != nil {
		return err
	}
	return w.f.Sync()
}

func (w *Writer) trackTables() *tables {
	return &tables{video: &w.videoTable, audio: &w.audioTable}
}

// Samples is the number of frames in the file.
func (w *Writer) Samples() int {
	return len(w.videoTable.sizes) + len(w.audioTable.sizes)
}

// IsEmpty reports whether there is no video in the file yet.
func (w *Writer) IsEmpty() bool {
	return len(w.videoTable.sizes) == 0
}
