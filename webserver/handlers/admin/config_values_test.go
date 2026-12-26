package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A setting of the wrong kind is refused, and does not end in a panic.
func TestSettingsOfTheWrongKind(t *testing.T) {
	a := &Admin{}
	for name, test := range map[string]struct {
		set  http.HandlerFunc
		body string
	}{
		"tags that are no list":     {a.SetTags, `{"value": 5}`},
		"no tags":                   {a.SetTags, `{"value": null}`},
		"a tag that is a number":    {a.SetTags, `{"value": ["a", 5]}`},
		"a title that is a list":    {a.SetStreamTitle, `{"value": []}`},
		"a name that is an object":  {a.SetServerName, `{"value": {}}`},
		"a switch that is a text":   {a.SetNSFW, `{"value": "true"}`},
		"a port that is a text":     {a.SetRTMPServerPort, `{"value": "1935"}`},
		"nothing":                   {a.SetChatDisabled, `{}`},
		"a negative bitrate":        {a.SetStreamOutputVariants, `{"value": [{"videoBitrate": -200}]}`},
		"a framerate without end":   {a.SetStreamOutputVariants, `{"value": [{"framerate": 100000}]}`},
		"a list of domains that is": {a.SetFederationBlockDomains, `{"value": [1]}`},
	} {
		rec := httptest.NewRecorder()
		test.set(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body)))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, %s", name, rec.Code, rec.Body)
		}
	}
}

// The server runs the file that is set here.
func TestFfmpegPathIsNotJustAnyProgram(t *testing.T) {
	for path, allowed := range map[string]bool{
		"/usr/bin/ffmpeg":            true,
		"./ffmpeg":                   true,
		"/opt/ffmpeg-7.1/ffmpeg-7.1": true,
		`C:\tools\ffmpeg.exe`:        true,
		"/usr/lib/my-FFmpeg":         true,
		"/bin/sh":                    false,
		"/opt/ffmpeg/sh":             false,
		`C:\ffmpeg\cmd.exe`:          false,
		"/bin/sh\nffmpeg":            false,
		"":                           false,
	} {
		if ffmpegProgram.MatchString(path) != allowed {
			t.Errorf("%q: want allowed = %v", path, allowed)
		}
	}

	a := &Admin{}
	rec := httptest.NewRecorder()
	a.SetFfmpegPath(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"value": "/bin/sh"}`)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "ffmpeg") {
		t.Errorf("status %d, %s", rec.Code, rec.Body)
	}
}
