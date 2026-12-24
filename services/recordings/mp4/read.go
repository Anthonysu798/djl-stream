package mp4

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"
)

// ErrNoVideo is returned for a file that was cut off before there was any video
// in it.
var ErrNoVideo = errors.New("there is no video in the file")

// ErrNotOurs is returned for a file that this package has not written, or that
// ends before that can be seen.
var ErrNotOurs = errors.New("the file is not a recording of this server")

var errDamaged = errors.New("the file is damaged")

const (
	// maxIndexSize is more than the start of a file or the index of a fragment
	// takes.
	maxIndexSize = 4 << 20

	// indexStartSize is as much of the index of a finished file as it takes to
	// read its length and title.
	indexStartSize = 16 << 10
)

// Details is what the list of recordings shows about a file.
type Details struct {
	Info
	Duration time.Duration
	// Finished is false for a file that still consists of fragments.
	Finished bool
}

// box is a box that was read into memory.
type box struct {
	name    string
	content []byte
}

// header is where a box in a file is.
type header struct {
	name string
	// content is where the content starts, and end is where the box ends.
	content, end int64
}

func readHeader(f io.ReaderAt, offset int64) (header, error) {
	var b [placeholderSize]byte
	if _, err := f.ReadAt(b[:boxHeaderSize], offset); err != nil {
		return header{}, err
	}
	h := header{name: string(b[4:8]), content: offset + boxHeaderSize}
	size := uint64(binary.BigEndian.Uint32(b[:]))
	if size == 1 {
		if _, err := f.ReadAt(b[boxHeaderSize:], offset+boxHeaderSize); err != nil {
			return header{}, err
		}
		size = binary.BigEndian.Uint64(b[boxHeaderSize:])
		h.content = offset + placeholderSize
	}
	const largest = 1 << 60
	if size > largest || int64(size) < h.content-offset {
		return header{}, errDamaged
	}
	h.end = offset + int64(size)
	return h, nil
}

// readContent reads the content of a box, or the first limit bytes of it.
func readContent(f io.ReaderAt, h header, limit int64) ([]byte, error) {
	content := make([]byte, min(h.end-h.content, limit))
	if _, err := f.ReadAt(content, h.content); err != nil {
		return nil, err
	}
	return content, nil
}

// children splits the content of a box into the boxes in it. It leaves out one
// that was cut off.
func children(content []byte) []box {
	var boxes []box
	for len(content) >= boxHeaderSize {
		size := int64(binary.BigEndian.Uint32(content))
		if size < boxHeaderSize || size > int64(len(content)) {
			break
		}
		boxes = append(boxes, box{name: string(content[4:8]), content: content[boxHeaderSize:size]})
		content = content[size:]
	}
	return boxes
}

// find follows names down the tree and returns the content of the first match.
func find(content []byte, names ...string) ([]byte, bool) {
	for _, name := range names {
		found := false
		for _, child := range children(content) {
			if child.name == name {
				content, found = child.content, true
				break
			}
		}
		if !found {
			return nil, false
		}
	}
	return content, true
}

// after returns b without the first n bytes, which are fields and not boxes.
func after(b []byte, n int) []byte {
	return b[min(n, len(b)):]
}

// ReadDetails reads what a file says about itself.
func ReadDetails(f io.ReaderAt) (Details, error) {
	first, err := readHeader(f, 0)
	if err != nil || first.name != boxFileType {
		return Details{}, errDamaged
	}
	second, err := readHeader(f, first.end)
	if err != nil || (second.name != boxMedia && second.name != boxPlaceholder) {
		return Details{}, errDamaged
	}
	movie, err := readHeader(f, second.end)
	if err != nil || movie.name != boxMovie {
		return Details{}, errDamaged
	}
	content, err := readContent(f, movie, indexStartSize)
	if err != nil {
		return Details{}, err
	}
	info, duration, err := readInfo(content)
	return Details{Info: info, Duration: duration, Finished: second.name == boxMedia}, err
}

