package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/platform"
)

// What is served of the channels depends on who is live, whatever is in their
// folders.
func TestOnlyLiveChannelsAreServed(t *testing.T) {
	cfg := config.NewDefault()
	cfg.HLSDirectory = filepath.Join(t.TempDir(), "hls")
	cfg.ChannelsDirectory = filepath.Join(t.TempDir(), "channels")
	for _, name := range []string{
		filepath.Join(cfg.HLSDirectory, "stream.m3u8"),
		filepath.Join(cfg.HLSDirectory, "channels", "ada", "stream.m3u8"),
		filepath.Join(cfg.ForChannel("ada").HLSDirectory, "stream.m3u8"),
		filepath.Join(cfg.ForChannel("ada").TempDir, "thumbnail.jpg"),
	} {
		if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("secret"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	h := &Handlers{cfg: cfg, platform: platform.New(platform.Deps{Broadcasts: broadcasts.New(broadcasts.Deps{Config: cfg})})}
	router := chi.NewRouter()
	router.HandleFunc("/hls/*", h.HandleHLSRequest)
	router.HandleFunc("/media/channels/{channelID}/{file}", h.GetChannelPicture)

	for _, target := range []string{
		"/hls/channels/ada/stream.m3u8",
		"/hls/channels/ada/0/stream.m3u8",
		"/hls/channels/stream.m3u8",
		"/hls/channels//stream.m3u8",
		"/hls/channels/../stream.m3u8",
		"/hls/channels/%2e%2e/stream.m3u8",
		"/hls/channels/ada%2f..%2f..%2fhls%2fstream.m3u8",
		"/hls/channels/ada/hls/stream.m3u8",
		"/media/channels/ada/thumbnail.jpg",
		"/media/channels/ada/stream.m3u8",
		"/media/channels/%2e%2e/thumbnail.jpg",
		"/media/channels/ada%2ftmp/thumbnail.jpg",
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
		if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
			t.Errorf("%s: status %d, %q", target, w.Code, w.Body)
		}
	}
}

func TestFilesAreServedFromOneFolder(t *testing.T) {
	folder := t.TempDir()
	directory := filepath.Join(folder, "hls")
	if err := os.MkdirAll(filepath.Join(directory, "0"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"hls/0/segment.ts": "video", "outside.ts": "secret"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(folder, "outside.ts"), filepath.Join(directory, "link.ts")); err != nil {
		t.Skip("no symbolic links here:", err)
	}

	for path, found := range map[string]bool{"0/segment.ts": true, "0": false, "0/other.ts": false, "../outside.ts": false, "link.ts": false} {
		w := httptest.NewRecorder()
		if got := serveFileInRoot(w, httptest.NewRequest(http.MethodGet, "/", nil), directory, path); got != found {
			t.Errorf("%s: found %t", path, got)
		}
		if found != (w.Code == http.StatusOK) || (found && w.Body.String() != "video") {
			t.Errorf("%s: status %d, %q", path, w.Code, w.Body)
		}
	}
}
