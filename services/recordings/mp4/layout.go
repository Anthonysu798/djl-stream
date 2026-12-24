package mp4

// This file has the boxes that make up a file. Their fields are described in
// ISO/IEC 14496-12, -14 and -15.

const (
	// fileTypeSize is the size of the first box, and so where the placeholder
	// is.
	fileTypeSize = 32
	// placeholderSize is the size of a header with a size of 64 bits.
	placeholderSize = 16

	// languageUndetermined is "und", in five bits a letter.
	languageUndetermined = 0x55c4

	sampleIsKeyframe    = 0x02000000
	sampleIsNotKeyframe = 0x01010000
)

type tables struct {
	video, audio *table
}

func (w *builder) fileType() {
	w.box(boxFileType, func() {
		w.text("isom")
		w.u32(0x200)
		w.text("isom" + "iso6" + "avc1" + "mp41")
	})
}

func (w *builder) placeholder() {
	w.box(boxPlaceholder, func() { w.zeros(placeholderSize - boxHeaderSize) })
}

// wrapper is what replaces the placeholder: the header of a box that ends where
// the index begins.
func (w *builder) wrapper(end int64) {
	w.u32(1)
	w.text(boxMedia)
	w.u64(uint64(end - fileTypeSize)) //nolint:gosec // G115: not negative
}

// movie writes the description of the file. Without tables it says that
// fragments follow.
func (w *Writer) movie(b *builder, t *tables) {
	b.box(boxMovie, func() {
		var duration uint64
		if t != nil {
			duration = w.milliseconds()
		}
		b.full("mvhd", 1, 0, func() {
			b.times(w.info.Created)
			b.u32(movieTimescale)
			b.u64(duration)
			b.u32(0x10000) // Speed
			b.u16(0x100)   // Volume
			b.zeros(10)
			b.matrix()
			b.zeros(24)
			b.u32(audioTrack + 1) // The next track
		})
		b.userData(w.info)

		w.videoTrackBox(b, t)
		if w.audio != nil && (t == nil || len(t.audio.sizes) > 0) {
			w.audioTrackBox(b, t)
		}
		if t == nil {
			b.box("mvex", func() {
				b.trackDefaults(videoTrack)
				if w.audio != nil {
					b.trackDefaults(audioTrack)
				}
			})
		}
	})
}

// userData writes our own mark, and the title where players and editors look for
// it.
func (w *builder) userData(info Info) {
	w.box("udta", func() {
		w.full(boxMark, 0, 0, func() { w.u64(info.Order) })
		if info.Title == "" {
			return
		}
		w.full("meta", 0, 0, func() {
			w.full("hdlr", 0, 0, func() {
				w.u32(0)
				w.text("mdir" + "appl")
				w.zeros(9)
			})
			w.box("ilst", func() {
				w.box("\xa9nam", func() {
					w.box("data", func() {
						w.u32(1) // Text
						w.u32(0)
						w.text(info.Title)
					})
				})
			})
		})
	})
}

func (w *builder) trackDefaults(track uint32) {
	w.full("trex", 0, 0, func() {
		w.u32(track)
		w.u32(1)
		w.zeros(12)
	})
}

func (w *Writer) videoTrackBox(b *builder, t *tables) {
	b.box("trak", func() {
		var duration uint64
		if t != nil {
			duration = t.video.duration
		}
		w.trackHeader(b, videoTrack, duration, w.video.Width, w.video.Height)
		if t != nil {
			b.edits(edit{duration: duration, from: t.video.firstShown()})
		}
		b.box("mdia", func() {
			w.mediaHeader(b, movieTimescale, duration)
			b.handler("vide", "Video")
			b.box("minf", func() {
				b.full("vmhd", 0, 1, func() { b.zeros(8) })
				b.dataInformation()
				b.sampleTable(func() { w.videoFormat(b) }, tableOf(t, videoTrack))
			})
		})
	})
}

func (w *Writer) audioTrackBox(b *builder, t *tables) {
	rate := uint32(w.audio.SampleRate) //nolint:gosec // G115: checked by Create
	b.box("trak", func() {
		var duration, plays uint64
		if t != nil {
			duration = t.audio.duration
			plays = uint64(max(0, w.toMilliseconds(duration))) //nolint:gosec // G115: not negative
		}
		shift := w.audioShift()
		w.trackHeader(b, audioTrack, plays+uint64(max(0, shift)), 0, 0) //nolint:gosec // G115: not negative
		if t != nil {
			if shift > 0 {
				b.edits(edit{duration: uint64(shift), from: -1}, edit{duration: plays})
			} else {
				b.edits(edit{duration: plays, from: -shift * int64(rate) / movieTimescale})
			}
		}
		b.box("mdia", func() {
			w.mediaHeader(b, rate, duration)
			b.handler("soun", "Audio")
			b.box("minf", func() {
				b.full("smhd", 0, 0, func() { b.zeros(4) })
				b.dataInformation()
				b.sampleTable(func() { w.audioFormat(b) }, tableOf(t, audioTrack))
			})
		})
	})
}

func tableOf(t *tables, track int) *table {
	switch {
	case t == nil:
		return nil
	case track == videoTrack:
		return t.video
	default:
		return t.audio
	}
}