func readInfo(movie []byte) (Info, time.Duration, error) {
	const (
		createdAt  = 4
		durationAt = createdAt + 8 + 8 + 4
	)
	fields, ok := find(movie, "mvhd")
	if !ok || len(fields) < durationAt+8 {
		return Info{}, 0, errDamaged
	}
	created := int64(binary.BigEndian.Uint64(fields[createdAt:])) - epochOffset                            //nolint:gosec // G115: a date
	duration := time.Duration(binary.BigEndian.Uint64(fields[durationAt:])) * time.Second / movieTimescale //nolint:gosec // G115: not that long

	info := Info{Created: time.Unix(created, 0)}
	if mark, ok := find(movie, "udta", boxMark); ok && len(mark) == 12 {
		info.Order = binary.BigEndian.Uint64(mark[4:])
	}
	if meta, ok := find(movie, "udta", "meta"); ok {
		if data, ok := find(after(meta, 4), "ilst", "\xa9nam", "data"); ok {
			info.Title = string(after(data, 8))
		}
	}
	return info, duration, nil
}

// readFormats reads which tracks the start of a file announces.
func readFormats(movie []byte) (Video, *Audio, error) {
	var video Video
	var audio *Audio
	for _, track := range children(movie) {
		if track.name != "trak" {
			continue
		}
		formats, ok := find(track.content, "mdia", "minf", "stbl", "stsd")
		if !ok {
			return video, nil, errDamaged
		}
		formats = after(formats, 8)
		if format, ok := find(formats, "avc1"); ok && len(format) > 78 {
			config, _ := find(format[78:], "avcC")
			video = Video{
				Config: config,
				Width:  int(binary.BigEndian.Uint16(format[24:])),
				Height: int(binary.BigEndian.Uint16(format[26:])),
			}
		}
		if format, ok := find(formats, "mp4a"); ok && len(format) > 28 {
			var err error
			if audio, err = readAudioFormat(track.content, format); err != nil {
				return video, nil, err
			}
		}
	}
	return video, audio, nil
}

func readAudioFormat(track, format []byte) (*Audio, error) {
	const rateAt = 4 + 8 + 8
	mediaHeader, ok := find(track, "mdia", "mdhd")
	descriptor, ok2 := find(format[28:], "esds")
	if !ok || !ok2 || len(mediaHeader) < rateAt+4 {
		return nil, errDamaged
	}
	config, err := readAudioConfig(after(descriptor, 4))
	return &Audio{
		Config:     config,
		SampleRate: int(binary.BigEndian.Uint32(mediaHeader[rateAt:])),
		Channels:   int(binary.BigEndian.Uint16(format[16:])),
	}, err
}

// readAudioConfig is the reverse of audioDescriptor.
func readAudioConfig(b []byte) ([]byte, error) {
	const (
		descriptorSize = 5
		configAt       = descriptorSize + 3 + descriptorSize + 13 + descriptorSize
	)
	if len(b) < configAt {
		return nil, errDamaged
	}
	length := int(b[configAt-2]&0x7f)<<7 | int(b[configAt-1]&0x7f)
	if len(b) < configAt+length {
		return nil, errDamaged
	}
	return b[configAt : configAt+length], nil
}

// repairFile is what Repair needs of *os.File.
type repairFile interface {
	file
	io.ReaderAt
}

// smallFile is less than a fragment with video takes. If more than this can't be
// read, it may be worth something to somebody.
const smallFile = 64 << 10

// Repair finishes a file that was cut off. All complete fragments stay, which is
// everything but the last few seconds. It returns ErrNoVideo when the file is
// certainly ours and there is no video in it, or when there is nothing in it at
// all. Files of others are not changed.
func Repair(f repairFile, size int64) error {
	if size == 0 {
		return ErrNoVideo
	}
	w, err := reopen(f)
	if err != nil {
		return err
	}
	w.f = f
	start := w.end
	for w.end < size {
		if err := w.readFragment(f, size); err != nil {
			// What comes from here on was not written to its end.
			break
		}
	}
	if w.IsEmpty() {
		if size-start < smallFile {
			return ErrNoVideo
		}
		return errDamaged
	}
	return w.Finish(w.info.Title)
}

// reopen reads the start of a file that was cut off.
func reopen(f io.ReaderAt) (*Writer, error) {
	placeholder, err := readHeader(f, fileTypeSize)
	if err != nil {
		return nil, notOursIfShort(err)
	}
	movie, err := readHeader(f, fileTypeSize+placeholderSize)
	if err != nil {
		return nil, notOursIfShort(err)
	}
	if placeholder.name != boxPlaceholder || movie.name != boxMovie || movie.end-movie.content > maxIndexSize {
		return nil, ErrNotOurs
	}
	content, err := readContent(f, movie, maxIndexSize)
	if err != nil {
		return nil, notOursIfShort(err)
	}
	w := &Writer{end: movie.end}
	if w.info, _, err = readInfo(content); err != nil {
		return nil, err
	}
	if w.info.Order == 0 {
		return nil, ErrNotOurs
	}
	if w.video, w.audio, err = readFormats(content); err != nil {
		return nil, err
	}
	if len(w.video.Config) == 0 || (w.audio != nil && w.audio.SampleRate <= 0) {
		return nil, errDamaged
	}
	return w, nil
}

