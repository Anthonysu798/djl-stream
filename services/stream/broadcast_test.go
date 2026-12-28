package stream

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/webhookrepository"
	"github.com/Anthonysu798/djl-stream/services/activitypub"
	"github.com/Anthonysu798/djl-stream/services/activitypub/persistence/followersrepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/dispatcher"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
	"github.com/Anthonysu798/djl-stream/yp"
)

const (
	// quickFfmpeg ends together with its input, like ffmpeg normally does.
	quickFfmpeg = "#!/bin/sh\nexec /bin/cat > /dev/null\n"

	// slowFfmpeg is still busy long after its input has ended.
	slowFfmpeg = "#!/bin/sh\n/bin/cat > /dev/null\n: > input-ended\nexec /bin/sleep 600\n"

	waitLimit = 30 * time.Second
)

// testStream is a stream service in an empty working directory, on a computer
// without ffmpeg.
type testStream struct {
	*Service
	config configrepository.ConfigRepository

	mu     sync.Mutex
	events []string

	// onEvent, when set, runs while an event is being sent.
	onEvent func(models.EventType)
}

func newTestStream(t *testing.T) *testStream {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for ffmpeg is a shell script")
	}
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	if err := os.MkdirAll("tmp", 0o700); err != nil {
		t.Fatal(err)
	}

	ds, err := datastore.SetupPersistence("test.db", "backup")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })

	cfg := config.NewDefault()
	cfg.TempDir = "tmp"
	cfg.LogDirectory = "logs"
	repository := configrepository.New(ds)

	ts := &testStream{config: repository}
	events := dispatcher.New()
	events.AddListener(func(_ context.Context, event dispatcher.Event) {
		ts.mu.Lock()
		ts.events = append(ts.events, event.Type)
		onEvent := ts.onEvent
		ts.mu.Unlock()
		if onEvent != nil {
			onEvent(event.Type)
		}
	})

	webhooksSvc := webhooks.New(webhooks.Deps{
		ConfigRepository:  repository,
		WebhookRepository: webhookrepository.New(ds),
		Events:            events,
	})
	chatSvc := chat.New(chat.Deps{
		Webhooks:              webhooksSvc,
		Datastore:             ds,
		ConfigRepository:      repository,
		ChatMessageRepository: chatmessagerepository.New(ds),
	})
	ts.Service = New(Deps{
		Rtmp: rtmp.New(rtmp.Deps{ConfigRepository: repository, Config: cfg}),
		Activitypub: activitypub.New(activitypub.Deps{
			Datastore:           ds,
			ConfigRepository:    repository,
			FollowersRepository: followersrepository.New(ds),
			Config:              cfg,
		}),
		Webhooks:         webhooksSvc,
		Chat:             chatSvc,
		YP:               yp.New(yp.Deps{ConfigRepository: repository}),
		Datastore:        ds,
		ConfigRepository: repository,
		Config:           cfg,
	})
	webhooksSvc.SetGetStatus(ts.GetStatus)
	chatSvc.SetGetStatus(ts.GetStatus)
	stats := ts.getSavedStats()
	ts.stats = &stats

	return ts
}

