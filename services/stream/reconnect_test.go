package stream

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nareix/joy5/av"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
)

// connection is one connection of broadcasting software.
type connection struct {
	*rtmp.Broadcast
	video *io.PipeWriter
}

func newConnection(streamKey string) connection {
	reader, writer := io.Pipe()
	return connection{
		Broadcast: &rtmp.Broadcast{Video: reader, StreamKey: streamKey, HasAudio: true},
		video:     writer,
	}
}

// end is what the RTMP service does when a connection ends.
func (c connection) end(reason rtmp.EndReason) {
	c.End(reason)
	_ = c.video.Close()
}

func (ts *testStream) goLive(t *testing.T, streamKey string) connection {
	t.Helper()
	c := newConnection(streamKey)
	if err := ts.setStreamAsConnected(c.Broadcast); err != nil {
		t.Fatal("the broadcast was refused:", err)
	}
	return c
}

// lose goes live and loses the connection after the first video.
func (ts *testStream) lose(t *testing.T, streamKey string) {
	t.Helper()
	c := ts.goLive(t, streamKey)
	broadcast := ts.getLocalBroadcast()
	ts.videoArrived(broadcast)
	c.end(rtmp.ConnectionLost)
	waitFor(t, broadcast.finished, "the transcoder to finish")
}

func waitFor(t *testing.T, done <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("waited too long for", what)
	}
}

func (ts *testStream) isReconnecting() bool {
	ts.statsMu.RLock()
	defer ts.statsMu.RUnlock()
	return ts.reconnecting.active
}

func (ts *testStream) expectEvents(t *testing.T, started, stopped int) {
	t.Helper()
	if s, e := ts.count(models.StreamStarted), ts.count(models.StreamStopped); s != started || e != stopped {
		t.Errorf("announced %d starts and %d ends, want %d and %d", s, e, started, stopped)
	}
}

func newReconnectTest(t *testing.T, seconds float64) *testStream {
	t.Helper()
	ts := newTestStream(t)
	installFfmpeg(t, quickFfmpeg)
	if err := ts.config.SetReconnectWait(seconds); err != nil {
		t.Fatal(err)
	}
	return ts
}

func TestStreamGoesOnAfterLostConnections(t *testing.T) {
	ts := newReconnectTest(t, 60)

	ts.lose(t, "key")
	since := *ts.liveSince()
	ts.SetViewerActive(&models.Viewer{ClientID: "viewer"})
	if !ts.isLive() || !ts.isReconnecting() {
		t.Fatal("the stream does not wait for the broadcaster")
	}

	// Two quick drops, the second before there is new video.
	ts.goLive(t, "key").end(rtmp.ConnectionLost)
	waitFor(t, ts.getLocalBroadcast().finished, "the transcoder to finish")
	if !ts.isLive() || !ts.isReconnecting() {
		t.Fatal("the stream does not survive a second lost connection")
	}

	last := ts.goLive(t, "key")
	if !ts.isReconnecting() {
		t.Error("the stream counts as back before there is new video")
	}
	ts.videoArrived(ts.getLocalBroadcast())
	if ts.isReconnecting() || !ts.isLive() {
		t.Error("the stream is not back")
	}
	ts.expectEvents(t, 1, 0)

	ts.BroadcasterSet(models.Broadcaster{Time: time.Now()})
	if !ts.liveSince().Equal(since) || !ts.GetBroadcaster().Time.Equal(since) {
		t.Error("the time of the show started again")
	}
	if ts.stats.SessionMaxViewerCount != 1 || len(ts.GetActiveViewers()) != 1 {
		t.Error("the viewers were forgotten")
	}

	last.end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)
	ts.expectEvents(t, 1, 1)
}

func TestStreamEndsWhenNobodyReturns(t *testing.T) {
	ts := newReconnectTest(t, 1)
	ts.lose(t, "key")
	ts.waitUntilEnded(t)
	if ts.isLive() || ts.isReconnecting() {
		t.Error("the stream is still up")
	}

	ts.goLive(t, "key").end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)
	ts.expectEvents(t, 2, 2)
}

