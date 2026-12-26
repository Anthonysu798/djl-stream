package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestChannelHandle(t *testing.T) {
	for address, want := range map[string]string{
		"/somebody":         "somebody",
		"/Some_body99/":     "Some_body99",
		"/main":             "main",
		"/Main":             "Main",
		"/browse":           "",
		"/Admin":            "",
		"/ab":               "",
		"/some.body":        "",
		"/somebody/videos":  "",
		"/category/music":   "",
		"/category/../main": "",
	} {
		if got := channelHandle(address); got != want {
			t.Errorf("channelHandle(%q) = %q, want %q", address, got, want)
		}
	}
}

func TestCategorySlug(t *testing.T) {
	for address, want := range map[string]string{
		"/category/music":       "music",
		"/category/dj-sets/":    "dj-sets",
		"/category/":            "",
		"/category/../channel/": "",
		"/category/Music":       "",
		"/category/music/more":  "",
		"/music":                "",
	} {
		if got := categorySlug(address); got != want {
			t.Errorf("categorySlug(%q) = %q, want %q", address, got, want)
		}
	}
}

// useWebFiles replaces the exported pages, which are only there after a build.
func useWebFiles(t *testing.T, files map[string]string) {
	t.Helper()
	pages := fstest.MapFS{}
	for name, content := range files {
		pages[name] = &fstest.MapFile{Data: []byte(content)}
	}
	before, server := webFiles, staticServer
	webFiles, staticServer = pages, http.FileServer(http.FS(pages))
	webETags.Clear()
	t.Cleanup(func() {
		webFiles, staticServer = before, server
		webETags.Clear()
	})
}

func TestMissingPageKeepsItsStatus(t *testing.T) {
	useWebFiles(t, map[string]string{channelPage: "the page of a channel"})
	request := httptest.NewRequest(http.MethodGet, "/nobody", nil)
	first := httptest.NewRecorder()
	serveWebPage(first, request, channelPage, http.StatusOK)

	// A browser that knows the page must hear that the channel is gone.
	request.Header.Set("If-None-Match", first.Header().Get("ETag"))
	response := httptest.NewRecorder()
	serveWebPage(response, request, channelPage, http.StatusNotFound)
	if response.Code != http.StatusNotFound || response.Body.String() != "the page of a channel" {
		t.Errorf("got %d %q, want the page with status 404", response.Code, response.Body)
	}
	if etag := response.Header().Get("ETag"); etag != "" {
		t.Errorf("the missing page has the ETag %s", etag)
	}

	unchanged := httptest.NewRecorder()
	serveWebPage(unchanged, request, channelPage, http.StatusOK)
	if unchanged.Code != http.StatusNotModified {
		t.Errorf("status = %d for a page the browser has, want 304", unchanged.Code)
	}
}
