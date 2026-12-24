package mp4

import "encoding/binary"

const (
	// The fields that a track fragment has. Offsets count from the start of
	// the fragment.
	baseIsFragment = 0x020000
	hasDataOffset  = 0x000001
	hasDuration    = 0x000100
	hasSize        = 0x000200
	hasFlags       = 0x000400
	hasShift       = 0x000800

	videoFields = hasDataOffset | hasDuration | hasSize | hasFlags | hasShift
	audioFields = hasDataOffset | hasDuration | hasSize
)

// fragment writes a small index and the samples behind it. It returns where the
// samples of each track start, counted from the start of the fragment.
func (w *Writer) fragment(b *builder, fragment Fragment) (videoAt, audioAt uint64) {
	var videoField, audioField int
	b.box(boxFragment, func() {
		b.full("mfhd", 0, 0, func() { b.u32(w.sequence) })
		if len(fragment.Video) > 0 {
			videoField = b.trackFragment(videoTrack, w.videoTable.duration, fragment.Video)
		}
		if len(fragment.Audio) > 0 {
			audioField = b.trackFragment(audioTrack, w.audioTable.delay+w.audioTable.duration, fragment.Audio)
		}
	})
	b.box(boxMedia, func() {
		videoAt = b.samples(videoField, fragment.Video)
		audioAt = b.samples(audioField, fragment.Audio)
	})
	return videoAt, audioAt
}

// samples writes the samples, and where they start into the field that waits for
// it.
func (w *builder) samples(field int, samples []Sample) uint64 {
	start := len(w.b)
	if len(samples) == 0 {
		return uint64(start) //nolint:gosec // G115: not negative
	}
	binary.BigEndian.PutUint32(w.b[field:], size32(start))
	for i := range samples {
		w.bytes(samples[i].Data...)
	}
	return uint64(start) //nolint:gosec // G115: not negative
}

// trackFragment writes the index of one track. It returns the position of the
// field for the start of the samples, which is not known yet.
func (w *builder) trackFragment(track uint32, start uint64, samples []Sample) (field int) {
	w.box("traf", func() {
		w.full("tfhd", 0, baseIsFragment, func() { w.u32(track) })
		w.full("tfdt", 1, 0, func() { w.u64(start) })

		fields := uint32(audioFields)
		if track == videoTrack {
			fields = videoFields
		}
		// Version 1 allows negative offsets.
		w.full("trun", 1, fields, func() {
			w.u32(size32(len(samples)))
			field = len(w.b)
			w.u32(0)
			for i := range samples {
				w.fragmentSample(&samples[i], track == videoTrack)
			}
		})
	})
	return field
}

func (w *builder) fragmentSample(sample *Sample, video bool) {
	w.u32(sample.Duration)
	w.u32(sample.size())
	if !video {
		return
	}
	if sample.Keyframe {
		w.u32(sampleIsKeyframe)
	} else {
		w.u32(sampleIsNotKeyframe)
	}
	w.u32(uint32(sample.Offset)) //nolint:gosec // G115: keeps the bits
}