func TestStreamDoesNotWait(t *testing.T) {
	tests := map[string]struct {
		seconds float64
		reason  rtmp.EndReason
	}{
		"for software that said it is done":     {60, rtmp.EndedBySoftware},
		"for a connection the server ended":     {60, rtmp.EndedByServer},
		"for a transcoder that never worked":    {60, rtmp.StillConnected},
		"when waiting is turned off by setting": {0, rtmp.ConnectionLost},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ts := newReconnectTest(t, test.seconds)
			ts.goLive(t, "key").end(test.reason)
			ts.waitUntilEnded(t)
			ts.expectEvents(t, 1, 1)
		})
	}
}

func TestAnotherStreamKeyStartsAnotherStream(t *testing.T) {
	ts := newReconnectTest(t, 60)
	ts.lose(t, "key")

	c := ts.goLive(t, "other key")
	if !ts.isLive() || ts.isReconnecting() {
		t.Error("the new stream is not live")
	}
	ts.expectEvents(t, 2, 1)
	c.end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)
}

// Nobody can say that there is video while the stream waits, when the first
// connection was lost before there was any.
func TestStreamWithoutVideoIsNotOnlineWhileItWaits(t *testing.T) {
	ts := newReconnectTest(t, 60)
	ts.goLive(t, "key").end(rtmp.ConnectionLost)
	waitFor(t, ts.getLocalBroadcast().finished, "the transcoder to finish")

	ts.statsMu.Lock()
	ts.stats.LastConnectTime.Time = time.Now().Add(-time.Minute)
	ts.statsMu.Unlock()
	if ts.GetStatus().Online {
		t.Error("online without anything to play")
	}

	c := ts.goLive(t, "key")
	ts.videoArrived(ts.getLocalBroadcast())
	if status := ts.GetStatus(); !status.Online || status.Reconnecting {
		t.Error("not online although there is video now")
	}
	c.end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)
}

// holdingEngine ends a connection the way the RTMP service does.
type holdingEngine struct {
	StreamEngine
	hold func(streamKey string)
}

func (e holdingEngine) Hold(streamKey string) { e.hold(streamKey) }

func TestEndWhileLiveAndWhileWaiting(t *testing.T) {
	ts := newReconnectTest(t, 60)
	ctx, cancel := context.WithTimeout(context.Background(), waitLimit)
	defer cancel()

	if err := ts.End(ctx); !errors.Is(err, ErrNotLive) {
		t.Errorf("End without a stream = %v, want %v", err, ErrNotLive)
	}

	live := ts.goLive(t, "key")
	ts.engine = holdingEngine{ts.engine, func(streamKey string) {
		if streamKey != "key" {
			t.Errorf("held the stream key %q", streamKey)
		}
		live.end(rtmp.EndedByServer)
	}}
	if err := ts.End(ctx); err != nil {
		t.Fatal(err)
	}
	ts.expectEvents(t, 1, 1)

	ts.lose(t, "key")
	late := newConnection("key")
	late.End(rtmp.EndedByServer)
	if err := ts.setStreamAsConnected(late.Broadcast); err == nil {
		t.Error("a connection that was put on hold carried the stream on")
	}
	if err := ts.End(ctx); err != nil {
		t.Fatal(err)
	}
	if ts.isLive() || ts.isReconnecting() {
		t.Error("the stream is still up")
	}
	ts.expectEvents(t, 2, 2)
	if err := ts.End(ctx); !errors.Is(err, ErrNotLive) {
		t.Errorf("a second End = %v, want %v", err, ErrNotLive)
	}
}

func TestStopWhileWaiting(t *testing.T) {
	ts := newReconnectTest(t, 60)
	ts.lose(t, "key")

	ctx, cancel := context.WithTimeout(context.Background(), waitLimit)
	defer cancel()
	ts.Stop(ctx)
	if ctx.Err() != nil || ts.isLive() {
		t.Error("Stop did not end the waiting stream")
	}
	ts.expectEvents(t, 1, 1)
	if err := ts.setStreamAsConnected(newConnection("key").Broadcast); err == nil {
		t.Error("a broadcast was accepted after Stop")
	}
}

