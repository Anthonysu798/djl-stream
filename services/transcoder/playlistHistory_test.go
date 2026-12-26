package transcoder

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
)

// written is what ffmpeg writes: segments number first to last of the
// transcoder with this identifier.
func written(identifier string, first, last int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-TARGETDURATION:3\n#EXT-X-MEDIA-SEQUENCE:%d\n#EXT-X-INDEPENDENT-SEGMENTS\n", first)
	for i := first; i <= last; i++ {
		fmt.Fprintf(&b, "#EXTINF:3.000000,\n#EXT-X-PROGRAM-DATE-TIME:2026-07-01T18:00:%02d.000+0000\nstream-%s-%d.ts\n", i, identifier, i)
	}
	return b.String()
}

// describe writes the numbers and the segments of a playlist on one line. A
// bar is a discontinuity.
func describe(p playlist) string {
	parts := []string{fmt.Sprintf("%d/%d:", p.sequence, p.discontinuitySequence)}
	for _, segment := range p.segments {
		if segment.discontinuity {
			parts = append(parts, "|")
		}
		name := strings.TrimSuffix(segment.lines[len(segment.lines)-1], ".ts")
		parts = append(parts, strings.TrimPrefix(name, "stream-"))
	}
	return strings.Join(parts, " ")
}

func TestPlaylistGoesOnWithAnotherTranscoder(t *testing.T) {
	const size = 4
	first := parsePlaylist(written("a", 3, 6))

	tests := []struct{ update, want string }{
		{written("b", 0, 0), "4/0: a-4 a-5 a-6 | b-0"},
		{written("b", 0, 2), "6/0: a-6 | b-0 b-1 b-2"},
		{written("b", 0, 3), "7/0: | b-0 b-1 b-2 b-3"},
		{written("b", 1, 4), "8/1: b-1 b-2 b-3 b-4"},
		{written("b", 9, 12), "16/1: b-9 b-10 b-11 b-12"},
	}
	for _, test := range tests {
		if got := describe(first.continueWith(parsePlaylist(test.update), size)); got != test.want {
			t.Errorf("got  %s\nwant %s", got, test.want)
		}
	}

	// A second change while the first one is still in the list.
	second := first.continueWith(parsePlaylist(written("b", 0, 1)), size)
	for update, want := range map[string]string{
		written("c", 0, 0): "6/0: a-6 | b-0 b-1 | c-0",
		written("c", 0, 1): "7/0: | b-0 b-1 | c-0 c-1",
		written("c", 0, 2): "8/1: b-1 | c-0 c-1 c-2",
		written("c", 1, 4): "10/2: c-1 c-2 c-3 c-4",
	} {
		if got := describe(second.continueWith(parsePlaylist(update), size)); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	}
}

func TestPlaylistIsWrittenAsItWasRead(t *testing.T) {
	first := parsePlaylist(written("a", 3, 4))
	content := first.continueWith(parsePlaylist(written("b", 0, 0)), 3).String()
	want := `#EXTM3U
#EXT-X-VERSION:6
#EXT-X-INDEPENDENT-SEGMENTS
#EXT-X-TARGETDURATION:3
#EXT-X-MEDIA-SEQUENCE:3
#EXT-X-DISCONTINUITY-SEQUENCE:0
#EXTINF:3.000000,
#EXT-X-PROGRAM-DATE-TIME:2026-07-01T18:00:03.000+0000
stream-a-3.ts
#EXTINF:3.000000,
#EXT-X-PROGRAM-DATE-TIME:2026-07-01T18:00:04.000+0000
stream-a-4.ts
#EXT-X-DISCONTINUITY
#EXTINF:3.000000,
#EXT-X-PROGRAM-DATE-TIME:2026-07-01T18:00:00.000+0000
stream-b-0.ts
`
	if content != want {
		t.Errorf("got\n%s\nwant\n%s", content, want)
	}
	if again := parsePlaylist(content).String(); again != content {
		t.Errorf("reading it again changes it to\n%s", again)
	}
}

type ignoredUploads struct{}

func (ignoredUploads) SegmentWritten(string)         {}
func (ignoredUploads) VariantPlaylistWritten(string) {}
func (ignoredUploads) MasterPlaylistWritten(string)  {}

func TestReceiverCarriesPlaylistsOn(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg := config.NewDefault()
	if err := os.MkdirAll(filepath.Join(cfg.HLSDirectory, "0"), 0o750); err != nil {
		t.Fatal(err)
	}
	s := NewFileWriterReceiverService(cfg, nil)
	s.callbacks = ignoredUploads{}

	put := func(content string) string {
		t.Helper()
		recorder := httptest.NewRecorder()
		s.uploadHandler(recorder, httptest.NewRequest(http.MethodPut, "/0/stream.m3u8", strings.NewReader(content)))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status %d", recorder.Code)
		}
		onDisk, err := os.ReadFile(filepath.Join(cfg.HLSDirectory, "0", "stream.m3u8"))
		if err != nil {
			t.Fatal(err)
		}
		return string(onDisk)
	}

	arrived := 0
	s.StartBroadcast("a", func() { arrived++ })
	if update := written("a", 0, 2); put(update) != update {
		t.Error("the playlist of the first transcoder was changed")
	}
	put(written("a", 0, 3))
	if arrived != 1 {
		t.Errorf("heard of the first video %d times, want once", arrived)
	}

	if err := s.ContinueBroadcast("b", 5, 2, func() { arrived++ }); err != nil {
		t.Fatal(err)
	}
	// The last update of the first transcoder is late.
	put(written("a", 0, 4))
	if arrived != 1 {
		t.Error("a late update counts as new video")
	}
	if got, want := describe(parsePlaylist(put(written("b", 0, 0)))), "0/0: a-0 a-1 a-2 a-3"; got != want {
		t.Errorf("too little new video is shown: got %s, want %s", got, want)
	}
	if got, want := describe(parsePlaylist(put(written("b", 0, 1)))), "1/0: a-1 a-2 a-3 | b-0 b-1"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if arrived != 2 {
		t.Error("the new video was not noticed")
	}

	// The end was added to the playlist, and the last update is late.
	s.EndBroadcast()
	end := put(written("offline", 0, 0))
	if !strings.Contains(end, "stream-offline-0.ts") {
		t.Errorf("the offline clip is refused, players see\n%s", end)
	}
	if put(written("b", 0, 2)) != end {
		t.Error("a late update undid the end of the broadcast")
	}
}
