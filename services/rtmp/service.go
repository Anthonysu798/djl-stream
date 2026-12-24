// Package rtmp is the inbound RTMP ingest service. It listens on the
// configured RTMP port, authenticates incoming streams against the
// configured stream keys, and pipes the FLV-muxed bytes to the stream
// service via callbacks supplied to Start.
//
// The stream service holds a *Service and calls Start(...) once at
// startup; admin handlers hold one to force-disconnect via Disconnect().
package rtmp

import (
	"io"
	"net"
	"sync"
	"time"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
)

// Service owns the RTMP listener and the single in-flight inbound
// connection (RTMP allows one broadcaster at a time). Construct with
// New() and start with Start(...).
type Service struct {
	// mu guards listener, stopped, broadcaster, pipe, held, ignored and
	// refusals.
	mu sync.Mutex

	// listener accepts inbound connections. Set by Start, closed by Stop.
	listener net.Listener
	stopped  bool

	// broadcaster is the connection that is on the air, nil while there is
	// none. Holding it is what makes a broadcaster the only one, and lets
	// Disconnect() force-close it.
	broadcaster *inbound

	// pipe is the write end of the FLV bytestream handed to the stream
	// service via setStreamAsConnected. Closed on disconnect.
	pipe *io.PipeWriter

	// held has the stream keys that can't go live for now, and when each was
	// last used. ignored are the connections that use one anyway.
	held    map[string]time.Time
	ignored map[*inbound]struct{}

	// refusals remembers broadcasts that were turned away.
	refusals refusals

	// setStreamAsConnected is invoked once per connection when its video starts
	// to arrive. An error refuses the broadcast. Set by Start.
	setStreamAsConnected func(*Broadcast) error

	// setBroadcaster is invoked when the inbound onMetaData arrives with
	// the parsed broadcaster details. Set by Start.
	setBroadcaster func(models.Broadcaster)

	// configRepository is consulted at listener bind for the RTMP port and at
	// connect time for the list of valid stream keys.
	configRepository models.EngineConfig

	// cfg supplies the optional temporary stream key override set at
	// startup via the --streamkey CLI flag.
	cfg *config.Config
}

// Deps is the explicit dependency contract for the RTMP service.
type Deps struct {
	ConfigRepository models.EngineConfig
	Config           *config.Config
}

// New constructs an idle RTMP service. Call Start(...) to bind the
// listener and begin accepting connections.
func New(deps Deps) *Service {
	return &Service{configRepository: deps.ConfigRepository, cfg: deps.Config}
}
