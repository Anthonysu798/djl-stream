package stream

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/teris-io/shortid"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/notifications"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/storage"
	"github.com/Anthonysu798/djl-stream/services/transcoder"
	"github.com/Anthonysu798/djl-stream/utils"
)

// transcoderFinishLimit is how long a stopping server lets the transcoder
// write the end of the broadcast.
const transcoderFinishLimit = 2 * time.Second

// Start brings up the storage backend, transcoder, RTMP listener, chat,
// webhooks, and the directory/notification subsystems. Must be called
// exactly once after New().
func (s *Service) Start(_ context.Context) error {
	if err := s.resetDirectories(); err != nil {
		return err
	}

	if err := s.configRepository.VerifySettings(s.cfg.TemporaryStreamKey); err != nil {
		log.Error(err)
		return err
	}

	if err := s.setupStats(); err != nil {
		log.Error("failed to setup the stats")
		return err
	}

	// The HLS handler takes the written HLS playlists and segments and
	// makes storage decisions.
	if err := s.setupStorage(); err != nil {
		log.Errorln("Broadcasts are refused until the storage settings are corrected in the admin:", err)
		// The offline page still needs somewhere to keep its video.
		if err := s.useStorage(storage.NewLocalStorage(s.configRepository)); err != nil {
			return err
		}
	}

	s.fileWriter.SetupFileWriterReceiverService(&s.handler)

	if err := s.createInitialOfflineState(); err != nil {
		log.Error("failed to create the initial offline state")
		return err
	}

	if err := s.chat.Start(); err != nil {
		log.Errorln(err)
	}

	// Begin accepting an inbound broadcast through the stream engine. The
	// local engine binds the in-process RTMP listener; lifecycle is reported
	// back to this service via the StreamEvents methods.
	if err := s.engine.Start(); err != nil {
		return err
	}

	rtmpPort := s.configRepository.GetRTMPPortNumber()
	if rtmpPort != 1935 {
		log.Infof("RTMP is accepting inbound streams on port %d.", rtmpPort)
	}

	s.webhooks.Start()

	return nil
}

// Stop refuses new broadcasts and takes the current one offline. It returns
// when that is done or when ctx ends.
func (s *Service) Stop(ctx context.Context) {
	if err := s.engine.Stop(); err != nil {
		log.Errorln(err)
	}

	// Not connectMu: a reconnect can hold it until the old broadcast has ended.
	s.localMu.Lock()
	s.stopping = true
	current := s.localBroadcast
	s.localMu.Unlock()
	if current == nil {
		return
	}

	s.finishBroadcast(ctx, current)
}

func (s *Service) createInitialOfflineState() error {
	s.transitionToOfflineVideoStreamContent()
	return nil
}

// transitionToOfflineVideoStreamContent overwrites the current stream
// with the offline video stream state only. No live stream HLS segments
// will continue to be referenced.
func (s *Service) transitionToOfflineVideoStreamContent() {
	log.Traceln("Firing transcoder with offline stream state")

	if err := s.transcodeOfflineClip(); err != nil {
		log.Errorln("The offline video is unavailable, and broadcasts may be refused, until this is corrected:", err)
	}

	// Copy the logo to be the thumbnail
	logo := s.configRepository.GetLogoPath()
	dst := filepath.Join(s.cfg.TempDir, "thumbnail.jpg")
	if err := utils.Copy(filepath.Join("data", logo), dst); err != nil {
		log.Warnln(err)
	}

	// Delete the preview Gif
	_ = os.Remove(path.Join(config.DataDirectory, "preview.gif"))
}

func (s *Service) transcodeOfflineClip() error {
	offlineTranscoder, err := transcoder.NewTranscoder(s.cfg, s.configRepository)
	if err != nil {
		return err
	}
	offlineTranscoder.SetIdentifier("offline")
	offlineTranscoder.SetLatencyLevel(models.GetLatencyLevel(4))
	offlineTranscoder.SetIsEvent(true)

	offlineFilePath, err := saveOfflineClipToDisk(s.cfg.TempDir, "offline-v2.ts")
	if err != nil {
		return err
	}

	offlineTranscoder.SetInput(offlineFilePath)
	go func() {
		defer os.Remove(offlineFilePath)
		offlineTranscoder.Start(false)
	}()
	return nil
}

