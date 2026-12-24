package mp4

// run is a value and how many samples in a row have it.
type run struct {
	count uint32
	value uint32
}

type runs []run

func (r *runs) add(value uint32) {
	if n := len(*r); n > 0 && (*r)[n-1].value == value {
		(*r)[n-1].count++
		return
	}
	*r = append(*r, run{count: 1, value: value})
}

// chunk is a stretch of samples of one track that lie next to each other.
type chunk struct {
	offset  uint64
	samples uint32
}

// table remembers what the index at the end of a file says about one track. It
// takes about 3 MB for an hour of video with sound.
type table struct {
	sizes     []uint32
	durations runs
	offsets   runs
	keyframes []uint32
	chunks    []chunk

	duration uint64
	negative bool
	shifted  bool

	// delay is when the first sample plays, for a track that starts late.
	delay uint64
	// firstOffset is the composition offset of the first sample.
	firstOffset int32
}

// firstShown is where in its track the first picture is. Players can't start
// before the track does.
func (t *table) firstShown() int64 {
	return max(0, int64(t.firstOffset))
}

// add records samples that lie one after the other from offset.
func (t *table) add(offset uint64, samples []Sample) {
	if len(samples) == 0 {
		return
	}
	if len(t.sizes) == 0 {
		t.firstOffset = samples[0].Offset
	}
	t.chunks = append(t.chunks, chunk{offset: offset, samples: size32(len(samples))})
	for i := range samples {
		sample := &samples[i]
		t.sizes = append(t.sizes, sample.size())
		t.durations.add(sample.Duration)
		t.offsets.add(uint32(sample.Offset)) //nolint:gosec // G115: keeps the bits, which is how the box stores it
		if sample.Keyframe {
			t.keyframes = append(t.keyframes, size32(len(t.sizes)))
		}
		t.duration += uint64(sample.Duration)
		t.negative = t.negative || sample.Offset < 0
		t.shifted = t.shifted || sample.Offset != 0
	}
}

// chunkRuns groups the chunks by their number of samples, the way that the
// sample-to-chunk box wants it: first chunk and samples of each.
func (t *table) chunkRuns() []run {
	var result []run
	for i, c := range t.chunks {
		if n := len(result); n > 0 && result[n-1].value == c.samples {
			continue
		}
		result = append(result, run{count: size32(i + 1), value: c.samples})
	}
	return result
}
