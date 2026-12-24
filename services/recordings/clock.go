package recordings

// The broadcasting software gives every packet a time. Usually picture and sound
// go by the same clock, and it only moves on. Neither can be relied on: the clock
// can be set anew in the middle, which the two tracks notice one after the other,
// and there are senders that use two clocks. All times here are in milliseconds.
const (
	// jitter is how far back a time can be without meaning anything.
	jitter = 100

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
	// last is where the last packet was placed.
	last int64
	// known is false until the first packet of a connection.
	known bool
}

func (c *clock) at(time int64) int64 {
	return time + c.shift
}

// continueAt sets the clock so that this time is at.
func (c *clock) continueAt(time, at int64) int64 {
	c.shift = at - time
	return at
}

func distance(a, b int64) int64 {
	return max(a-b, b-a)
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
	c.video = clock{shift: from - time, last: from, known: true}
	c.audio = clock{}
}

// placeVideo returns when a picture is due. It is always later than the one
// before, which lasted about length.
func (c *clocks) placeVideo(time, length int64) int64 {
	v := &c.video
	next := v.last + length
	at := v.at(time)
	step := at - v.last
	ofAudio := c.audio.shift - c.lift
	isSame := c.audio.known && ofAudio == v.shift

	switch {
	case (step < -jitter || step > near) && c.audio.known && !isSame && distance(time+ofAudio, next) <= near:
		// The sound has noticed the new clock before.
		v.shift = ofAudio
		at = c.holdUntil(next, time)
	case step >= -jitter && step <= jump:
	case isSame && step < 0 && step >= -near:
		at = c.holdUntil(next, time)
	default:
		at = v.continueAt(time, next)
	}
	v.last = max(at, v.last+1)
	return v.last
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
	ofVideo := c.video.shift + c.lift
	if !a.known {
		a.known = true
		a.shift = ofVideo
		if a.last = a.at(time); distance(a.last, c.video.last+c.lift) > jump {
			// It has a clock of its own. All there is to go by is that they
			// arrive together.
			a.last = a.continueAt(time, c.video.last+c.lift)
		}
		return a.last
	}

	next := a.last + audioFrame
	at := a.at(time)
	step := at - a.last
	switch {
	case (step < -jitter || step > near) && a.shift != ofVideo && distance(time+ofVideo, next) <= near:
		// The picture has noticed the new clock before.
		a.shift = ofVideo
		at = a.at(time)
	case step >= -jitter && step <= jump:
	case a.shift == ofVideo && step < 0 && step >= -near:
		// The picture will notice too.
	default:
		at = a.continueAt(time, next)
	}
	a.last = at
	return at
}
