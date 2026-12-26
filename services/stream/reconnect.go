package stream

import (
	"context"
	"errors"
	"math"
	"sync/atomic"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/transcoder"
)

// ErrNotLive is returned when there is no stream to end.
var ErrNotLive = errors.New("there is no stream to end")

// localBroadcast is one inbound connection that the in-process engine
// transcodes. A stream that rides out a lost connection is made of several,
// each taking over from the one before.
type localBroadcast struct {
	transcoder *transcoder.Transcoder
	inbound    *rtmp.Broadcast
	started    time.Time

	// hasVideo is set once there is video of this connection to play.
	hasVideo atomic.Bool

	// waiting ends the stream when the broadcaster doesn't return in time. It
	// is nil unless the stream waits. Whoever takes it, under localMu, carries
	// the stream on or takes it offline.
	waiting *time.Timer

	// endRequested keeps the stream from waiting. Under localMu.
	endRequested bool

	// finished is closed when the transcoder has written its last video, and
	// the stream either is offline or waits.
	finished chan struct{}

	// ended is closed when the stream has been taken offline, or when another
	// connection carries it on.
	ended chan struct{}
}

func newLocalBroadcast(liveTranscoder *transcoder.Transcoder, inbound *rtmp.Broadcast) *localBroadcast {
	return &localBroadcast{
		transcoder: liveTranscoder,
		inbound:    inbound,
		started:    time.Now(),
		finished:   make(chan struct{}),
		ended:      make(chan struct{}),
	}
}

// close marks a broadcast that did not wait as over.
func (b *localBroadcast) close() {
	close(b.ended)
	close(b.finished)
}

func (b *localBroadcast) isOver() bool {
	select {
	case <-b.ended:
		return true
	default:
		return false
	}
}

// waitsFor reports whether the stream can go on with this connection. It needs
// localMu.
func (b *localBroadcast) waitsFor(inbound *rtmp.Broadcast) bool {
	return b.waiting != nil && !b.endRequested && b.inbound.StreamKey == inbound.StreamKey
}

// steadyAfter is how long a connection has to last until the stream can wait in
// full again.
const steadyAfter = 10 * time.Second

// reconnecting describes a stream whose broadcaster lost the connection.
type reconnecting struct {
	active bool

	// since is when there was last new video.
	since time.Time

	// countsFrom is when the time to wait began. It outlasts connections that
	// are lost again at once, so that they can't keep a stream up for good.
	countsFrom time.Time

	// deadline is when the stream ends, while no connection has taken over.
	deadline time.Time

	// hasVideo tells whether there is earlier video to play meanwhile.
	hasVideo bool
}

func (s *Service) getLocalBroadcast() *localBroadcast {
	s.localMu.Lock()
	defer s.localMu.Unlock()
	return s.localBroadcast
}

// segmentsToReturnWith is the number of new segments that players see first when
// the broadcaster is back. The first one alone keeps a player going that still
// has video left. One that ran dry would stop again right after it, so it gets a
// few seconds to start with.
func segmentsToReturnWith(latency models.LatencyLevel, away time.Duration) int {
	segment := time.Duration(latency.SecondsPerSegment) * time.Second
	if segment <= 0 || away < 2*segment {
		return 1
	}
	return max(2, int(math.Ceil(5/segment.Seconds())))
}

func (s *Service) timeAway() time.Duration {
	s.statsMu.RLock()
	defer s.statsMu.RUnlock()
	return time.Since(s.reconnecting.since)
}