// notOursIfShort replaces the error for a file that ends too early.
func notOursIfShort(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, errDamaged) {
		return ErrNotOurs
	}
	return err
}

// readFragment adds the fragment at the end of what was read so far.
func (w *Writer) readFragment(f io.ReaderAt, size int64) error {
	index, err := readHeader(f, w.end)
	if err != nil {
		return err
	}
	if index.name != boxFragment || index.end-index.content > maxIndexSize {
		return errDamaged
	}
	data, err := readHeader(f, index.end)
	if err != nil {
		return err
	}
	if data.name != boxMedia || data.end > size {
		return errDamaged
	}
	content, err := readContent(f, index, maxIndexSize)
	if err != nil {
		return err
	}
	parts, err := readTracks(content, w.end, data)
	if err != nil {
		return err
	}
	for _, part := range parts {
		w.add(part)
	}
	w.end = data.end
	return nil
}

// trackPart is what one fragment has of one track.
type trackPart struct {
	track   uint32
	start   uint64
	offset  int64
	samples []Sample
}

func (w *Writer) add(part trackPart) {
	if part.track == videoTrack {
		w.videoTable.add(uint64(part.offset), part.samples) //nolint:gosec // G115: checked by readTracks
		return
	}
	if w.audio == nil {
		return
	}
	if len(w.audioTable.sizes) == 0 {
		w.audioTable.delay = part.start
	}
	w.audioTable.add(uint64(part.offset), part.samples) //nolint:gosec // G115: checked by readTracks
}

// readTracks reads the index of a fragment that starts at base. All of it has to
// fit, so that nothing damaged gets into the index of the file.
func readTracks(content []byte, base int64, data header) ([]trackPart, error) {
	var parts []trackPart
	for _, child := range children(content) {
		if child.name != "traf" {
			continue
		}
		part, err := readTrack(child.content)
		if err != nil {
			return nil, err
		}
		part.offset += base
		length := int64(0)
		for i := range part.samples {
			length += int64(part.samples[i].length)
		}
		if part.offset < data.content || part.offset+length > data.end {
			return nil, errDamaged
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return nil, errDamaged
	}
	return parts, nil
}

func readTrack(content []byte) (trackPart, error) {
	id, ok := find(content, "tfhd")
	start, ok2 := find(content, "tfdt")
	index, ok3 := find(content, "trun")
	if !ok || !ok2 || !ok3 || len(id) < 8 || len(start) < 12 || len(index) < 12 {
		return trackPart{}, errDamaged
	}
	part := trackPart{
		track:  binary.BigEndian.Uint32(id[4:]),
		start:  binary.BigEndian.Uint64(start[4:]),
		offset: int64(binary.BigEndian.Uint32(index[8:])),
	}
	fields, sampleSize := uint32(audioFields), 8
	if part.track == videoTrack {
		fields, sampleSize = videoFields, 16
	}
	if found := binary.BigEndian.Uint32(index) & 0xffffff; found != fields {
		return trackPart{}, fmt.Errorf("%w: unknown fields %x", errDamaged, found)
	}
	count := int64(binary.BigEndian.Uint32(index[4:]))
	index = index[12:]
	if count*int64(sampleSize) != int64(len(index)) {
		return trackPart{}, errDamaged
	}
	part.samples = make([]Sample, 0, count)
	for ; len(index) > 0; index = index[sampleSize:] {
		sample := Sample{
			Duration: binary.BigEndian.Uint32(index),
			length:   binary.BigEndian.Uint32(index[4:]),
		}
		if part.track == videoTrack {
			sample.Keyframe = binary.BigEndian.Uint32(index[8:]) == sampleIsKeyframe
			sample.Offset = int32(binary.BigEndian.Uint32(index[12:])) //nolint:gosec // G115: takes the bits back
		}
		part.samples = append(part.samples, sample)
	}
	return part, nil
}