// The broadcaster returns in the moment the time runs out. Whoever is first, a
// stream that ended is never carried on, and there is one end for every start.
func TestSegmentsToReturnWith(t *testing.T) {
	for _, test := range []struct{ level, away, want int }{
		{2, 3, 1}, {2, 10, 2}, {0, 1, 1}, {0, 10, 5}, {4, 9, 1}, {4, 15, 2},
	} {
		if got := segmentsToReturnWith(models.GetLatencyLevel(test.level), time.Duration(test.away)*time.Second); got != test.want {
			t.Errorf("latency level %d after %d s: %d segments, want %d", test.level, test.away, got, test.want)
		}
	}
}

func TestReturnAtTheLastMoment(t *testing.T) {
	ts := newReconnectTest(t, 60)
	for range 20 {
		ts.lose(t, "key")
		waiting := ts.getLocalBroadcast()

		var wg sync.WaitGroup
		wg.Go(func() { ts.stopWaiting(waiting) })
		c := ts.goLive(t, "key")
		wg.Wait()

		if !ts.isLive() {
			t.Fatal("the broadcaster is back, but the stream is not live")
		}
		if started, stopped := ts.count(models.StreamStarted), ts.count(models.StreamStopped); started != stopped+1 {
			t.Fatalf("announced %d starts and %d ends while live", started, stopped)
		}
		c.end(rtmp.EndedBySoftware)
		ts.waitUntilEnded(t)
	}
}

// A connection that comes and goes does not keep the stream up, whether it
// brings nothing or the second of video that ffmpeg still writes at its end.
func TestWaitIsLimitedInTotal(t *testing.T) {
	for name, hasVideo := range map[string]bool{"without a picture": false, "with a glimpse": true} {
		t.Run(name, func(t *testing.T) {
			ts := newReconnectTest(t, 1)
			ts.lose(t, "key")

			lost := time.Now()
			for ts.count(models.StreamStopped) == 0 {
				if time.Since(lost) > waitLimit {
					t.Fatal("the stream is still up")
				}
				c := ts.goLive(t, "key")
				if hasVideo {
					ts.videoArrived(ts.getLocalBroadcast())
				}
				c.end(rtmp.ConnectionLost)
				waitFor(t, ts.getLocalBroadcast().finished, "the transcoder to finish")
				time.Sleep(50 * time.Millisecond)
			}
			ts.stopWaiting(ts.getLocalBroadcast())
		})
	}
}

func TestResumedStreamCanWaitInFullAgain(t *testing.T) {
	ts := newReconnectTest(t, 60)
	ts.lose(t, "key")
	// Most of the time is over.
	ts.statsMu.Lock()
	ts.reconnecting.countsFrom = time.Now().Add(-50 * time.Second)
	ts.statsMu.Unlock()
	ts.ReconnectWaitChanged()
	if left := ts.SecondsToReconnect(); left > 10 {
		t.Fatalf("%d seconds left after 50 of 60", left)
	}

	c := ts.goLive(t, "key")
	broadcast := ts.getLocalBroadcast()
	ts.videoArrived(broadcast)
	broadcast.started = time.Now().Add(-steadyAfter)
	c.end(rtmp.ConnectionLost)
	waitFor(t, broadcast.finished, "the transcoder to finish")
	if left := ts.SecondsToReconnect(); !ts.isLive() || !ts.isReconnecting() || left < 30 {
		t.Errorf("the second wait was cut short to %d seconds", left)
	}
	ts.expectEvents(t, 1, 0)

	if err := ts.config.SetReconnectWait(0); err != nil {
		t.Fatal(err)
	}
	ts.ReconnectWaitChanged()
	ts.waitUntilEnded(t)
	ts.expectEvents(t, 1, 1)
}