func (s *Service) resetDirectories() error {
	log.Trace("Resetting file directories to a clean slate.")

	// Wipe hls data directory
	if err := utils.CleanupDirectory(config.HLSStoragePath); err != nil {
		return err
	}

	// Remove the previous thumbnail
	logo := s.configRepository.GetLogoPath()
	if utils.DoesFileExists(logo) {
		err := utils.Copy(path.Join("data", logo), filepath.Join(config.DataDirectory, "thumbnail.jpg"))
		if err != nil {
			log.Warnln(err)
		}
	}
	return nil
}

// setStreamAsConnected is the local engine's RTMP on-connect callback. It
// carries on the broadcast that is waiting for this connection, or reports a new
// one online (StreamConnected), and then spins up the in-process transcoder +
// thumbnail generator fed by the inbound RTMP pipe. An error means that nothing
// went live and the broadcast must be refused.
func (s *Service) setStreamAsConnected(inbound *rtmp.Broadcast) error {
	s.connectMu.Lock()
	defer s.connectMu.Unlock()

	// A broadcaster that reconnects can arrive while the transcoder of the old
	// connection is still finishing. End that one first, so it can't take the
	// new one offline or write into its video.
	previous := s.getLocalBroadcast()
	if previous != nil {
		previous.transcoder.Stop()
		<-previous.finished
	}

	liveTranscoder, err := transcoder.NewTranscoder(s.cfg, s.configRepository)
	if err != nil {
		return err
	}

	// From here on Stop ends this broadcast, or it is refused.
	current := newLocalBroadcast(liveTranscoder, inbound)
	continues, err := s.takeOver(current, previous)
	if err != nil {
		return err
	}
	if !continues {
		if err := s.startBroadcast(); err != nil {
			current.close()
			return err
		}
	}

	s.transcode(current, continues)
	return nil
}

// startBroadcast goes live with the video settings of this moment.
func (s *Service) startBroadcast() error {
	return s.StreamConnected(&models.CurrentBroadcast{
		LatencyLevel:   s.configRepository.GetStreamLatencyLevel(),
		OutputSettings: s.configRepository.GetStreamOutputVariants(),
	})
}

// transcode starts writing the video of current. A broadcast that continues
// keeps the settings it went live with, because players know its outputs.
func (s *Service) transcode(current *localBroadcast, continues bool) {
	broadcast := s.GetCurrentBroadcast()

	identifier := shortid.MustGenerate()
	onVideo := func() { s.videoArrived(current) }
	if !continues {
		s.fileWriter.StartBroadcast(identifier, onVideo)
	} else if err := s.fileWriter.ContinueBroadcast(
		identifier, broadcast.LatencyLevel.SegmentCount, segmentsToReturnWith(broadcast.LatencyLevel, s.timeAway()), onVideo,
	); err != nil {
		log.Errorln("unable to carry the video on where the connection was lost. Viewers may have to reload the page:", err)
		s.fileWriter.StartBroadcast(identifier, onVideo)
	}

	selectedThumbnailVideoQualityIndex, isVideoPassthrough := s.configRepository.FindHighestVideoQualityIndex(broadcast.OutputSettings)
	thumbnailGen := transcoder.NewThumbnailGenerator(s.cfg, s.configRepository)
	thumbnailGen.Start(config.HLSStoragePath, selectedThumbnailVideoQualityIndex, isVideoPassthrough)

	current.transcoder.SetIdentifier(identifier)
	current.transcoder.SetOutput(broadcast.LatencyLevel, broadcast.OutputSettings)
	current.transcoder.SetContinues(continues)
	current.transcoder.SetSilentAudio(!current.inbound.HasAudio)
	current.transcoder.SetStdin(current.inbound.Video)
	current.transcoder.TranscoderCompleted = func(err error) {
		waits := s.waitForReconnect(current)
		// Ends the connection that fed this transcoder, and no other.
		_ = current.inbound.Video.Close()
		thumbnailGen.Stop()
		if waits {
			close(current.finished)
			return
		}
		s.StreamDisconnected(err)
		current.close()
	}
	if s.recorder != nil {
		current.inbound.OnPacket = s.recorder.Connect(continues, current.inbound.HasAudio)
	}
	go current.transcoder.Start(true)
}

