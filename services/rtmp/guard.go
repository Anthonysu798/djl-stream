package rtmp

import (
	"encoding/binary"
	"errors"
	"net"
)

// The library that reads RTMP makes room for a message as large as the sender
// says it will be, before it knows who that is, and it reads the values inside
// without an end to how deep they go. A guard reads along and ends the connection
// before the library gets to see something that would cost too much.

const (
	// A handshake is a version and a first message, then a second one.
	handshakeBytes = 1 + 2*1536

	defaultChunkSize = 128
	// maxChunkStreams is what the library takes.
	maxChunkStreams = 16

	// Until it says what to publish, software has little to say.
	maxMessageBeforePublish = 16 << 10
	maxHeldBeforePublish    = 64 << 10
	maxBytesBeforePublish   = 256 << 10

	maxValueMessage = 128 << 10
	maxAudioMessage = 512 << 10
	maxVideoMessage = 4 << 20
	// maxHeld is for the messages of all chunk streams of a connection. The
	// library keeps the last one of each.
	maxHeld = 10 << 20

	// maxValues and maxValueDepth are for the values in one message. The
	// description of a video has a few dozen, two or three deep.
	maxValues     = 2000
	maxValueDepth = 10
)

const (
	messageSetChunkSize = 1
	messageAudio        = 8
	messageVideo        = 9
	messageDataAMF3     = 15
	messageDataAMF0     = 18
	messageAggregate    = 22
)

var (
	errMessageTooLarge = errors.New("an RTMP message is too large")
	errTooManyValues   = errors.New("an RTMP message has too many values")
	errNotSupported    = errors.New("an RTMP message is of a kind that is not supported")
	errBadChunk        = errors.New("an RTMP chunk makes no sense")
)

// guard is a connection from broadcasting software that is read along.
type guard struct {
	net.Conn
	// onPublish is called when the software said what it wants to publish, which
	// is not checked yet.
	onPublish func()
	// onStep is called when a greeting got further, see stepConnected. It can be nil.
	onStep func(step int)

	// pending is what arrived of a header so far.
	pending   []byte
	handshake int
	chunkSize uint32
	streams   map[uint32]*chunkStream
	// current is the chunk stream that chunkLeft bytes belong to.
	current   *chunkStream
	chunkLeft uint32

	// received counts bytes until the software publishes, held the size of the
	// last message of each chunk stream.
	received    int
	held        uint32
	isPublished bool

	// refusal is why nothing more is read.
	refusal error
}

// chunkStream is one of the messages that arrive in turns.
type chunkStream struct {
	// form is that of the last header with fields.
	form, kind   uint8
	length, left uint32
	// time is the long form of the time, if the last header had one. It is there
	// again in each chunk that goes on with the message.
	hasTime bool
	time    uint32
	// body is what arrived of a message with values.
	body []byte
}

func newGuard(conn net.Conn, onPublish func()) *guard {
	return &guard{
		Conn: conn, onPublish: onPublish,
		handshake: handshakeBytes, chunkSize: defaultChunkSize, streams: map[uint32]*chunkStream{},
	}
}

// Read hands out nothing of what it refuses.
func (g *guard) Read(b []byte) (int, error) {
	if g.refusal != nil {
		return 0, g.refusal
	}
	n, err := g.Conn.Read(b)
	if g.refusal = g.look(b[:n]); g.refusal != nil {
		return 0, g.refusal
	}
	return n, err
}

func (g *guard) reached(step int) {
	if g.onStep != nil {
		g.onStep(step)
	}
}

func (g *guard) look(b []byte) error {
	if g.handshake > 0 {
		skipped := min(g.handshake, len(b))
		if before := g.handshake; before > handshakeBytes/2 && before-skipped <= handshakeBytes/2 {
			g.reached(stepFirstHalf)
		}
		if g.handshake -= skipped; g.handshake == 0 {
			g.reached(stepHandshake)
		}
		b = b[skipped:]
	}
	if !g.isPublished {
		if g.received += len(b); g.received > maxBytesBeforePublish {
			return errMessageTooLarge
		}
	}

	if len(g.pending) > 0 {
		b = append(g.pending, b...)
	}
	for len(b) > 0 {
		used, err := g.step(b)
		if err != nil {
			return err
		}
		if used == 0 {
			break
		}
		b = b[used:]
	}
	g.pending = append([]byte(nil), b...)
	return nil
}

