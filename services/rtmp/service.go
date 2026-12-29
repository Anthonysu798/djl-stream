// Package rtmp is the inbound RTMP ingest service. It listens on the
// configured RTMP port, authenticates incoming streams against the
// configured stream keys, and pipes the FLV-muxed bytes to the stream
// service via callbacks supplied to Start.
//
// The stream service holds a *Service and calls Start(...) once at
// startup; admin handlers hold one to force-disconnect via Disconnect().
package rtmp

import (
	"errors"
	"net"
	"sync"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
)

// Service owns the RTMP listener. Its Slot is that of the server's own stream.
// Construct with New() and start with Start(...).
type Service struct {
	Slot

	// mu guards listener, closed, refusals, waiting and greetings.
	mu sync.Mutex

	// listener accepts inbound connections. Set by Start, closed by Stop.
	listener net.Listener
	closed   bool

	// refusals remembers wrong stream keys.
	refusals refusals

	// channels has the slots of everybody else. Nil while there are none.
	channels Channels

	// waiting counts the software of channels that is connected and has not sent
	// any video yet, by address.
	waiting map[string]int

	// greetings are the connections that did not say yet what they want to publish,
	// by address. Those whose address says nothing are together under an empty one.
	greetings map[string]greetings
	// maxGreetings is lower in tests.
	maxGreetings int

	// configRepository is consulted at listener bind for the RTMP port and at
	// connect time for the list of valid stream keys.
	configRepository models.EngineConfig

	// isProxy tells who has to say whom a connection is for. Nil for nobody.
	isProxy func(net.IP) bool

	// cfg supplies the optional temporary stream key override set at
	// startup via the --streamkey CLI flag.
	cfg *config.Config
}

// ErrUnknownStreamKey is returned for a stream key that nobody has.
var ErrUnknownStreamKey = errors.New("there is no such stream key")

// Channels are the streams next to the server's own.
type Channels interface {
	// Admit returns where a connection with this stream key from an address goes
	// on the air. It
	// returns ErrUnknownStreamKey for a key that nobody has, and another error
	// when the channel can't go live now. leave has to be called once the
	// connection is off the air, however far it got.
	Admit(streamKey, address string) (slot *Slot, leave func(), err error)
}

// SetChannels lets channels go live too. It has to be called before Start.
func (s *Service) SetChannels(channels Channels) {
	s.channels = channels
}

// Deps is the explicit dependency contract for the RTMP service.
type Deps struct {
	ConfigRepository models.EngineConfig
	Config           *config.Config
	// IsProxy tells whether an address is that of a proxy. Those have to send the
	// PROXY protocol, and nobody else can. Without it there is no proxy.
	IsProxy func(net.IP) bool
}

// New constructs an idle RTMP service. Call Start(...) to bind the
// listener and begin accepting connections.
func New(deps Deps) *Service {
	return &Service{Slot: Slot{name: models.MainChannelHandle}, configRepository: deps.ConfigRepository, cfg: deps.Config, isProxy: deps.IsProxy}
}
