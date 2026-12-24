package mp4

import (
	"encoding/binary"
	"math"
	"time"
)

// Every MP4 file is a tree of boxes. A box is its size, a name of four letters
// and its content, which can be more boxes.
const boxHeaderSize = 8

// The boxes at the top of a file.
const (
	boxFileType    = "ftyp"
	boxPlaceholder = "free"
	boxMovie       = "moov"
	boxFragment    = "moof"
	boxMedia       = "mdat"
)

// boxMark is a box of our own, which other software skips.
const boxMark = "djls"

// movieTimescale is the unit of the times that are about the whole file, and of
// the video track. RTMP counts in milliseconds.
const movieTimescale = 1000

// epochOffset is the number of seconds from 1904, where MP4 dates begin, to
// 1970.
const epochOffset = 2082844800

// builder writes boxes into memory.
type builder struct {
	b []byte
}

func (w *builder) u8(v uint8)      { w.b = append(w.b, v) }
func (w *builder) u16(v uint16)    { w.b = binary.BigEndian.AppendUint16(w.b, v) }
func (w *builder) u32(v uint32)    { w.b = binary.BigEndian.AppendUint32(w.b, v) }
func (w *builder) u64(v uint64)    { w.b = binary.BigEndian.AppendUint64(w.b, v) }
func (w *builder) bytes(v ...byte) { w.b = append(w.b, v...) }
func (w *builder) text(v string)   { w.b = append(w.b, v...) }
func (w *builder) zeros(n int)     { w.b = append(w.b, make([]byte, n)...) }

// box writes a box with what content adds.
func (w *builder) box(name string, content func()) {
	start := len(w.b)
	w.u32(0)
	w.text(name)
	content()
	binary.BigEndian.PutUint32(w.b[start:], size32(len(w.b)-start))
}

// full writes a box that begins with a version and flags.
func (w *builder) full(name string, version uint8, flags uint32, content func()) {
	w.box(name, func() {
		w.u32(uint32(version)<<24 | flags)
		content()
	})
}

func (w *builder) matrix() {
	for _, v := range []uint32{0x10000, 0, 0, 0, 0x10000, 0, 0, 0, 0x40000000} {
		w.u32(v)
	}
}

// times writes when something was created and changed.
func (w *builder) times(created time.Time) {
	seconds := uint64(max(0, created.Unix()+epochOffset)) //nolint:gosec // G115: not negative
	w.u64(seconds)
	w.u64(seconds)
}

// size32 converts a length. What this package builds in memory is far smaller.
func size32(n int) uint32 {
	return uint32(min(uint64(max(n, 0)), math.MaxUint32)) //nolint:gosec // G115: limited right here
}

func size16(n int) uint16 {
	return uint16(min(max(n, 0), math.MaxUint16)) //nolint:gosec // G115: limited right here
}
