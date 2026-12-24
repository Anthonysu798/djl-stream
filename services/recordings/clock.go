package recordings

// The broadcasting software gives every packet a time. Usually picture and sound
// go by the same clock, and it only moves on. Neither can be relied on: the clock
// can be set anew in the middle, which the two tracks notice one after the other,
// and there are senders that use two clocks. All times here are in milliseconds.
const (
	// jitter is how far back a time can be without meaning anything.
	jitter = 100

	// odd is how wrong the time of a single packet can be. The next one shows
	// whether the clock was really set.
	odd = 250

	// near is how far apart picture and sound can be when their clock was set
	// anew.
	near = 1000

	// jump is a difference that can't be a pause, or a delay of the sound.
	jump = 10_000

	// audioFrame is about how long a frame of sound lasts.
	audioFrame = 21
)

// clock converts the times of one track to times in the file.
type clock struct {
	shift int64
	// known is false until the first packet of a connection.
	known bool

	// last is where the last packet was placed, and before where the one before
	// it was.
	last, before int64
	// others is where the other track was when the last packet was placed.
	others int64

	// isDoubtful is set when the time of the last packet was not believed.
	isDoubtful bool
	// isBehind is set after a time that was too late, until the clock has caught
	// up with it.
	isBehind bool
}

// begin sets the clock so that the first packet, with this time, is at.
func (c *clock) begin(time, at, others int64) {
	*c = clock{shift: at - time, last: at, before: at, others: others, known: true}
}

func (c *clock) at(time int64) int64 {
	return time + c.shift
}

func (c *clock) place(at, others int64) int64 {
	c.before, c.last, c.others = c.last, at, others
	return at
}

// due returns where the next packet belongs if its time says nothing. A packet
// follows the last one after length. But when the other track went on for longer
// than that, this one has paused.
func (c *clock) due(length, others int64) int64 {
	if c.hasPaused(others) {
		return c.last + others - c.others
	}
	return c.last + length
}

func (c *clock) hasPaused(others int64) bool {
	return others-c.others > near
}

func distance(a, b int64) int64 {
	return max(a-b, b-a)
}

// verdict says what a time means.
type verdict int

const (
	// isFine is a time that can be used as it is.
	isFine verdict = iota
	// isEarlier is a step back that the other track shares, or will share soon.
	isEarlier
	// isOfOther means that the other track has noticed a new clock before.
	isOfOther
	// isUnknown is a time that says nothing.
	isUnknown
)

// judge looks at a packet that would be at, if the clock is what it was. ofOther
// is the shift of the other track, which was last at other.
func (c *clock) judge(at, due, ofOther, other int64, otherKnown bool) verdict {
	step := at - c.last
	isSame := otherKnown && ofOther == c.shift
	// They go by the same clock, and the other track is already where this leads.
	agrees := isSame && distance(at, other) <= near
	isExpected := distance(at, due) <= near

	if otherKnown && !isSame && isOdd(step, isExpected) && distance(at-c.shift+ofOther, due) <= near {
		return isOfOther
	}
	if step < -jitter {
		if agrees || (isSame && step >= -near) {
			return isEarlier
		}
		return isUnknown
	}
	// A longer step is a pause if the other track went on in the meantime.
	if step <= jump || agrees || isExpected {
		return isFine
	}
	return isUnknown
}

// isOdd reports whether a step may mean something. After a pause, a small one can:
// the clock may have gone back by as much as the pause was long.
func isOdd(step int64, isExpected bool) bool {
	return step < -jitter || step > near || !isExpected
}

// clocks keeps both tracks together. lift is how much later the sound is, to make
// up for pictures that are shown before their turn.
type clocks struct {
	video, audio clock
	lift         int64
}

// start makes the picture with this time follow at from. The sound finds its
// place with its first packet.
func (c *clocks) start(time, from int64) {
	c.video.begin(time, from, 0)
	c.audio = clock{}
}

// placeVideo returns when a picture is due, and when it would be shown if it
// were shown in its turn. The first is always later than for the picture before,
// which lasted about length. They differ when its time is only a little wrong.
func (c *clocks) placeVideo(time, length int64) (at, shown int64) {
	v := &c.video
	at = v.at(time)
	step := at - v.last

	wasDoubtful := v.isDoubtful
	v.isDoubtful = false
	v.isBehind = v.isBehind && step < 0 && step >= -odd
	if !wasDoubtful && !v.isBehind && !v.hasPaused(c.audio.last) && step < -jitter && step >= -odd {
		if at < v.before {
			v.isDoubtful = true
			at = v.place(v.last+length, c.audio.last)
			return at, at
		}
		// It fits the picture before the last. So the last one was too late.
		v.isBehind = true
	}
	if !v.isBehind {
		at = c.followVideo(time, length)
	}
	return v.place(max(at, v.last+1), c.audio.last), at
}

// followVideo decides what a step of the clock means.
func (c *clocks) followVideo(time, length int64) int64 {
	v := &c.video
	due := v.due(length, c.audio.last)
	ofAudio := c.audio.shift - c.lift

	switch v.judge(v.at(time), due, ofAudio, c.audio.last-c.lift, c.audio.known) {
	case isFine:
	case isOfOther:
		v.shift = ofAudio
		return c.holdUntil(v.last+length, time)
	case isEarlier:
		return c.holdUntil(v.last+length, time)
	case isUnknown:
		v.shift = due - time
	}
	return v.at(time)
}

// holdUntil places a picture at next, if it would be earlier, and the sound as
// much later.
func (c *clocks) holdUntil(next, time int64) int64 {
	late := max(0, next-c.video.at(time))
	c.video.shift += late
	c.audio.shift += late
	return c.video.at(time)
}

// placeAudio returns when a sound is due. That can be earlier than the one before.
func (c *clocks) placeAudio(time int64) int64 {
	a := &c.audio
	picture := c.video.last + c.lift
	if !a.known {
		a.begin(time, time+c.video.shift+c.lift, c.video.last)
		if distance(a.last, picture) > jump {
			// It has a clock of its own. All there is to go by is that they
			// arrive together.
			a.begin(time, picture, c.video.last)
		}
		c.video.others = a.last
		return a.last
	}

	at := a.at(time)
	step := at - a.last
	// Sound has no gaps between its frames, so a single one is wrong in either
	// direction.
	isWrong := distance(step, audioFrame) > jitter && step >= -odd && step <= odd
	if isWrong && !a.isDoubtful && !a.hasPaused(c.video.last) {
		a.isDoubtful = true
		return a.place(a.last+audioFrame, c.video.last)
	}
	a.isDoubtful = false
	return a.place(c.followAudio(time), c.video.last)
}

// followAudio is followVideo for the sound.
func (c *clocks) followAudio(time int64) int64 {
	a := &c.audio
	due := a.due(audioFrame, c.video.last)
	ofVideo := c.video.shift + c.lift

	switch a.judge(a.at(time), due, ofVideo, c.video.last+c.lift, true) {
	case isFine, isEarlier:
		// What comes too early is left out until the clock has caught up.
	case isOfOther:
		a.shift = ofVideo
	case isUnknown:
		a.shift = due - time
	}
	return a.at(time)
}
