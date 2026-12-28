package rtmp

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math/rand/v2"
	"net"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/nareix/joy5/av"
	"github.com/nareix/joy5/format/flv/flvio"
	"github.com/nareix/joy5/format/rtmp"
)

// replay is a connection that hands out what it has, and then ends.
type replay struct {
	net.Conn
	io.Reader
}

func (r replay) Read(b []byte) (int, error) { return r.Reader.Read(b) }

// published is a guard for what comes after the handshake and the commands.
func published(data io.Reader) *guard {
	g := newGuard(replay{Reader: data}, func() {})
	g.handshake, g.isPublished = 0, true
	return g
}

// message is one of a session. Its header leaves out what is as before.
type message struct {
	id, form, kind byte
	time           uint32
	body           []byte
}

// session writes messages in chunks that take turns, as software does that sends
// sound while a picture is on its way.
func session(messages []message, chunkSize int, repeatsTime bool) []byte {
	var out bytes.Buffer
	extended := func(time uint32) {
		if time >= 0xffffff {
			_ = binary.Write(&out, binary.BigEndian, time)
		}
	}
	left := make([][]byte, len(messages))
	begin := func(i int) {
		m := messages[i]
		out.WriteByte(m.form<<6 | m.id)
		short := binary.BigEndian.AppendUint32(nil, min(m.time, 0xffffff))[1:]
		length := binary.BigEndian.AppendUint32(nil, uint32(len(m.body)))[1:]
		if m.form < 3 {
			out.Write(short)
		}
		if m.form < 2 {
			out.Write(length)
			out.WriteByte(m.kind)
		}
		if m.form == 0 {
			out.Write([]byte{1, 0, 0, 0})
		}
		extended(m.time)
		count := min(len(m.body), chunkSize)
		out.Write(m.body[:count])
		left[i] = m.body[count:]
	}
	// Two neighbours are on their way at the same time if they can be.
	for i := 0; i < len(messages); i += 2 {
		pair := []int{i}
		begin(i)
		if i+1 < len(messages) {
			if messages[i].id == messages[i+1].id {
				for len(left[i]) > 0 {
					left[i] = proceed(&out, messages[i], left[i], chunkSize, repeatsTime)
				}
			}
			begin(i + 1)
			pair = append(pair, i+1)
		}
		for slices.ContainsFunc(pair, func(p int) bool { return len(left[p]) > 0 }) {
			for _, p := range pair {
				if len(left[p]) > 0 {
					left[p] = proceed(&out, messages[p], left[p], chunkSize, repeatsTime)
				}
			}
		}
	}
	return out.Bytes()
}

func proceed(out *bytes.Buffer, m message, left []byte, chunkSize int, repeatsTime bool) []byte {
	out.WriteByte(3<<6 | m.id)
	if m.time >= 0xffffff && repeatsTime {
		_ = binary.Write(out, binary.BigEndian, m.time)
	}
	count := min(len(left), chunkSize)
	out.Write(left[:count])
	return left[count:]
}

func randomMessages(random *rand.Rand) []message {
	last := map[byte]message{}
	messages := make([]message, 0, 60)
	for range cap(messages) {
		m := message{id: byte(3 + random.IntN(4)), kind: []byte{messageAudio, messageVideo}[random.IntN(2)]}
		m.time = []uint32{0, 40, 0xfffffe, 0xffffff, 0x1234567}[random.IntN(5)]
		m.body = make([]byte, random.IntN(700))
		for i := range m.body {
			m.body[i] = byte(random.Uint32())
		}
		if before, ok := last[m.id]; ok {
			m.form = byte(random.IntN(4))
			if m.form >= 2 {
				m.kind, m.body = before.kind, m.body[:min(len(m.body), len(before.body))]
				m.body = append(m.body, before.body[len(m.body):]...)
			}
			if m.form == 3 {
				m.time = before.time
			}
		}
		last[m.id] = m
		messages = append(messages, m)
	}
	return messages
}

// flusher makes a connection for the library out of a reader.
type flusher struct {
	io.Reader
	io.Writer
}

func (flusher) Flush() error { return nil }

