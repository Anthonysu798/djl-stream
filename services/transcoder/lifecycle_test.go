package transcoder

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFfmpegThatNeverFinishesIsKilled(t *testing.T) {
	cfg, engineConfig := inEmptyDirectory(t, "#!/bin/sh\n/bin/cat > /dev/null\nexec /bin/sleep 600\n")
	transcoder, err := NewTranscoder(cfg, engineConfig)
	if err != nil {
		t.Fatal(err)
	}
	reader, writer := io.Pipe()
	transcoder.SetStdin(reader)
	transcoder.SetFinishLimit(200 * time.Millisecond)

	finished := make(chan struct{})
	go func() {
		transcoder.Start(false)
		close(finished)
	}()
	select {
	case <-finished:
		t.Fatal("ffmpeg was killed while there was still video")
	case <-time.After(400 * time.Millisecond):
	}
	_ = writer.Close()
	select {
	case <-finished:
	case <-time.After(20 * time.Second):
		t.Fatal("ffmpeg is still running")
	}
}

func TestClosedReceiverFreesItsPort(t *testing.T) {
	cfg, _ := inEmptyDirectory(t, "")
	receiver := NewFileWriterReceiverService(cfg, func(err error) { t.Error("closing counts as a failure:", err) })
	receiver.Close()
	if err := receiver.SetupFileWriterReceiverService(noopReceiverCallbacks{}); err != nil {
		t.Fatal(err)
	}
	receiver.Close()
	conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", cfg.InternalHLSListenerPort))
	if err == nil {
		_ = conn.Close()
		t.Error("the receiver still listens")
	}
}

func TestThumbnailIsUpdatedOnlyForNewVideo(t *testing.T) {
	cfg, engineConfig := inEmptyDirectory(t, "#!/bin/sh\necho run >> runs\nfor last; do :; done\n: > \"$last\"\n")
	directory := filepath.Join(cfg.HLSDirectory, "0")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	update := func(previous string) string {
		t.Helper()
		used, err := UpdateThumbnail(t.Context(), cfg, engineConfig, 0, previous)
		if err != nil {
			t.Fatal(err)
		}
		return used
	}
	if used := update(""); used != "" {
		t.Errorf("made a picture of %q without any video", used)
	}
	for _, name := range []string{"one.ts", "two.ts"} {
		segment := filepath.Join(directory, name)
		if err := os.WriteFile(segment, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-time.Minute)
		if name == "two.ts" {
			at = time.Now()
		}
		if err := os.Chtimes(segment, at, at); err != nil {
			t.Fatal(err)
		}
		if used := update(""); used != segment {
			t.Errorf("made a picture of %q, want %q", used, segment)
		}
		update(segment)
	}
	if _, err := os.Stat(filepath.Join(cfg.TempDir, ThumbnailFile)); err != nil {
		t.Error(err)
	}
	if runs, _ := os.ReadFile("runs"); len(strings.Fields(string(runs))) != 2 {
		t.Errorf("ffmpeg ran %d times for two segments", len(strings.Fields(string(runs))))
	}
}