// StreamConnected records a broadcast going live and runs the always-on
// go-live side effects. Implements StreamEvents; the local engine calls it
// in-process, a remote engine over its signaling channel.
func (s *Service) StreamConnected(broadcast *models.CurrentBroadcast) error {
	if err := s.setupStorage(); err != nil {
		return fmt.Errorf("the storage settings need to be corrected in the admin: %w", err)
	}

	s.setCurrentBroadcast(broadcast)
	s.applyStreamOnline()
	return nil
}

func (s *Service) setCurrentBroadcast(broadcast *models.CurrentBroadcast) {
	s.broadcastMu.Lock()
	defer s.broadcastMu.Unlock()
	s.currentBroadcast = broadcast
}

// applyStreamOnline runs the always-on side effects of a stream going live:
// stats, cleanup/notification timers, and the chat / webhook /
// federation go-live announcements. It deliberately excludes the transcoder
// and thumbnail pipeline (engine work), so a remote engine can drive just
// these reactions through StreamConnected.
func (s *Service) applyStreamOnline() {
	now := utils.NullTime{Time: time.Now(), Valid: true}
	s.statsMu.Lock()
	s.stats.StreamConnected = true
	s.stats.LastDisconnectTime = nil
	s.stats.LastConnectTime = &now
	s.stats.SessionMaxViewerCount = 0
	s.reconnecting = reconnecting{}
	s.statsMu.Unlock()

	s.StopOfflineCleanupTimer()
	s.startOnlineCleanupTimer()

	if s.yp != nil {
		s.yp.Start()
	}

	s.webhooks.SendStreamStatusEvent(models.StreamStarted)

	_ = s.chat.SendSystemAction("Stay tuned, the stream is **starting**!", true)
	s.chat.SendAllWelcomeMessage()

	// Send delayed notification messages.
	s.onlineTimerCancelFunc = s.startLiveStreamNotificationsTimer()

	// Let peer DJL Stream servers refresh their featured-streams listing.
	// Send one Offer immediately so a go-live propagates to followers
	// without waiting for the first periodic tick, then start the ticker
	// to keep the listing fresh for the duration of the stream.
	if s.configRepository.GetFederationEnabled() {
		if err := s.activitypub.SendStreamPing(); err != nil {
			log.Errorf("unable to send immediate go-live stream ping: %v", err)
		}
		s.activitypub.StartStreamPingTicker()
	}
}

// StreamDisconnected records a broadcast ending and clears the in-flight
// broadcast settings. Implements StreamEvents; the local engine calls it when
// the transcoder exits, a remote engine when its stream goes offline.
func (s *Service) StreamDisconnected(_ error) {
	if s.recorder != nil {
		s.recorder.End()
	}
	s.applyStreamOffline()
	s.setCurrentBroadcast(nil)
}