// The guard has to find the same messages as the library, or somebody could show
// each of them something else.
func TestGuardReadsLikeTheLibrary(t *testing.T) {
	for seed := range uint64(300) {
		random := rand.New(rand.NewPCG(seed, 1)) //nolint:gosec // the same each time
		messages := randomMessages(random)
		chunkSize := defaultChunkSize
		var data []byte
		if random.IntN(2) == 0 {
			chunkSize = 1 + random.IntN(400)
			size := binary.BigEndian.AppendUint32(nil, uint32(chunkSize))
			data = session([]message{{id: 2, kind: messageSetChunkSize, body: size}}, defaultChunkSize, true)
		}
		data = append(data, session(messages, chunkSize, random.IntN(2) == 0)...)
		// Where the time may be left out, only what comes next shows whether it was.
		last := message{id: 7, kind: messageAudio, body: []byte("the end")}
		data = append(data, session([]message{last}, chunkSize, true)...)
		messages = append(messages, last)

		var reader io.Reader = bytes.NewReader(data)
		if random.IntN(2) == 0 {
			reader = iotest.OneByteReader(reader)
		}
		g := published(reader)
		c := rtmp.NewConn(flusher{Reader: bufio.NewReader(g), Writer: io.Discard})
		var got []string
		c.HandleEvent = func(kind uint8, body []byte) (bool, error) {
			got = append(got, string(kind)+string(body))
			return true, nil
		}
		_, err := c.ReadTag()
		if g.refusal != nil || !errors.Is(err, io.EOF) {
			t.Fatalf("seed %d: refused with %v after %d messages, %v", seed, g.refusal, len(got), err)
		}
		if g.current != nil || len(g.pending) > 0 {
			t.Fatalf("seed %d: the guard is in the middle of something", seed)
		}
		want := make([]string, len(messages))
		for i, m := range messages {
			want[i] = string(m.kind) + string(m.body)
		}
		// Which of two neighbours ends first depends on their sizes.
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("seed %d: the library read %d messages of %d", seed, len(got), len(want))
		}
	}
}

func command(values ...any) []byte { return flvio.FillAMF0ValsMalloc(values) }

func TestGuardRefuses(t *testing.T) {
	nested := bytes.Repeat([]byte{10, 0, 0, 0, 1}, 3000)
	deepObjects := bytes.Repeat([]byte{3, 0, 1, 'a'}, 3000)
	header := func(id, kind byte, length int) []byte {
		size := binary.BigEndian.AppendUint32(nil, uint32(length))[1:]
		return slices.Concat([]byte{id, 0, 0, 0}, size, []byte{kind, 0, 0, 0, 0})
	}
	one := func(kind byte, body []byte) []byte {
		return session([]message{{id: 3, kind: kind, body: body}}, defaultChunkSize, true)
	}
	var many []byte
	for id := byte(3); id < 19; id++ {
		many = append(many, one(messageCommandAMF0, nil)[:0]...)
		many = append(many, header(id, messageCommandAMF0, maxMessageBeforePublish)...)
		many = append(many, make([]byte, defaultChunkSize)...)
	}

	for name, test := range map[string]struct {
		data        []byte
		isPublished bool
		want        error
	}{
		"lists in lists":                  {one(messageCommandAMF0, nested), false, errTooManyValues},
		"objects in objects":              {one(messageDataAMF0, deepObjects), true, errTooManyValues},
		"a list that says it is long":     {one(messageDataAMF0, []byte{10, 0, 1, 0, 0}), true, errTooManyValues},
		"many small values":               {one(messageDataAMF0, bytes.Repeat([]byte{5}, maxValues+1)), true, errTooManyValues},
		"the newer format":                {one(messageCommandAMF3, []byte{9, 1}), false, errNotSupported},
		"lists behind the newer format":   {one(messageCommandAMF3, append([]byte{0}, nested...)), true, errTooManyValues},
		"a message with messages in it":   {one(messageAggregate, make([]byte, 100)), true, errNotSupported},
		"a large command at first":        {header(3, messageCommandAMF0, maxMessageBeforePublish+1), false, errMessageTooLarge},
		"a large picture at first":        {header(3, messageVideo, maxVideoMessage), false, errMessageTooLarge},
		"many messages at once":           {many, false, errMessageTooLarge},
		"a picture that is too large":     {header(3, messageVideo, maxVideoMessage+1), true, errMessageTooLarge},
		"sound that is too large":         {header(3, messageAudio, maxAudioMessage+1), true, errMessageTooLarge},
		"chunks of nothing":               {one(messageSetChunkSize, make([]byte, 4)), true, errBadChunk},
		"a header that needs one before":  {[]byte{3<<6 | 3}, true, errBadChunk},
		"commands without publishing any": {bytes.Repeat(one(messageCommandAMF0, command("connect")), maxBytesBeforePublish/10), false, errMessageTooLarge},
	} {
		g := published(bytes.NewReader(test.data))
		g.isPublished = test.isPublished
		if _, err := io.Copy(io.Discard, g); !errors.Is(err, test.want) {
			t.Errorf("%s: %v, want %v", name, err, test.want)
		}
		if _, err := g.Read(make([]byte, 1)); !errors.Is(err, test.want) {
			t.Errorf("%s: reads on with %v", name, err)
		}
	}
}