func (w *Writer) trackHeader(b *builder, track uint32, duration uint64, width, height int) {
	const enabledAndUsed = 3
	b.full("tkhd", 1, enabledAndUsed, func() {
		b.times(w.info.Created)
		b.u32(track)
		b.u32(0)
		b.u64(duration)
		b.zeros(8 + 2 + 2)
		if track == audioTrack {
			b.u16(0x100) // Volume
		} else {
			b.u16(0)
		}
		b.u16(0)
		b.matrix()
		b.u32(size32(width) << 16)
		b.u32(size32(height) << 16)
	})
}

// edit says which part of a track plays next. A start of -1 is a pause.
type edit struct {
	duration uint64
	from     int64
}

func (w *builder) edits(edits ...edit) {
	w.box("edts", func() {
		w.full("elst", 1, 0, func() {
			w.u32(size32(len(edits)))
			for _, e := range edits {
				w.u64(e.duration)
				w.u64(uint64(e.from)) //nolint:gosec // G115: -1 is stored as its bits
				w.u32(0x10000)
			}
		})
	})
}

func (w *Writer) mediaHeader(b *builder, timescale uint32, duration uint64) {
	b.full("mdhd", 1, 0, func() {
		b.times(w.info.Created)
		b.u32(timescale)
		b.u64(duration)
		b.u16(languageUndetermined)
		b.u16(0)
	})
}

func (w *builder) handler(kind, name string) {
	w.full("hdlr", 0, 0, func() {
		w.u32(0)
		w.text(kind)
		w.zeros(12)
		w.text(name + "\x00")
	})
}

// dataInformation says that the video is in this file.
func (w *builder) dataInformation() {
	w.box("dinf", func() {
		w.full("dref", 0, 0, func() {
			w.u32(1)
			w.full("url ", 0, 1, func() {})
		})
	})
}

func (w *Writer) videoFormat(b *builder) {
	b.box("avc1", func() {
		b.zeros(6)
		b.u16(1)
		b.zeros(16)
		b.u16(size16(w.video.Width))
		b.u16(size16(w.video.Height))
		b.u32(72 << 16)
		b.u32(72 << 16)
		b.u32(0)
		b.u16(1)
		b.zeros(32)
		b.u16(24)
		b.u16(0xffff)
		b.box("avcC", func() { b.bytes(w.video.Config...) })
	})
}

func (w *Writer) audioFormat(b *builder) {
	b.box("mp4a", func() {
		b.zeros(6)
		b.u16(1)
		b.zeros(8)
		b.u16(size16(w.audio.Channels))
		b.u16(16)
		b.zeros(4)
		// Rates over 65535 don't fit. Players take the rate from the
		// configuration below.
		b.u32(uint32(size16(w.audio.SampleRate)) << 16)
		b.full("esds", 0, 0, func() { b.audioDescriptor(w.audio.Config) })
	})
}

// audioDescriptor wraps the decoder configuration in three layers, each with a
// number, a length and its fields.
func (w *builder) audioDescriptor(config []byte) {
	const (
		stream, decoder, specific, syncLayer = 3, 4, 5, 6

		mpeg4Audio  = 0x40
		audioStream = 0x15
	)
	decoderLength := 13 + 5 + len(config)
	w.descriptor(stream, 3+5+decoderLength+5+1)
	w.u16(0)
	w.u8(0)
	w.descriptor(decoder, decoderLength)
	w.u8(mpeg4Audio)
	w.u8(audioStream)
	w.zeros(3 + 4 + 4)
	w.descriptor(specific, len(config))
	w.bytes(config...)
	w.descriptor(syncLayer, 1)
	w.u8(2)
}

// descriptor writes a number and a length, seven bits a byte.
func (w *builder) descriptor(tag uint8, length int) {
	n := size32(length)
	w.bytes(tag, byte(n>>21&0x7f)|0x80, byte(n>>14&0x7f)|0x80, byte(n>>7&0x7f)|0x80, byte(n&0x7f))
}

// sampleTable writes the format of a track and the index of its samples, which
// is empty while there are fragments.
func (w *builder) sampleTable(format func(), t *table) {
	if t == nil {
		t = &table{}
	}
	w.box("stbl", func() {
		w.full("stsd", 0, 0, func() {
			w.u32(1)
			format()
		})
		w.runTable("stts", 0, t.durations)
		if t.shifted {
			version := uint8(0)
			if t.negative {
				version = 1
			}
			w.runTable("ctts", version, t.offsets)
		}
		// A track in which every sample is a keyframe doesn't list them.
		if len(t.keyframes) > 0 && len(t.keyframes) < len(t.sizes) {
			w.full("stss", 0, 0, func() {
				w.u32(size32(len(t.keyframes)))
				for _, number := range t.keyframes {
					w.u32(number)
				}
			})
		}
		w.full("stsc", 0, 0, func() {
			groups := t.chunkRuns()
			w.u32(size32(len(groups)))
			for _, group := range groups {
				w.u32(group.count)
				w.u32(group.value)
				w.u32(1)
			}
		})
		w.full("stsz", 0, 0, func() {
			w.u32(0)
			w.u32(size32(len(t.sizes)))
			for _, size := range t.sizes {
				w.u32(size)
			}
		})
		w.full("co64", 0, 0, func() {
			w.u32(size32(len(t.chunks)))
			for _, c := range t.chunks {
				w.u64(c.offset)
			}
		})
	})
}

func (w *builder) runTable(name string, version uint8, values runs) {
	w.full(name, version, 0, func() {
		w.u32(size32(len(values)))
		for _, r := range values {
			w.u32(r.count)
			w.u32(r.value)
		}
	})
}
