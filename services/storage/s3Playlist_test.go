package storage

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
)

func newTestS3Storage(t *testing.T) *S3Storage {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	t.Cleanup(server.Close)

	storage := NewS3Storage(fakeEngineConfig{s3: models.S3{
		Enabled: true, Endpoint: server.URL, AccessKey: "key", Secret: "secret",
		Region: "region", Bucket: "bucket", ForcePathStyle: true,
	}}, ServerLocation("hls"))
	if err := storage.Setup(); err != nil {
		t.Fatal(err)
	}
	return storage
}

func writeSegment(t *testing.T) (segment string, playlist string) {
	t.Helper()
	directory := filepath.Join(t.TempDir(), "0")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	segment = filepath.Join(directory, "segment.ts")
	if err := os.WriteFile(segment, []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	return segment, filepath.Join(directory, "stream.m3u8")
}

func TestPlaylistStaysQueuedUntilUploaded(t *testing.T) {
	storage := newTestS3Storage(t)
	segment, playlist := writeSegment(t)
	isQueued := func() bool { return storage.queuedPlaylistUpdates[playlist] != "" }

	storage.SegmentWritten(segment)
	if !isQueued() {
		t.Fatal("a playlist that is not on disk yet was not queued")
	}

	// Still not on disk, so this upload fails too.
	storage.VariantPlaylistWritten(playlist)
	if !isQueued() {
		t.Error("a playlist that failed to upload was removed from the queue")
	}

	if err := os.WriteFile(playlist, []byte("#EXTM3U"), 0o600); err != nil {
		t.Fatal(err)
	}
	storage.VariantPlaylistWritten(playlist)
	if isQueued() {
		t.Error("an uploaded playlist is still queued")
	}
}

// Every output writes its files at the same time. The race detector reports
// use of the queue without its lock, and the runtime ends the process for it.
func TestOutputsQueuePlaylistsAtTheSameTime(t *testing.T) {
	storage := newTestS3Storage(t)

	var wg sync.WaitGroup
	for range 8 {
		segment, playlist := writeSegment(t)
		wg.Go(func() { storage.SegmentWritten(segment) })
		wg.Go(func() { storage.VariantPlaylistWritten(playlist) })
	}
	wg.Wait()
}

func TestSetupRejectsUnusableS3Settings(t *testing.T) {
	complete := models.S3{Enabled: true, Endpoint: "https://s3.example.com", AccessKey: "key", Secret: "secret", Region: "region", Bucket: "bucket"}
	for name, change := range map[string]func(*models.S3){
		"no endpoint":      func(c *models.S3) { c.Endpoint = "" },
		"invalid endpoint": func(c *models.S3) { c.Endpoint = "s3.example.com" },
		"no access key":    func(c *models.S3) { c.AccessKey = "" },
		"no secret":        func(c *models.S3) { c.Secret = "" },
		"no region":        func(c *models.S3) { c.Region = "" },
		"no bucket":        func(c *models.S3) { c.Bucket = "" },
	} {
		t.Run(name, func(t *testing.T) {
			settings := complete
			change(&settings)
			if err := NewS3Storage(fakeEngineConfig{s3: settings}, ServerLocation("hls")).Setup(); err == nil {
				t.Error("Setup accepted settings that can't work")
			}
		})
	}
	if err := NewS3Storage(fakeEngineConfig{s3: complete}, ServerLocation("hls")).Setup(); err != nil {
		t.Error(err)
	}
}

func TestRewriteMissingPlaylistIsAnError(t *testing.T) {
	if err := rewritePlaylistLocations(filepath.Join(t.TempDir(), "stream.m3u8"), "https://cdn.example", ""); err == nil {
		t.Error("rewriting a missing playlist reported success")
	}
}