func TestNewTimeToWaitAppliesAtOnce(t *testing.T) {
	ts := newReconnectTest(t, 60)
	if ts.SecondsToReconnect() != 0 {
		t.Error("waits without a stream")
	}
	ts.lose(t, "key")
	if left := ts.SecondsToReconnect(); left < 45 || left > 60 {
		t.Errorf("%d seconds left of 60", left)
	}

	for _, seconds := range []float64{30, 60} {
		if err := ts.config.SetReconnectWait(seconds); err != nil {
			t.Fatal(err)
		}
		ts.ReconnectWaitChanged()
		if left := ts.SecondsToReconnect(); left < int(seconds)-15 || left > int(seconds) {
			t.Errorf("%d seconds left after a change to %v", left, seconds)
		}
	}

	c := ts.goLive(t, "key")
	if ts.SecondsToReconnect() != 0 || !ts.isReconnecting() {
		t.Error("still counting down although there is a connection")
	}
	c.end(rtmp.ConnectionLost)
	waitFor(t, ts.getLocalBroadcast().finished, "the transcoder to finish")

	if err := ts.config.SetReconnectWait(0); err != nil {
		t.Fatal(err)
	}
	ts.ReconnectWaitChanged()
	ts.waitUntilEnded(t)
	ts.expectEvents(t, 1, 1)
	ts.ReconnectWaitChanged()
}

func TestInterruptionIsKnownForAWhile(t *testing.T) {
	ts := newReconnectTest(t, 60)
	c := ts.goLive(t, "key")
	ts.videoArrived(ts.getLocalBroadcast())
	if ts.WasInterrupted() {
		t.Error("interrupted without a lost connection")
	}
	c.end(rtmp.ConnectionLost)
	waitFor(t, ts.getLocalBroadcast().finished, "the transcoder to finish")
	if !ts.WasInterrupted() {
		t.Error("not interrupted while waiting")
	}

	c = ts.goLive(t, "key")
	ts.videoArrived(ts.getLocalBroadcast())
	if !ts.WasInterrupted() {
		t.Error("players can't have reported yet")
	}
	ts.lastInterruption = time.Now().Add(-interruptionAftermath)
	if ts.WasInterrupted() {
		t.Error("interrupted for good")
	}
	c.end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)
}

// The software can describe its video in the moment the stream ends.
func TestDescriptionAfterTheEndIsDropped(t *testing.T) {
	ts := newReconnectTest(t, 0)
	ts.goLive(t, "key").end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)
	ts.BroadcasterSet(models.Broadcaster{})
	if ts.GetBroadcaster() != nil {
		t.Error("there is a broadcaster without a stream")
	}
}

// Nothing comes back by itself after the software said that it is done, so its
// stream key must not be held.
func TestEndDoesNotHoldSoftwareThatStopped(t *testing.T) {
	ts := newReconnectTest(t, 60)
	installFfmpeg(t, slowFfmpeg)
	ts.goLive(t, "key").end(rtmp.EndedBySoftware)
	ts.engine = holdingEngine{ts.engine, func(string) { t.Error("the stream key is held") }}

	ctx, cancel := context.WithTimeout(context.Background(), waitLimit)
	defer cancel()
	if err := ts.End(ctx); err != nil {
		t.Fatal(err)
	}
	ts.expectEvents(t, 1, 1)
}

// recorderLog notes what a recorder is told.
type recorderLog struct {
	mu    sync.Mutex
	calls []string
}

func (r *recorderLog) note(call string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, call)
}

func (r *recorderLog) Connect(continues, hasAudio bool) func(av.Packet) {
	r.note(fmt.Sprintf("connect %t %t", continues, hasAudio))
	return func(av.Packet) { r.note("packet") }
}

func (r *recorderLog) End() { r.note("end") }

func TestRecorderSeesOneShow(t *testing.T) {
	ts := newReconnectTest(t, 60)
	recorder := &recorderLog{}
	ts.recorder = recorder

	ts.lose(t, "key")
	last := ts.goLive(t, "key")
	last.OnPacket(av.Packet{})
	last.end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)

	want := []string{"connect false true", "connect true true", "packet", "end"}
	if !slices.Equal(recorder.calls, want) {
		t.Errorf("the recorder got %q, want %q", recorder.calls, want)
	}
}