// applyStreamOffline handles the always-on cleanup when a live stream ends.
func (s *Service) applyStreamOffline() {
	_ = s.chat.SendSystemAction("The stream is ending.", true)

	now := utils.NullTime{Time: time.Now(), Valid: true}
	s.fileWriter.EndBroadcast()
	s.statsMu.Lock()
	s.stats.StreamConnected = false
	s.stats.LastDisconnectTime = &now
	s.stats.LastConnectTime = nil
	s.reconnecting = reconnecting{}
	s.statsMu.Unlock()

	s.broadcastMu.Lock()
	s.broadcaster = nil
	s.broadcastMu.Unlock()

	// Stop the federated stream-ping ticker so we don't keep advertising
	// that we are live after the stream has ended, then tell followers we've
	// gone offline so they drop us from the live section of their
	// featured-streams directory immediately instead of waiting for the
	// staleness sweep.
	s.activitypub.StopStreamPingTicker()
	if s.configRepository.GetFederationEnabled() {
		if err := s.activitypub.SendStreamGoingOffline(); err != nil {
			log.Errorf("unable to send stream-offline Leave activity: %v", err)
		}
	}

	s.stopOnlineCleanupTimer()
	if s.onlineTimerCancelFunc != nil {
		s.onlineTimerCancelFunc()
	}
	if s.yp != nil {
		s.yp.Stop()
	}

	// If there is no current broadcast available the previous stream
	// likely failed for some reason. Don't try to append to it. Just
	// transition to offline.
	broadcast := s.GetCurrentBroadcast()
	if broadcast == nil {
		s.transitionToOfflineVideoStreamContent()
		log.Errorln("unexpected nil currentBroadcast")
		return
	}

	s.saveStats()
	s.webhooks.SendStreamStatusEvent(models.StreamStopped)

	if err := s.endBroadcastVideo(broadcast); err != nil {
		log.Errorln("unable to add the offline video to the end of the stream:", err)
	}
	s.StartOfflineCleanupTimer()
}

// endBroadcastVideo ends every output of the broadcast with the offline clip.
func (s *Service) endBroadcastVideo(broadcast *models.CurrentBroadcast) error {
	offlineFilename := "offline-v2.ts"

	offlineFilePath, err := saveOfflineClipToDisk(s.cfg.TempDir, offlineFilename)
	if err != nil {
		return err
	}
	defer os.Remove(offlineFilePath)

	for index := range broadcast.OutputSettings {
		s.makeVariantIndexOffline(index, offlineFilePath, offlineFilename)
	}
	return nil
}

// StartOfflineCleanupTimer fires a cleanup after n minutes being
// disconnected.
func (s *Service) StartOfflineCleanupTimer() {
	s.offlineCleanupTimer = time.AfterFunc(5*time.Minute, s.replaceEndedBroadcast)
}

// replaceEndedBroadcast sets the video to the offline state, unless a new
// broadcast went live in the meantime.
func (s *Service) replaceEndedBroadcast() {
	s.connectMu.Lock()
	defer s.connectMu.Unlock()

	if s.GetCurrentBroadcast() != nil {
		return
	}
	if err := s.resetDirectories(); err != nil {
		log.Errorln(err)
		return
	}
	s.transitionToOfflineVideoStreamContent()
}

// StopOfflineCleanupTimer stops the previous offline cleanup timer.
func (s *Service) StopOfflineCleanupTimer() {
	if s.offlineCleanupTimer != nil {
		s.offlineCleanupTimer.Stop()
	}
}

func (s *Service) startOnlineCleanupTimer() {
	provider := s.storage
	s.stopOnlineCleanup = utils.RunEvery(time.Minute, func() {
		if err := provider.Cleanup(); err != nil {
			log.Errorln(err)
		}
	})
}

func (s *Service) stopOnlineCleanupTimer() {
	if s.stopOnlineCleanup != nil {
		s.stopOnlineCleanup()
	}
}

func (s *Service) startLiveStreamNotificationsTimer() context.CancelFunc {
	// Send delayed notification messages.
	c, cancelFunc := context.WithCancel(context.Background())
	s.onlineTimerCancelFunc = cancelFunc
	go func(c context.Context) {
		select {
		case <-time.After(time.Minute * 2.0):
			if s.lastNotified != nil && time.Since(*s.lastNotified) < 10*time.Minute {
				return
			}

			// Send Fediverse message.
			if s.configRepository.GetFederationEnabled() {
				log.Traceln("Sending Federated Go Live message.")
				if err := s.activitypub.SendLive(); err != nil {
					log.Errorln(err)
				}
			}

			// Send notification to those who have registered for them.
			if notificationService, err := notifications.New(s.datastore, s.configRepository); err != nil {
				log.Errorln(err)
			} else {
				notificationService.Notify()
			}

			now := time.Now()
			s.lastNotified = &now
		case <-c.Done():
		}
	}(c)

	return cancelFunc
}