func TestGuardKnowsWhenSoftwarePublishes(t *testing.T) {
	greeted := 0
	picture := make([]byte, 200<<10)
	data := slices.Concat(make([]byte, handshakeBytes),
		session([]message{
			{id: 3, kind: messageCommandAMF0, body: command("connect", 1, flvio.AMFMap{{K: "app", V: "live"}, {K: "tcUrl", V: strings.Repeat("x", 300)}})},
			{id: 3, kind: messageCommandAMF0, body: command("createStream", 2, nil)},
			{id: 3, kind: messageCommandAMF0, body: command("publish", 3, nil, "key", "live")},
			{id: 4, kind: messageDataAMF0, body: command("@setDataFrame", "onMetaData", flvio.AMFMap{{K: "width", V: 1920}})},
		}, defaultChunkSize, true),
		session([]message{{id: 6, kind: messageVideo, body: picture}}, defaultChunkSize, true))
	g := newGuard(replay{Reader: bytes.NewReader(data)}, func() { greeted++ })
	if _, err := io.Copy(io.Discard, g); err != nil {
		t.Errorf("refused: %v", err)
	}
	if greeted != 1 {
		t.Errorf("published %d times", greeted)
	}
}

func FuzzGuard(f *testing.F) {
	f.Add(session(randomMessages(rand.New(rand.NewPCG(1, 1))), defaultChunkSize, true)) //nolint:gosec // the same each time
	f.Add([]byte{3, 0, 0, 0, 0, 0, 5, 20, 0, 0, 0, 0, 10, 0, 0, 0, 1})
	f.Fuzz(func(t *testing.T, data []byte) {
		g := published(bytes.NewReader(data))
		c := rtmp.NewConn(flusher{Reader: bufio.NewReader(g), Writer: io.Discard})
		for {
			if _, err := c.ReadTag(); err != nil {
				break
			}
		}
		if g.held > maxHeld && g.refusal == nil {
			t.Errorf("holds %d bytes", g.held)
		}
	})
}

// Whoever says nothing must not take all the places, nor panic the server.
func TestGreetingsHaveAnEnd(t *testing.T) {
	s := &Service{}
	from := func(address string) net.Conn { return addressed{address: address} }
	var leaves []func()
	greet := func(address string, want bool) {
		t.Helper()
		leave, ok := s.greet(from(address), networkOf(from(address)))
		if ok != want {
			t.Fatalf("%s, with %d there: %v", address, len(leaves), ok)
		}
		if ok {
			leaves = append(leaves, leave)
		}
	}
	for range maxGreetingsPerAddress {
		greet("203.0.113.7:1", true)
	}
	greet("203.0.113.7:2", false)
	greet("203.0.113.8:1", true)
	for len(leaves) < maxGreetings {
		greet("172.17.0.1:1", true)
	}
	greet("203.0.113.9:1", false)
	for _, leave := range leaves {
		leave()
		leave()
	}
	if s.greetings != 0 || len(s.greeting) != 0 {
		t.Errorf("%d are left, %v", s.greetings, s.greeting)
	}
}

type addressed struct {
	net.Conn
	address string
}

func (a addressed) RemoteAddr() net.Addr {
	address, _ := net.ResolveTCPAddr("tcp", a.address)
	return address
}

func TestPanicEndsOnlyItsConnection(t *testing.T) {
	s := &Service{}
	srv := rtmp.NewServer()
	srv.OnNewConn = func(*rtmp.Conn) { panic("as a fault in the library would") }
	conn := newConn(t)
	s.receive(srv, conn)
	if err := conn.SetDeadline(time.Now()); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("the connection is still open: %v", err)
	}
	if s.greetings != 0 {
		t.Error("it is still counted")
	}
}

func TestMetadataWithoutEnd(t *testing.T) {
	c := rtmp.NewConn(flusher{Reader: bytes.NewReader(nil), Writer: io.Discard})
	in := newInbound(c, newConn(t), "key")
	for range 100 {
		c.LogTagEvent(true, flvio.Tag{Type: flvio.TAG_AMF0})
	}
	if len(in.metadata) != maxMetadata {
		t.Errorf("kept %d", len(in.metadata))
	}
}

// hugePackets is software that sends more than a stream can be.
type hugePackets struct{ sent int }

func (h *hugePackets) ReadPacket() (av.Packet, error) {
	h.sent++
	return av.Packet{Type: av.H264, Data: make([]byte, 4<<20)}, nil
}

func TestReadAheadHasALimit(t *testing.T) {
	packets := &hugePackets{}
	in := &inbound{conn: newConn(t), packets: packets}
	if err := in.readAhead(); err != nil {
		t.Fatal(err)
	}
	if packets.sent > maxAheadBytes>>22 {
		t.Errorf("read %d packets ahead", packets.sent)
	}
}