// step looks at the next header, or at the rest of a chunk. It returns how many
// bytes that were, or 0 when there are too few to tell.
func (g *guard) step(b []byte) (int, error) {
	if g.current == nil {
		used, err := g.header(b)
		if used == 0 || err != nil {
			return 0, err
		}
		if g.chunkLeft == 0 {
			// Of a message without anything in it.
			return used, g.endChunk()
		}
		return used, nil
	}

	count := min(uint32(len(b)), g.chunkLeft) //nolint:gosec // G115: what one read returned
	if g.current.hasValues() {
		g.current.body = append(g.current.body, b[:count]...)
	}
	g.current.left -= count
	if g.chunkLeft -= count; g.chunkLeft == 0 {
		return int(count), g.endChunk()
	}
	return int(count), nil
}

// basicHeader reads which chunk stream a chunk belongs to, and the form of the
// fields that follow. used is 0 when there are too few bytes to tell.
func basicHeader(b []byte) (form uint8, id uint32, used int) {
	form, id, used = b[0]>>6, uint32(b[0]&0x3f), 1
	switch {
	case id == 0 && len(b) >= 2:
		return form, uint32(b[1]) + 64, 2
	case id == 1 && len(b) >= 3:
		return form, uint32(binary.BigEndian.Uint16(b[1:])) + 64, 3
	case id < 2:
		return 0, 0, 0
	}
	return form, id, used
}

// header reads the header of a chunk the way that the library does.
func (g *guard) header(b []byte) (int, error) {
	form, id, used := basicHeader(b)
	if used == 0 {
		return 0, nil
	}
	stream := g.streams[id]
	if stream == nil {
		if form != 0 || len(g.streams) >= maxChunkStreams {
			return 0, errBadChunk
		}
		stream = &chunkStream{}
	}
	isNew := stream.left == 0
	if form != 3 && !isNew {
		return 0, errBadChunk
	}

	fields := [...]int{11, 7, 3, 0}[form]
	if len(b) < used+fields {
		return 0, nil
	}
	next := *stream
	next.setFields(form, b[used:used+fields])
	used += fields

	if next.hasTime {
		if len(b) < used+4 {
			return 0, nil
		}
		used += next.setTime(form, isNew, binary.BigEndian.Uint32(b[used:]))
	}

	if isNew {
		if err := g.admit(next.kind, next.length, stream.length); err != nil {
			return 0, err
		}
		next.left, next.body = next.length, nil
	}
	*stream = next
	g.streams[id] = stream
	g.current = stream
	g.chunkLeft = min(stream.left, g.chunkSize)
	return used, nil
}

// setFields takes over what a header says. The higher its form, the less that is.
func (c *chunkStream) setFields(form uint8, values []byte) {
	if form == 3 {
		return
	}
	c.form = form
	c.hasTime = values[0] == 0xff && values[1] == 0xff && values[2] == 0xff
	if form < 2 {
		c.length = uint32(values[3])<<16 | uint32(values[4])<<8 | uint32(values[5])
		c.kind = values[6]
	}
}

// setTime takes over the long form of the time and returns how many bytes it has.
// Some software leaves it out where a message goes on.
func (c *chunkStream) setTime(form uint8, isNew bool, time uint32) int {
	if !isNew && time != c.time {
		return 0
	}
	// The library keeps the old one when it was a difference.
	if isNew && (form != 3 || c.form == 0) {
		c.time = time
	}
	return 4
}

// admit decides whether there is room for a message that takes the place of
// another one.
func (g *guard) admit(kind uint8, length, previous uint32) error {
	limit, held := uint32(maxValueMessage), uint32(maxHeld)
	switch kind {
	case messageAggregate:
		// Nothing that broadcasts sends it, and it can hold any other message.
		return errNotSupported
	case messageVideo:
		limit = maxVideoMessage
	case messageAudio:
		limit = maxAudioMessage
	}
	if !g.isPublished {
		limit, held = maxMessageBeforePublish, maxHeldBeforePublish
	}
	g.held = g.held - previous + length
	if length > limit || g.held > held {
		return errMessageTooLarge
	}
	return nil
}

