package rtmp

import (
	"errors"
	"net"
	"sync/atomic"
	"time"

	"github.com/nareix/joy5/av"
	"github.com/nareix/joy5/format/flv/flvio"
	"github.com/nareix/joy5/format/rtmp"
	log "github.com/sirupsen/logrus"
)

const (
	// readTimeout is how long the broadcaster can be silent before the
	// connection counts as lost.
	readTimeout = 10 * time.Second

	// takeOverSilence is how long the broadcaster has to be silent before a new
	// connection with the same stream key replaces it. Software that lost its
	// network is often back long before readTimeout.
	takeOverSilence = 3 * time.Second

	// readAheadVideo and readAheadLimit end the search for an audio track, in
	// time of the video and in time that passed.
	readAheadVideo = 2 * time.Second
	readAheadLimit = 5 * time.Second
)

// The RTMP messages that carry a command, and the commands with which
// broadcasting software says that it is done. Some send only one of them.
const (
	messageCommandAMF0 = 20
	messageCommandAMF3 = 17
)

var endCommands = map[string]bool{"FCUnpublish": true, "closeStream": true, "deleteStream": true}

var errEndedBySoftware = errors.New("the broadcasting software ended the stream")

// packetReader is the slice of the RTMP connection that packets come from.
type packetReader interface {
	ReadPacket() (av.Packet, error)
}

// inbound reads one connection from broadcasting software.
type inbound struct {
	conn      net.Conn
	packets   packetReader
	broadcast Broadcast

	// ahead holds the packets that readAhead took and nobody has read yet.
	ahead    []av.Packet
	hasVideo bool

	// needsFrame makes readAhead go on until there is a picture, and not only the
	// announcement of video. hasFrame is set then. Only channels need it, which
	// must not take one of the places on the server with nothing to show.
	needsFrame, hasFrame bool

	// onVideoKnown is called once it is known whether there is video, or when
	// that doesn't matter anymore. It can be nil.
	onVideoKnown func()

	// metadata keeps the description of the video until the broadcast is live.
	// onMetadata is told about later ones.
	metadata   []flvio.Tag
	onMetadata func(flvio.Tag)

	// stopped is set once the software said that it is done. Only for the
	// goroutine that reads.
	stopped bool

	// lastPacket is when the last packet arrived, in Unix nanoseconds.
	lastPacket atomic.Int64
}

func newInbound(c *rtmp.Conn, conn net.Conn, streamKey string) *inbound {
	in := &inbound{conn: conn, packets: c}
	in.broadcast.StreamKey = streamKey
	in.broadcast.Address = hostOf(conn)
	in.lastPacket.Store(time.Now().UnixNano())

	c.LogTagEvent = func(_ bool, t flvio.Tag) {
		// It says nothing anymore about a stream that was ended.
		if t.Type != flvio.TAG_AMF0 || in.broadcast.EndReason() != StillConnected {
			return
		}
		log.Tracef("%+v\n", t.DebugFields())
		if in.onMetadata != nil {
			in.onMetadata(t)
			return
		}
		// Only the latest matter, and they can come without an end.
		if len(in.metadata) >= maxMetadata {
			in.metadata = in.metadata[1:]
		}
		in.metadata = append(in.metadata, t)
	}
	c.HandleEvent = in.handleMessage
	return in
}

// handleMessage notices when the software says that it is done.
func (in *inbound) handleMessage(messageType uint8, data []byte) (bool, error) {
	if messageType != messageCommandAMF0 && messageType != messageCommandAMF3 {
		return false, nil
	}
	values, err := flvio.ParseAMFVals(data, messageType == messageCommandAMF3)
	if err != nil || len(values) == 0 {
		// The reader of the connection reports what it can't use.
		return false, nil //nolint:nilerr
	}
	if name, _ := values[0].(string); !endCommands[name] {
		return false, nil
	}
	in.broadcast.End(EndedBySoftware)
	return true, errEndedBySoftware
}

// announce passes on the description of the video, now and when it changes.
func (in *inbound) announce(onMetadata func(flvio.Tag)) {
	for _, tag := range in.metadata {
		onMetadata(tag)
	}
	in.metadata = nil
	in.onMetadata = onMetadata
}

// stopWaiting reports that nobody waits for the first video anymore.
func (in *inbound) stopWaiting() {
	if in.onVideoKnown != nil {
		in.onVideoKnown()
		in.onVideoKnown = nil
	}
}

// readAhead reads until it is known whether there is video and audio. What it
// read is handed out by ReadPacket again.
func (in *inbound) readAhead() error {
	started, size := time.Now(), 0
	firstFrame := time.Duration(-1)

	for !in.hasVideo || !in.broadcast.HasAudio || (in.needsFrame && !in.hasFrame) {
		if err := in.conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			log.Debugln(err)
		}
		pkt, err := in.receive()
		if err != nil {
			return err
		}
		in.ahead = append(in.ahead, pkt)

		switch pkt.Type {
		case av.H264DecoderConfig:
			in.hasVideo = true
		case av.AACDecoderConfig:
			in.broadcast.HasAudio = true
		case av.H264, av.AAC:
			in.hasFrame = in.hasFrame || pkt.Type == av.H264
			if firstFrame < 0 {
				firstFrame = pkt.Time
			}
			if pkt.Time-firstFrame >= readAheadVideo {
				return nil
			}
		}
		size += len(pkt.Data)
		if time.Since(started) >= readAheadLimit || size >= maxAheadBytes {
			return nil
		}
	}
	return nil
}

// ReadPacket returns the next packet of the connection.
func (in *inbound) ReadPacket() (av.Packet, error) {
	if len(in.ahead) > 0 {
		pkt := in.ahead[0]
		in.ahead = in.ahead[1:]
		if len(in.ahead) == 0 {
			// Lets go of all that was read ahead.
			in.ahead = nil
		}
		return pkt, nil
	}
	return in.receive()
}

func (in *inbound) receive() (av.Packet, error) {
	pkt, err := in.packets.ReadPacket()
	if err != nil {
		in.stopped = in.stopped || errors.Is(err, errEndedBySoftware)
		in.broadcast.End(ConnectionLost)
		return pkt, err
	}
	in.lastPacket.Store(time.Now().UnixNano())
	return pkt, nil
}

func (in *inbound) silentFor() time.Duration {
	return time.Since(time.Unix(0, in.lastPacket.Load()))
}