func installFfmpeg(t *testing.T, script string) {
	t.Helper()
	// The one before can still be running, and a running file can't be written to.
	if err := os.WriteFile("ffmpeg.new", []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename("ffmpeg.new", "ffmpeg"); err != nil {
		t.Fatal(err)
	}
}

// connect is a connection of the broadcasting software that sends reader.
func (ts *testStream) connect(reader *io.PipeReader) error {
	return ts.setStreamAsConnected(&rtmp.Broadcast{Video: reader, HasAudio: true})
}

func (ts *testStream) isLive() bool {
	ts.statsMu.RLock()
	defer ts.statsMu.RUnlock()
	return ts.stats.StreamConnected && ts.GetCurrentBroadcast() != nil
}

func (ts *testStream) count(event models.EventType) int {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return len(slices.DeleteFunc(slices.Clone(ts.events), func(e string) bool { return e != event }))
}

func (ts *testStream) waitUntilEnded(t *testing.T) {
	t.Helper()
	select {
	case <-ts.localBroadcast.ended:
	case <-time.After(waitLimit):
		t.Fatal("the broadcast never ended")
	}
}

func TestBroadcastIsRefusedUntilFfmpegIsInstalled(t *testing.T) {
	ts := newTestStream(t)

	reader, writer := io.Pipe()
	if err := ts.connect(reader); err == nil {
		t.Fatal("a broadcast was accepted without ffmpeg")
	}
	if ts.isLive() || ts.count(models.StreamStarted) != 0 {
		t.Error("the refused broadcast went live")
	}

	installFfmpeg(t, quickFfmpeg)
	if err := ts.connect(reader); err != nil {
		t.Fatal("the broadcast is still refused:", err)
	}
	if !ts.isLive() {
		t.Error("the broadcast is not live")
	}

	_ = writer.Close()
	ts.waitUntilEnded(t)
	if ts.isLive() || ts.count(models.StreamStopped) != 1 {
		t.Error("the broadcast did not end")
	}
	if left, _ := filepath.Glob("tmp/*offline*"); len(left) != 0 {
		t.Errorf("temporary clips were left behind: %v", left)
	}
}

func TestBroadcastIsRefusedUntilStorageIsCorrected(t *testing.T) {
	ts := newTestStream(t)
	installFfmpeg(t, quickFfmpeg)
	if err := ts.config.SetS3Config(models.S3{Enabled: true}); err != nil {
		t.Fatal(err)
	}

	reader, writer := io.Pipe()
	if err := ts.connect(reader); err == nil {
		t.Fatal("a broadcast was accepted with incomplete storage settings")
	}
	if ts.isLive() || ts.count(models.StreamStarted) != 0 {
		t.Error("the refused broadcast went live")
	}

	if err := ts.config.SetS3Config(models.S3{}); err != nil {
		t.Fatal(err)
	}
	if err := ts.connect(reader); err != nil {
		t.Fatal("the broadcast is still refused:", err)
	}
	_ = writer.Close()
	ts.waitUntilEnded(t)
}

// The transcoder of the first connection is still finishing when the
// broadcaster is back. Its end must not take the new broadcast offline.
func TestReconnectWhileOldTranscoderIsFinishing(t *testing.T) {
	ts := newTestStream(t)

	installFfmpeg(t, slowFfmpeg)
	oldReader, oldWriter := io.Pipe()
	if err := ts.connect(oldReader); err != nil {
		t.Fatal(err)
	}
	old := ts.localBroadcast
	_ = oldWriter.Close()

	installFfmpeg(t, quickFfmpeg)
	reader, writer := io.Pipe()
	if err := ts.connect(reader); err != nil {
		t.Fatal(err)
	}

	select {
	case <-old.ended:
	default:
		t.Fatal("the old broadcast can still end after the new one went live")
	}
	if !ts.isLive() {
		t.Fatal("the end of the old broadcast took the new one offline")
	}
	if _, err := writer.Write([]byte("video")); err != nil {
		t.Error("the new connection was closed:", err)
	}
	if started, stopped := ts.count(models.StreamStarted), ts.count(models.StreamStopped); started != 2 || stopped != 1 {
		t.Errorf("started %d and stopped %d broadcasts, want 2 and 1", started, stopped)
	}

	_ = writer.Close()
	ts.waitUntilEnded(t)
}

func TestTeardownFinishesWithoutOfflineClip(t *testing.T) {
	ts := newTestStream(t)
	installFfmpeg(t, quickFfmpeg)

	reader, writer := io.Pipe()
	if err := ts.connect(reader); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll("tmp"); err != nil {
		t.Fatal(err)
	}
	_ = writer.Close()
	ts.waitUntilEnded(t)

	if ts.isLive() || ts.count(models.StreamStopped) != 1 {
		t.Error("the broadcast did not end")
	}
	if ts.offlineCleanupTimer == nil {
		t.Error("the switch to the offline video was not scheduled")
	}
}

// It never got as far as having settings, so there is nothing to save or to
// tell programs about.
func TestEndWithoutABroadcastLeavesNoTrace(t *testing.T) {
	ts := newTestStream(t)
	installFfmpeg(t, quickFfmpeg)
	if err := ts.config.SetPeakSessionViewerCount(7); err != nil {
		t.Fatal(err)
	}
	ts.stats.StreamConnected = true
	ts.stats.SessionMaxViewerCount = 1

	ts.StreamDisconnected(nil)
	if ts.stats.StreamConnected {
		t.Error("the stream is still up")
	}
	if got := ts.count(models.StreamStopped); got != 0 {
		t.Errorf("announced %d ends of a stream that never began", got)
	}
	if got := ts.config.GetPeakSessionViewerCount(); got != 7 {
		t.Errorf("the viewers of the last stream were replaced by %d", got)
	}
	if ts.offlineCleanupTimer != nil {
		t.Error("the offline video was scheduled instead of shown")
	}
}

func TestTransitionToOfflineSurvivesMissingFfmpegAndDirectory(t *testing.T) {
	ts := newTestStream(t)
	ts.transitionToOfflineVideoStreamContent()

	installFfmpeg(t, quickFfmpeg)
	if err := os.RemoveAll("tmp"); err != nil {
		t.Fatal(err)
	}
	ts.transitionToOfflineVideoStreamContent()
}

func TestStopEndsBroadcastAndRefusesNewOnes(t *testing.T) {
	ts := newTestStream(t)
	installFfmpeg(t, slowFfmpeg)

	reader, writer := io.Pipe()
	if err := ts.connect(reader); err != nil {
		t.Fatal(err)
	}
	// What the RTMP service does when it is stopped.
	_ = writer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), waitLimit)
	defer cancel()
	ts.Stop(ctx)

	if ts.isLive() || ts.count(models.StreamStopped) != 1 {
		t.Error("the broadcast did not end")
	}
	if ctx.Err() != nil {
		t.Error("a transcoder that does not finish was not killed")
	}
	if err := ts.connect(reader); err == nil {
		t.Error("a broadcast was accepted after Stop")
	}
}

