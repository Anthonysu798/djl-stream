package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
)

func TestRequestAcceptsVideo(t *testing.T) {
	tests := []struct {
		name   string
		accept []string
		want   bool
	}{
		{
			name:   "video media type",
			accept: []string{"video/mp4"},
			want:   true,
		},
		{
			name:   "video wildcard with parameters",
			accept: []string{"text/html, video/*; q=0.5"},
			want:   true,
		},
		{
			name:   "HLS media type",
			accept: []string{"application/vnd.apple.mpegurl"},
			want:   true,
		},
		{
			name:   "legacy HLS media type",
			accept: []string{"application/x-mpegURL"},
			want:   true,
		},
		{
			name:   "separate video accept header",
			accept: []string{"text/html", "video/webm"},
			want:   true,
		},
		{
			name:   "unacceptable video media type",
			accept: []string{"video/mp4; q=0"},
			want:   false,
		},
		{
			name:   "invalid quality",
			accept: []string{"video/mp4; q=2"},
			want:   false,
		},
		{
			name:   "web media types",
			accept: []string{"text/html, application/xhtml+xml, image/avif"},
			want:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, accept := range test.accept {
				req.Header.Add("Accept", accept)
			}

			if got := requestAcceptsVideo(req); got != test.want {
				t.Errorf("requestAcceptsVideo() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestIndexHandlerRedirectsVideoRequestToHLS(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept", "video/mp4")
	response := httptest.NewRecorder()

	newPageSite(t).IndexHandler(response, req)

	if response.Code != http.StatusTemporaryRedirect {
		t.Errorf("status = %d, want %d", response.Code, http.StatusTemporaryRedirect)
	}
	if location := response.Header().Get("Location"); location != "/hls/stream.m3u8" {
		t.Errorf("Location = %q, want %q", location, "/hls/stream.m3u8")
	}
}

// ownStreamSecrets are what newPrivateSite tells about the server's own stream.
var ownStreamSecrets = []string{
	"secret title", "secret summary", "secrettag", "secret content", "secret.example", "thumbnail", "embed/video", "m3u8",
	"online", "viewerCount", "extraPageContent", "streamTitle",
}

func setPrivate(t *testing.T, site *pageSite, enabled bool) {
	t.Helper()
	password := "a family password"
	if err := site.privateStream.Update(privatestream.Change{Enabled: &enabled, Password: &password}); err != nil {
		t.Fatal(err)
	}
}

// newPrivateSite is a server whose own stream takes a password.
func newPrivateSite(t *testing.T) *pageSite {
	t.Helper()
	site := newPageSite(t)
	settings := site.configRepository
	for _, err := range []error{
		settings.SetStreamTitle("secret title"),
		settings.SetServerSummary("secret summary"),
		settings.SetServerMetadataTags([]string{"secrettag"}),
		settings.SetExtraPageBodyContent("secret content"),
		settings.SetSocialHandles([]models.SocialHandle{{Platform: "site", URL: "https://secret.example"}}),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	setPrivate(t, site, true)
	return site
}

func wantNoSecrets(t *testing.T, page string) {
	t.Helper()
	for _, secret := range ownStreamSecrets {
		if strings.Contains(page, secret) {
			t.Errorf("the page tells %q about a private stream:\n%s", secret, page)
		}
	}
}

func TestStartPageTellsNothingAboutAPrivateStream(t *testing.T) {
	site := newPrivateSite(t)
	response := site.get("/", browser)
	if response.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", response.Code)
	}
	// The rest of the page is the web app, which has names like "online".
	for _, secret := range ownStreamSecrets[:5] {
		if strings.Contains(response.Body.String(), secret) {
			t.Errorf("the page tells %q about a private stream", secret)
		}
	}

	content, err := site.startPageContent(httptest.NewRequest(http.MethodGet, "/", nil), "nonce", true)
	if err != nil {
		t.Fatal(err)
	}
	all := fmt.Sprintf("%+v", content)
	wantParts(t, all, "Night <Radio>", "logo/external")
	wantNoSecrets(t, all)
}

func TestStartPageForBotsTellsNothingAboutAPrivateStream(t *testing.T) {
	site := newPrivateSite(t)
	for _, address := range []string{"/", "/main/"} {
		page := site.get(address, discordBot).Body.String()
		wantParts(t, page, "<title>Night &lt;Radio&gt;</title>", "https://live.example.com/logo/external")
		wantNoSecrets(t, page)
	}
}

func TestCachedStartPageDoesNotMixPublicAndPrivate(t *testing.T) {
	site := newPrivateSite(t)
	private := site.get("/", discordBot).Body.String()

	setPrivate(t, site, false)
	wantParts(t, site.get("/", discordBot).Body.String(), "secret summary", "secrettag")

	setPrivate(t, site, true)
	if got := site.get("/", discordBot).Body.String(); got != private {
		t.Errorf("the page of the public stream is still there:\n%s", got)
	}
}

func TestPlayersAreNotSentToAPrivateStream(t *testing.T) {
	site := newPrivateSite(t)
	if response := site.get("/", "VLC/3.0.20 LibVLC/3.0.20"); response.Code != http.StatusOK || response.Header().Get("Location") != "" {
		t.Errorf("a player gets %d and is sent to %q, want the page", response.Code, response.Header().Get("Location"))
	}

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept", "video/mp4")
	response := httptest.NewRecorder()
	site.IndexHandler(response, request)
	if response.Code != http.StatusOK {
		t.Errorf("status = %d for a request that accepts video, want 200", response.Code)
	}
}

func TestSitemapTellsNothingAboutAPrivateStream(t *testing.T) {
	response := httptest.NewRecorder()
	newPrivateSite(t).GetSitemap(response, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	if response.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", response.Code)
	}
	wantParts(t, response.Body.String(), "<loc>https://live.example.com/</loc>")
	wantNoSecrets(t, response.Body.String())
	if strings.Contains(response.Body.String(), "/main") {
		t.Error("the sitemap has the channel of a private stream")
	}
}
