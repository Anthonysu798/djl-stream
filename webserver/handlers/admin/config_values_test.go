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