// The end of the old broadcast hangs, for example on a slow upload, and a
// reconnecting broadcaster is waiting for it when the server is stopped.
func TestStopDoesNotWaitForHangingTeardown(t *testing.T) {
	ts := newTestStream(t)
	installFfmpeg(t, quickFfmpeg)

	hanging, release := make(chan struct{}), make(chan struct{})
	ts.onEvent = func(event models.EventType) {
		if event == models.StreamStopped {
			close(hanging)
			<-release
		}
	}

	oldReader, oldWriter := io.Pipe()
	if err := ts.connect(oldReader); err != nil {
		t.Fatal(err)
	}
	_ = oldWriter.Close()
	<-hanging

	reader, _ := io.Pipe()
	reconnected := make(chan error, 1)
	go func() { reconnected <- ts.connect(reader) }()
	for ts.connectMu.TryLock() {
		ts.connectMu.Unlock()
		runtime.Gosched()
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stopped := make(chan struct{})
	go func() {
		ts.Stop(ctx)
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Error("Stop waits for the old broadcast although its time is over")
	}

	close(release)
	select {
	case err := <-reconnected:
		if err == nil {
			t.Error("the reconnecting broadcast went live after Stop")
		}
	case <-time.After(waitLimit):
		t.Fatal("the reconnecting broadcaster never got an answer")
	}
	<-stopped
	if ts.isLive() || ts.count(models.StreamStarted) != 1 {
		t.Error("the reconnecting broadcast was announced")
	}
}
