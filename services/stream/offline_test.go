package stream

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
)

// playlistFfmpegEnv makes this test binary act as ffmpeg.
const playlistFfmpegEnv = "DJL_STREAM_TEST_FFMPEG"

func TestMain(m *testing.M) {
	if os.Getenv(playlistFfmpegEnv) != "" {
		if err := playlistFfmpeg(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

// playlistFfmpeg uploads what ffmpeg does: one segment and its playlist, right
// away. Then it reads its input to the end.
func playlistFfmpeg(args []string) error {
	playlist := strings.Replace(args[len(args)-1], "%v", "0", 1)
	var segment string
	live := false
	for i, arg := range args {
		if arg == "-hls_segment_filename" {
			segment = strings.NewReplacer("%v", "0", "%d", "0").Replace(args[i+1])
		}
		live = live || arg == "pipe:0"
	}

	content := "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-TARGETDURATION:3\n#EXT-X-MEDIA-SEQUENCE:0\n#EXTINF:3.000000,\n" + filepath.Base(segment) + "\n"
	if !live {
		content += "#EXT-X-ENDLIST\n"
	}
	for _, upload := range []struct{ url, body string }{{segment, "video"}, {playlist, content}} {
		request, err := http.NewRequest(http.MethodPut, upload.url, bytes.NewReader([]byte(upload.body)))
		if err != nil {
			return err
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return err
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("uploading %s: status %d", upload.url, response.StatusCode)
		}
	}
	if live {
		_, err := io.Copy(io.Discard, os.Stdin)
		return err
	}
	return nil
}

func (ts *testStream) waitForPlaylist(t *testing.T, what string, matches func(string) bool) string {
	t.Helper()
	var content []byte
	for deadline := time.Now().Add(waitLimit); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		content, _ = os.ReadFile(filepath.Join(config.HLSStoragePath, "0", "stream.m3u8"))
		if matches(string(content)) {
			return string(content)
		}
	}
	t.Fatalf("the playlist never showed %s, but:\n%s", what, content)
	return ""
}

// What players get to see from the start of a stream that loses its connection
// until the offline clip has replaced it, five minutes after the end.
func TestOfflineClipReplacesAResumedStream(t *testing.T) {
	ts := newReconnectTest(t, 60)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	installFfmpeg(t, "#!/bin/sh\n"+playlistFfmpegEnv+"=1 exec '"+executable+"' \"$@\"\n")
	if err := ts.setupStorage(); err != nil {
		t.Fatal(err)
	}
	ts.fileWriter.SetupFileWriterReceiverService(&ts.handler)

	first := ts.goLive(t, "key")
	ts.waitForPlaylist(t, "the first segment", func(p string) bool { return strings.Count(p, "#EXTINF") == 1 })
	broadcast := ts.getLocalBroadcast()
	first.end(rtmp.ConnectionLost)
	waitFor(t, broadcast.finished, "the transcoder to finish")

	second := ts.goLive(t, "key")
	resumed := ts.waitForPlaylist(t, "both connections", func(p string) bool { return strings.Count(p, "#EXTINF") == 2 })
	if !strings.Contains(resumed, "#EXT-X-DISCONTINUITY\n") {
		t.Errorf("the change of the transcoder is not marked:\n%s", resumed)
	}

	second.end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)
	ts.StopOfflineCleanupTimer()
	ts.waitForPlaylist(t, "the end", func(p string) bool {
		return strings.HasPrefix(p, strings.TrimSpace(resumed)) && strings.Contains(p, "offline-v2.ts\n#EXT-X-ENDLIST")
	})

	// What the cleanup timer does.
	ts.replaceEndedBroadcast()
	offline := ts.waitForPlaylist(t, "the offline clip", func(p string) bool { return strings.Contains(p, "stream-offline-0.ts") })
	if strings.Count(offline, "#EXTINF") != 1 {
		t.Errorf("earlier video is still listed:\n%s", offline)
	}

	// The next stream starts from nothing.
	next := ts.goLive(t, "key")
	ts.waitForPlaylist(t, "only the next stream", func(p string) bool {
		return strings.Count(p, "#EXTINF") == 1 && !strings.Contains(p, "offline")
	})
	next.end(rtmp.EndedBySoftware)
	ts.waitUntilEnded(t)
	ts.StopOfflineCleanupTimer()
}
