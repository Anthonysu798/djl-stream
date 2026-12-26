package storage

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
)

const testMasterPlaylist = "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-STREAM-INF:BANDWIDTH=1000\n0/stream.m3u8\n"

func writeMasterPlaylist(t *testing.T, directory string) string {
	t.Helper()
	playlist := filepath.Join(directory, "stream.m3u8")
	if err := os.WriteFile(playlist, []byte(testMasterPlaylist), 0o600); err != nil {
		t.Fatal(err)
	}
	return playlist
}

func expectInPlaylist(t *testing.T, playlist, address string) {
	t.Helper()
	content, err := os.ReadFile(playlist)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(strings.Split(string(content), "\n"), address) {
		t.Errorf("%s is not in\n%s", address, content)
	}
}

func TestPlaylistsLeadToTheirOwnVideo(t *testing.T) {
	directory := t.TempDir()
	settings := fakeEngineConfig{servingEndpoint: "https://cdn.example"}
	for address, location := range map[string]Location{
		"https://cdn.example/hls/0/stream.m3u8":              ServerLocation(directory),
		"https://cdn.example/hls/channels/ada/0/stream.m3u8": ChannelLocation(directory, "ada", "ada.1"),
	} {
		playlist := writeMasterPlaylist(t, directory)
		s := NewLocalStorage(settings, location)
		if err := s.Setup(); err != nil {
			t.Fatal(err)
		}
		s.MasterPlaylistWritten(playlist)
		expectInPlaylist(t, playlist, address)
	}
}

// bucket is an object storage with one bucket.
type bucket struct {
	mu   sync.Mutex
	keys []string
}

func (b *bucket) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	switch r.Method {
	case http.MethodPut:
		b.keys = append(b.keys, strings.TrimPrefix(r.URL.Path, "/bucket/"))
	case http.MethodGet:
		_, _ = io.WriteString(w, "<ListBucketResult>")
		for _, key := range b.keys {
			if strings.HasPrefix(key, r.URL.Query().Get("prefix")) {
				_, _ = fmt.Fprintf(w, "<Contents><Key>%s</Key><LastModified>2026-07-01T18:00:00.000Z</LastModified></Contents>", key)
			}
		}
		_, _ = io.WriteString(w, "</ListBucketResult>")
	case http.MethodPost:
		b.keys = slices.DeleteFunc(b.keys, func(key string) bool { return strings.Contains(string(body), "<Key>"+key+"</Key>") })
		_, _ = io.WriteString(w, "<DeleteResult/>")
	}
}

// The files of every stream are apart from those of the others, so that none
// removes what another needs.
func TestStreamsShareABucket(t *testing.T) {
	objects := &bucket{}
	server := httptest.NewServer(objects)
	defer server.Close()
	settings := fakeEngineConfig{s3: models.S3{
		Enabled: true, Endpoint: server.URL, AccessKey: "key", Secret: "secret",
		Region: "region", Bucket: "bucket", ForcePathStyle: true, PathPrefix: "/video/",
	}}

	storages := make(map[string]*S3Storage)
	for _, name := range []string{"", "ada.1", "ada.12"} {
		directory := filepath.Join(t.TempDir(), "hls")
		location := ServerLocation(directory)
		if name != "" {
			location = ChannelLocation(directory, "ada", name)
		}
		s := NewS3Storage(settings, location)
		if err := s.Setup(); err != nil {
			t.Fatal(err)
		}
		storages[name] = s

		if err := os.MkdirAll(filepath.Join(directory, "0"), 0o700); err != nil {
			t.Fatal(err)
		}
		segment := filepath.Join(directory, "0", "segment.ts")
		if err := os.WriteFile(segment, []byte("video"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Save(segment, 0); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"video/hls/0/segment.ts", "video/channels/ada.1/hls/0/segment.ts", "video/channels/ada.12/hls/0/segment.ts"}
	if !slices.Equal(objects.keys, want) {
		t.Fatalf("stored %q, want %q", objects.keys, want)
	}

	playlist := writeMasterPlaylist(t, storages["ada.1"].location.Directory)
	storages["ada.1"].MasterPlaylistWritten(playlist)
	expectInPlaylist(t, playlist, server.URL+"/bucket/video/channels/ada.1/hls/0/stream.m3u8")

	for _, s := range storages {
		if segments, err := s.retrieveAllVideoSegments(); err != nil || len(segments) != 1 {
			t.Errorf("%s sees %v, %v", s.remoteHLSPrefix(), segments, err)
		}
	}
	if err := storages["ada.12"].RemoveAll(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(objects.keys, want[:2]) {
		t.Errorf("%q are left, want %q", objects.keys, want[:2])
	}
}
