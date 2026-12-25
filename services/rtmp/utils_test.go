package rtmp

import (
	"strings"
	"testing"
)

func Test_secretMatch(t *testing.T) {
	tests := []struct {
		name      string
		streamKey string
		path      string
		want      bool
	}{
		{"positive", "abc", "/live/abc", true},
		{"negative", "abc", "/live/def", false},
		{"positive with numbers", "abc123", "/live/abc123", true},
		{"negative with numbers", "abc123", "/live/def456", false},
		{"positive with url chars", "one/two/three", "/live/one/two/three", true},
		{"negative with url chars", "one/two/three", "/live/four/five/six", false},
		{"check the entire secret", "three", "/live/one/two/three", false},
		{"with /live/ in secret", "one/live/three", "/live/one/live/three", true},
		{"bad path", "anything", "nonsense", false},
		{"missing secret", "abc", "/live/", false},
		{"missing secret and missing last slash", "abc", "/live", false},
		{"streamkey before /live/", "streamkey", "/streamkey/live", false},
		{"missing /live/", "anything", "/something/else", false},
		{"stuff before and after /live/", "after", "/before/live/after", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := secretMatch(tt.streamKey, tt.path); got != tt.want {
				t.Errorf("secretMatch() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Whoever has a stream key decides what is in there, and it must not end the
// server.
func TestCodecsOfAnyKind(t *testing.T) {
	for _, codec := range []any{true, false, []any{}, map[string]any{"a": 1.0}, 1e300, -1.0, "", 5} {
		if got := getAudioCodec(codec); got != unknownString {
			t.Errorf("audio %v is %q", codec, got)
		}
		if got := getVideoCodec(codec); got != unknownString {
			t.Errorf("video %v is %q", codec, got)
		}
	}
	if got := getVideoCodec("avc1"); got != "avc1" {
		t.Errorf("a name is %q", got)
	}
	if got := getVideoCodec(strings.Repeat("x", 5000)); len(got) > maxDescriptionLength {
		t.Errorf("a name has %d characters", len(got))
	}
}