// takeOver makes current the broadcast that Stop ends. It returns true when
// current carries on the stream of previous, and otherwise after that stream was
// taken offline.
func (s *Service) takeOver(current, previous *localBroadcast) (bool, error) {
	for {
		s.localMu.Lock()
		switch {
		case s.stopping:
			s.localMu.Unlock()
			return false, errors.New("the server is shutting down")

		case current.inbound.EndReason() == rtmp.EndedByServer:
			s.localMu.Unlock()
			return false, errors.New("the stream was ended on the server")

		case previous != nil && previous.waitsFor(current.inbound):
			previous.waiting.Stop()
			previous.waiting = nil
			s.clearDeadline()
			close(previous.ended)
			s.localBroadcast = current
			s.localMu.Unlock()
			log.Infoln("The broadcaster is back. The stream goes on.")
			return true, nil

		case previous == nil || previous.isOver():
			s.localBroadcast = current
			s.localMu.Unlock()
			return false, nil
		}
		s.localMu.Unlock()

		// It waits for another stream key, or is being taken offline.
		s.stopWaiting(previous)
		<-previous.ended
	}
}

func (s *Service) clearDeadline() {
	s.statsMu.Lock()
	defer s.statsMu.Unlock()
	s.reconnecting.deadline = time.Time{}
}

// waitForReconnect keeps the stream up for a while after its connection was
// lost. It returns false when the stream is to end now.
func (s *Service) waitForReconnect(b *localBroadcast) bool {
	limit := s.configRepository.GetReconnectWait()

	switch b.inbound.EndReason() {
	case rtmp.EndedBySoftware, rtmp.EndedByServer:
		return false
	case rtmp.StillConnected:
		// The transcoder failed. When it never got anywhere, it will fail
		// again.
		if !b.hasVideo.Load() {
			return false
		}
	case rtmp.ConnectionLost:
		// A channel that nobody has seen anything of doesn't keep its place among
		// the live ones.
		if s.isChannel && !b.hasVideo.Load() && !s.isPlayable() {
			return false
		}
	}

	s.localMu.Lock()
	defer s.localMu.Unlock()
	if s.stopping || b.endRequested {
		return false
	}

	left := s.markLost(b, limit)
	if left <= 0 {
		return false
	}
	level := log.WarnLevel
	if s.isChannel {
		// The operator can't do anything about it.
		level = log.InfoLevel
	}
	log.StandardLogger().Logf(level, "The connection to the broadcaster was lost. Waiting %s for it to return.", left.Round(time.Second))
	s.endAfter(b, left)
	return true
}

// markLost records that the connection of b was lost. It returns how much of
// the time to wait is left.
func (s *Service) markLost(b *localBroadcast, limit time.Duration) time.Duration {
	s.statsMu.Lock()
	defer s.statsMu.Unlock()
	if !s.reconnecting.active {
		s.reconnecting.active = true
		s.reconnecting.since = time.Now()
	}
	s.reconnecting.hasVideo = s.reconnecting.hasVideo || b.hasVideo.Load()

	wasSteady := b.hasVideo.Load() && time.Since(b.started) >= steadyAfter
	if wasSteady || s.reconnecting.countsFrom.IsZero() {
		s.reconnecting.countsFrom = time.Now()
	}
	return limit - time.Since(s.reconnecting.countsFrom)
}

// endAfter makes the stream of b wait. It needs localMu.
func (s *Service) endAfter(b *localBroadcast, left time.Duration) {
	s.statsMu.Lock()
	s.reconnecting.deadline = time.Now().Add(left)
	s.statsMu.Unlock()

	b.waiting = time.AfterFunc(left, func() {
		if s.stopWaiting(b) {
			log.Infoln("The broadcaster did not return in time. The stream has ended.")
		}
	})
}

// ReconnectWaitChanged applies a new time to wait to a stream that is waiting
// already.
func (s *Service) ReconnectWaitChanged() {
	limit := s.configRepository.GetReconnectWait()

	s.localMu.Lock()
	defer s.localMu.Unlock()
	b := s.localBroadcast
	if b == nil || b.waiting == nil || !b.waiting.Stop() {
		return
	}
	s.statsMu.RLock()
	left := limit - time.Since(s.reconnecting.countsFrom)
	s.statsMu.RUnlock()
	s.endAfter(b, max(left, 0))
}