// endChunk is called with the last byte of a chunk, before the library has it.
func (g *guard) endChunk() error {
	stream := g.current
	g.current = nil
	if stream.left > 0 {
		return nil
	}
	body := stream.body
	stream.body = nil

	switch stream.kind {
	case messageSetChunkSize:
		if len(body) < 4 {
			return errBadChunk
		}
		if g.chunkSize = binary.BigEndian.Uint32(body); g.chunkSize == 0 {
			return errBadChunk
		}
	case messageCommandAMF3, messageDataAMF3:
		// The first byte says that the older format follows, which is all that
		// software still sends.
		if len(body) > 0 && body[0] != 0 {
			return errNotSupported
		}
		body = body[min(1, len(body)):]
		fallthrough
	case messageCommandAMF0, messageDataAMF0:
		name, err := checkValues(body)
		if err != nil {
			return err
		}
		if stream.kind == messageCommandAMF0 || stream.kind == messageCommandAMF3 {
			g.command(name)
		}
	}
	return nil
}

// command is called with what the software wants to do.
func (g *guard) command(name string) {
	switch name {
	case "connect":
		g.reached(stepCommand)
	case "publish", "play":
		if !g.isPublished {
			g.isPublished = true
			g.onPublish()
		}
	}
}

func (c *chunkStream) hasValues() bool {
	switch c.kind {
	case messageSetChunkSize, messageCommandAMF0, messageCommandAMF3, messageDataAMF0, messageDataAMF3:
		return true
	}
	return false
}

// values reads the values of a message as the library does, without keeping them.
type values struct {
	rest []byte
	left int
}

var errEndOfValues = errors.New("the values end here")

// checkValues refuses a message with more values than there should be, and
// returns the first one if that is a text. It says nothing about a message that
// ends early or has something else in it, because the library stops there too.
func checkValues(message []byte) (first string, err error) {
	v := values{rest: message, left: maxValues}
	for i := 0; len(v.rest) > 0; i++ {
		text, err := v.next(0)
		if errors.Is(err, errEndOfValues) {
			return first, nil
		}
		if err != nil {
			return "", err
		}
		if i == 0 {
			first = text
		}
	}
	return first, nil
}

func (v *values) take(count int) ([]byte, error) {
	if count > len(v.rest) {
		return nil, errEndOfValues
	}
	taken := v.rest[:count]
	v.rest = v.rest[count:]
	return taken, nil
}

// next goes past one value and returns it if it is a text.
func (v *values) next(depth int) (string, error) {
	if v.left--; v.left < 0 || depth > maxValueDepth {
		return "", errTooManyValues
	}
	marker, err := v.take(1)
	if err != nil {
		return "", err
	}
	if size, ok := valueSizes[marker[0]]; ok {
		_, err = v.take(size)
		return "", err
	}
	switch marker[0] {
	case 2:
		return v.text()
	case 3:
		return "", v.fields(depth)
	case 8: // an object that says how many fields it has
		if _, err = v.take(4); err != nil {
			return "", err
		}
		return "", v.fields(depth)
	case 10:
		return "", v.list(depth)
	case 12: // a long text
		length, err := v.take(4)
		if err != nil {
			return "", err
		}
		_, err = v.take(int(min(binary.BigEndian.Uint32(length), maxVideoMessage)))
		return "", err
	}
	return "", errEndOfValues
}

// valueSizes has the values that are always as large: a number, yes or no, two
// kinds of nothing, the end of an object and a date.
var valueSizes = map[byte]int{0: 8, 1: 1, 5: 0, 6: 0, 9: 3, 11: 10}

func (v *values) text() (string, error) {
	length, err := v.take(2)
	if err != nil {
		return "", err
	}
	text, err := v.take(int(binary.BigEndian.Uint16(length)))
	return string(text), err
}

// fields goes past the names and values of an object.
func (v *values) fields(depth int) error {
	for {
		name, err := v.text()
		if err != nil {
			return err
		}
		if name == "" {
			_, err = v.take(1)
			return err
		}
		if _, err = v.next(depth + 1); err != nil {
			return err
		}
	}
}

// list goes past the values of a list. The library makes room for as many as the
// list says it has.
func (v *values) list(depth int) error {
	length, err := v.take(4)
	if err != nil {
		return err
	}
	count := binary.BigEndian.Uint32(length)
	if count > uint32(v.left) { //nolint:gosec // G115: never below 0 here
		return errTooManyValues
	}
	for range count {
		if _, err = v.next(depth + 1); err != nil {
			return err
		}
	}
	return nil
}
