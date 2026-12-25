package stream

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/storage"
	"github.com/Anthonysu798/djl-stream/services/transcoder"
)

// channelFinishLimit is how long the transcoder of a channel may take to write
// the end of its video. It is generous, because every file goes to the object
// storage first, if there is one. Nobody watches over a channel the way an
// operator does over the server's own stream.
const channelFinishLimit = time.Minute

// ChannelDeps are what the stream of a channel needs.
type ChannelDeps struct {
	ChannelID string
	// Folder is where everything is written, within the ChannelsDirectory of the
	// configuration. No other stream may have used it.
	Folder string
	// Slot is where the broadcasting software of the channel comes in.
	Slot             *rtmp.Slot
	Announcements    Announcements
	ConfigRepository configrepository.ConfigRepository
	// Config is that of the server.
	Config *config.Config
}

// NewChannel constructs the stream of a channel, with the video settings of the
// server and nothing else in common with its stream. It is used with Open,
// Connect, End and Close, instead of Start and Stop.
func NewChannel(deps ChannelDeps) *Service {
	cfg := deps.Config.ForChannel(deps.Folder)
	return &Service{
		isChannel:       true,
		stats:           &models.Stats{},
		stopStatsTimers: func() {},
		fileWriter: transcoder.NewFileWriterReceiverService(cfg, func(err error) {
			// The software connects again. Without this it would go on sending
			// for nobody.
			log.Errorln("The video of a channel can't be received anymore:", err)
			deps.Slot.Disconnect()
		}),
		announcements:    deps.Announcements,
		configRepository: deps.ConfigRepository,
		cfg:              cfg,
		location:         storage.ChannelLocation(cfg.HLSDirectory, deps.ChannelID, deps.Folder),
		engine:           channelEngine{deps.Slot},
	}
}

// channelEngine transcodes in this process, like localStreamEngine. It has no
// listener, because the software of every channel connects to that of the
// server.
type channelEngine struct {
	slot *rtmp.Slot
}

func (e channelEngine) Start() error { return nil }

// Stop leaves the slot alone. It is that of the channel, and the next stream
// may be in it already.
func (e channelEngine) Stop() error { return nil }

func (e channelEngine) Hold(streamKey string) { e.slot.Hold(streamKey) }

// Open makes the folders of the channel and gets ready for its transcoder.
func (s *Service) Open() error {
	for _, directory := range []string{s.cfg.HLSDirectory, s.cfg.TempDir} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return fmt.Errorf("unable to make a folder for the stream: %w", err)
		}
	}
	return s.fileWriter.SetupFileWriterReceiverService(&s.handler)
}

// Connect puts a connection of broadcasting software on the air, or lets it
// carry on the stream that waits for it. An error means that the broadcast must
// be refused.
func (s *Service) Connect(inbound *rtmp.Broadcast) error {
	return s.setStreamAsConnected(inbound)
}

// HLSDirectory is where the video is.
func (s *Service) HLSDirectory() string { return s.cfg.HLSDirectory }

// PicturesDirectory is where the thumbnail is.
func (s *Service) PicturesDirectory() string { return s.cfg.TempDir }

// UpdateThumbnail makes a picture of the newest video of the best quality. See
// transcoder.UpdateThumbnail for previous and what it returns.
func (s *Service) UpdateThumbnail(ctx context.Context, previous string) (string, error) {
	broadcast := s.GetCurrentBroadcast()
	if broadcast == nil {
		return previous, nil
	}
	index, _ := s.configRepository.FindHighestVideoQualityIndex(broadcast.OutputSettings)
	return transcoder.UpdateThumbnail(ctx, s.cfg, s.configRepository, index, previous)
}

// Reconnecting reports whether the stream waits for its broadcaster.
func (s *Service) Reconnecting() bool {
	s.statsMu.RLock()
	defer s.statsMu.RUnlock()
	return s.reconnecting.active
}

// Close takes the stream offline, if it isn't, and removes everything that was
// written for it. The service can't be used after that. A stream that is on the
// air only ends once its connection was ended.
func (s *Service) Close(ctx context.Context) {
	s.Stop(ctx)
	s.fileWriter.Close()

	directory := filepath.Dir(s.cfg.HLSDirectory)
	if remote, ok := s.handler.Storage().(interface{ RemoveAll() error }); ok && !finishes(ctx, remote.RemoveAll) {
		// The folder without its video says that there is still something to
		// clean up. See RemoveLeftover.
		if err := errors.Join(os.RemoveAll(s.cfg.HLSDirectory), os.RemoveAll(s.cfg.TempDir)); err != nil {
			log.Errorln("unable to remove the video of a channel:", err)
		}
		return
	}
	if err := os.RemoveAll(directory); err != nil {
		log.Errorln("unable to remove the video of a channel:", err)
	}
}

// finishes reports whether do succeeds before ctx ends.
func finishes(ctx context.Context, do func() error) bool {
	done := make(chan error, 1)
	go func() { done <- do() }()
	select {
	case err := <-done:
		if err != nil {
			log.Warnln("unable to remove the video of a channel from the object storage:", err)
		}
		return err == nil
	case <-ctx.Done():
		return false
	}
}

// RemoveLeftover removes what is left in a folder within ChannelsDirectory after
// the server ended without closing the stream in it.
func RemoveLeftover(ctx context.Context, cfg *config.Config, configRepository models.EngineConfig, folder string) error {
	channel := cfg.ForChannel(folder)
	if err := errors.Join(os.RemoveAll(channel.HLSDirectory), os.RemoveAll(channel.TempDir)); err != nil {
		return err
	}
	if configRepository.GetS3Config().Enabled {
		remote := storage.NewS3Storage(configRepository, storage.ChannelLocation(channel.HLSDirectory, "", folder))
		if err := remote.Setup(); err != nil {
			return err
		}
		if !finishes(ctx, remote.RemoveAll) {
			return errors.New("the object storage can't be cleaned up now")
		}
	}
	return os.RemoveAll(filepath.Dir(channel.HLSDirectory))
}