// SecondsToReconnect returns how long the stream still waits for its
// broadcaster. Zero means that it doesn't wait, or that there is a connection
// again and only the video is missing.
func (s *Service) SecondsToReconnect() int {
	s.statsMu.RLock()
	defer s.statsMu.RUnlock()
	return int(math.Ceil(max(0, time.Until(s.reconnecting.deadline).Seconds())))
}

// interruptionAftermath is how long players go on reporting trouble from a time
// without video.
const interruptionAftermath = 30 * time.Second

// WasInterrupted reports whether there is no new video at the moment, or was
// none until just now. Players that ran dry then are not in trouble.
func (s *Service) WasInterrupted() bool {
	s.statsMu.RLock()
	defer s.statsMu.RUnlock()
	return s.reconnecting.active || time.Since(s.lastInterruption) < interruptionAftermath
}

// stopWaiting takes a stream offline that waits for its broadcaster. It returns
// false when it doesn't wait, or not anymore.
func (s *Service) stopWaiting(b *localBroadcast) bool {
	s.localMu.Lock()
	if b.waiting == nil {
		s.localMu.Unlock()
		return false
	}
	b.waiting.Stop()
	b.waiting = nil
	s.localMu.Unlock()

	s.StreamDisconnected(nil)
	close(b.ended)
	return true
}

// videoArrived is called when the first video of a connection can be played.
func (s *Service) videoArrived(b *localBroadcast) {
	b.hasVideo.Store(true)
	if s.markPlayable(b) {
		s.announcements.Playable()
	}
}

func (s *Service) isPlayable() bool {
	s.statsMu.RLock()
	defer s.statsMu.RUnlock()
	return s.playable
}

// markPlayable records that there is video of b. It returns true when it is the
// first of the stream.
func (s *Service) markPlayable(b *localBroadcast) bool {
	s.localMu.Lock()
	defer s.localMu.Unlock()
	s.statsMu.Lock()
	defer s.statsMu.Unlock()
	isFirst := s.stats.StreamConnected && !s.playable
	s.playable = s.playable || isFirst

	if b.waiting != nil {
		// The last video of a connection that is already lost.
		s.reconnecting.hasVideo = true
		return isFirst
	}
	if s.reconnecting.active {
		s.lastInterruption = time.Now()
	}
	s.reconnecting = reconnecting{countsFrom: s.reconnecting.countsFrom}
	return isFirst
}

// End takes the stream offline and keeps it there: the broadcasting software
// can't bring it back by reconnecting on its own. It returns when the stream is
// offline or when ctx ends.
func (s *Service) End(ctx context.Context) error {
	current := s.getLocalBroadcast()
	if current == nil || current.isOver() {
		return ErrNotLive
	}
	// First, so that no other connection takes over. Software that said it is
	// done doesn't come back by itself.
	if current.inbound.EndReason() != rtmp.EndedBySoftware {
		s.engine.Hold(current.inbound.StreamKey)
	}

	s.localMu.Lock()
	current = s.localBroadcast
	current.endRequested = true
	s.localMu.Unlock()

	log.Infoln("Ending the stream, as asked for in the admin or by an integration.")
	s.finishBroadcast(ctx, current)
	return ctx.Err()
}

// Disconnect ends the inbound connection, and the stream with it. The
// broadcasting software can connect again right away.
func (s *Service) Disconnect() {
	s.rtmp.Disconnect()
	if current := s.getLocalBroadcast(); current != nil {
		s.stopWaiting(current)
	}
}

// finishBroadcast waits until a broadcast without input has been taken offline,
// and makes sure that this doesn't take long.
func (s *Service) finishBroadcast(ctx context.Context, current *localBroadcast) {
	go s.stopWaiting(current)

	// Without its input the transcoder finishes by itself.
	kill := time.AfterFunc(transcoderFinishLimit, current.transcoder.Stop)
	defer kill.Stop()

	select {
	case <-current.ended:
	case <-ctx.Done():
		log.Warnln("The broadcast took too long to end.")
		current.transcoder.Stop()
	}
}
