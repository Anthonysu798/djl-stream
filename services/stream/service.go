// Package stream is the live-streaming lifecycle service: stream connect /
// disconnect handling, viewer stats, status reporting, storage provider
// setup, and the offline content state. It owns the state that used to
// live as package-level globals in the legacy `core` package; that package
// now exists only as a thin backward-compatibility shim that delegates
// here.
package stream

import (
	"context"
	"sync"
	"time"

	"github.com/nareix/joy5/av"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/activitypub"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/geoip"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/transcoder"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
	"github.com/Anthonysu798/djl-stream/yp"
)

// activeViewerPurgeTimeout is the silence-window after which a viewer is
// dropped from the active set.
const activeViewerPurgeTimeout = 15 * time.Second

// Service is the stream subsystem. Construct one in main.go with New(),
// register it with the legacy core compat shim via core.Init(svc), then
// call Start(ctx) to bring up the storage, transcoder, RTMP listener and
// associated infrastructure.
type Service struct {
	// stats owns viewer-count, connect timing, etc. statsMu guards the
	// stats fields that are touched from goroutines (viewer-set updates,
	// chat-client removal).
	stats   *models.Stats
	statsMu sync.RWMutex

	// reconnecting is true from the moment the connection of the broadcaster is
	// lost until there is new video or the stream ends. Under statsMu.
	reconnecting reconnecting

	// lastInterruption is when a stream last had video again after a lost
	// connection. Under statsMu.
	lastInterruption time.Time

	// storage is the active HLS storage provider (local filesystem or S3).
	storage models.StorageProvider

	// connectMu lets one inbound broadcast at a time go live. It is held while
	// an earlier one ends, which can take long.
	connectMu sync.Mutex

	// localMu guards localBroadcast, what its fields say about waiting, and
	// stopping. It is never held for long.
	localMu sync.Mutex

	// localBroadcast is the latest broadcast of the in-process engine. It can
	// have ended.
	localBroadcast *localBroadcast

	// stopping refuses new broadcasts once Stop was called.
	stopping bool

	// yp talks to the DJL Stream directory.
	yp *yp.YP

	// broadcastMu guards broadcaster and currentBroadcast, which the status
	// APIs read while a stream comes and goes.
	broadcastMu sync.RWMutex

	// broadcaster carries the metadata of the currently-connected RTMP
	// source. Nil between streams.
	broadcaster *models.Broadcaster

	// currentBroadcast holds the in-flight broadcast settings (latency
	// level, output variants) captured at stream-connect time.
	currentBroadcast *models.CurrentBroadcast

	// offlineCleanupTimer fires once N minutes after a stream goes
	// offline to wipe HLS content. stopOnlineCleanup ends the pruning of old
	// segments that runs every minute while a stream is up.
	offlineCleanupTimer *time.Timer
	stopOnlineCleanup   func()

	// onlineTimerCancelFunc cancels the delayed live-notification
	// dispatcher when a stream ends before the notification fires.
	onlineTimerCancelFunc context.CancelFunc

	// lastNotified is the last time we sent the live-going-online
	// notification; used to debounce re-notifications when a stream
	// flaps.
	lastNotified *time.Time

	// HLS transcoder plumbing. handler routes finished playlists/segments
	// to the storage provider; fileWriter feeds the transcoder's output
	// into handler.
	handler    transcoder.HLSHandler
	fileWriter *transcoder.FileWriterReceiverService

	// geoIPClient performs the asynchronous viewer-geolocation lookup.
	geoIPClient *geoip.Client

	// rtmp is the inbound RTMP ingest service. Start hands it
	// stream-lifecycle callbacks; admin disconnect goes through it too.
	rtmp *rtmp.Service

	// activitypub is the federation subsystem; the stream service uses
	// it to broadcast go-live notifications to followers when a stream
	// starts.
	activitypub *activitypub.Service

	// webhooks dispatches stream-status events (started/stopped) to
	// user-configured HTTP destinations.
	webhooks *webhooks.Service

	// chat is the websocket chat server; the stream service tells it
	// when a stream starts/ends so it can send the appropriate
	// system-message announcements.
	chat *chat.Service

	// datastore is the database handle the stream service hands to the
	// notifications subsystem when dispatching delayed go-live pushes.
	datastore *datastore.Datastore

	// configRepository provides all server settings used during stream
	// lifecycle (latency level, output variants, stream keys, …).
	configRepository configrepository.ConfigRepository

	// cfg holds runtime configuration values (HLS storage scratch dirs,
	// debug flag) shared with transcoder/thumbnail children spawned by
	// the stream lifecycle.
	cfg *config.Config

	// recorder keeps the stream as a file. Nil when nothing does.
	recorder Recorder

	// engine drives broadcaster ingest + transcoding. The local engine runs
	// it in-process; lifecycle is reported back via the StreamEvents methods.
	engine StreamEngine
}

// Deps is the explicit-dependency contract the service requires at
// construction time.
type Deps struct {
	Rtmp             *rtmp.Service
	Activitypub      *activitypub.Service
	Webhooks         *webhooks.Service
	Chat             *chat.Service
	YP               *yp.YP
	Datastore        *datastore.Datastore
	ConfigRepository configrepository.ConfigRepository
	Config           *config.Config
	// Recorder is optional.
	Recorder Recorder
}

// Recorder gets the video of a stream as it arrives. None of its methods may
// wait for anything.
type Recorder interface {
	// Connect reports a broadcaster, for a new stream or for one that goes on
	// after a lost connection. The function it returns gets the packets.
	Connect(continues, hasAudio bool) func(av.Packet)
	// End reports that the stream has ended.
	End()
}

// New constructs an idle stream Service. Call Start(ctx) to bring up the
// storage backend, transcoder, RTMP listener, and associated lifecycle.
func New(deps Deps) *Service {
	s := &Service{
		geoIPClient:      geoip.NewClient(),
		fileWriter:       transcoder.NewFileWriterReceiverService(deps.Config),
		rtmp:             deps.Rtmp,
		activitypub:      deps.Activitypub,
		webhooks:         deps.Webhooks,
		chat:             deps.Chat,
		yp:               deps.YP,
		datastore:        deps.Datastore,
		configRepository: deps.ConfigRepository,
		cfg:              deps.Config,
		recorder:         deps.Recorder,
	}
	// The local engine binds the in-process RTMP listener and routes inbound
	// connections back through the service's StreamEvents handlers.
	s.engine = &localStreamEngine{
		rtmp:          deps.Rtmp,
		onConnect:     s.setStreamAsConnected,
		onBroadcaster: s.BroadcasterSet,
	}
	return s
}
