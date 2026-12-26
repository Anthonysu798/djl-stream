package handlers

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func getWeb(t *testing.T, path, ifNoneMatch string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}
	w := httptest.NewRecorder()
	(&Handlers{}).IndexHandler(w, req)
	return w.Result()
}

func TestWebFilesWithFixedNamesAreRevalidated(t *testing.T) {
	for _, path := range []string{"/ui-boot.js", "/serviceWorker.js", "/sw.js", "/styles/plugin.css", "/admin/login/"} {
		t.Run(path, func(t *testing.T) {
			first := getWeb(t, path, "")
			if first.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200", first.StatusCode)
			}
			if got := first.Header.Get("Cache-Control"); got != "no-cache" {
				t.Errorf("Cache-Control = %q, want no-cache", got)
			}

			etag := first.Header.Get("ETag")
			if etag == "" {
				t.Fatal("no ETag")
			}
			if got := getWeb(t, path, etag).StatusCode; got != http.StatusNotModified {
				t.Errorf("status with the current ETag = %d, want 304", got)
			}
			if got := getWeb(t, path, `W/"old"`).StatusCode; got != http.StatusOK {
				t.Errorf("status with an old ETag = %d, want 200", got)
			}
		})
	}
}

func TestHashedWebFilesAreImmutable(t *testing.T) {
	files, err := fs.Glob(webFiles, "_next/static/chunks/*.js")
	if err != nil || len(files) == 0 {
		t.Fatalf("no hashed files in the web build: %v", err)
	}

	resp := getWeb(t, "/"+files[0], "")
	if got := resp.Header.Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Errorf("Cache-Control = %q, want immutable", got)
	}
	if resp.Header.Get("ETag") == "" {
		t.Error("no ETag")
	}
}

func TestMissingWebFileIsNotCached(t *testing.T) {
	resp := getWeb(t, "/_next/static/chunks/gone.js", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if got := resp.Header.Get("Cache-Control") + resp.Header.Get("ETag"); got != "" {
		t.Errorf("caching headers = %q, want none", got)
	}
}

func TestAddressWithoutAPage(t *testing.T) {
	useWebFiles(t, map[string]string{missingPage: "nothing here", "help/index.html": "the help", "embed/video/index.html": "the player", "logo.svg": "a logo"})
	for name, test := range map[string]struct {
		address, accept string
		status          int
		body            string
	}{
		"a missing page":           {"/help/nothing/", "text/html,*/*;q=0.8", http.StatusNotFound, "nothing here"},
		"one out of the directory": {"/../secret", "text/html", http.StatusNotFound, "nothing here"},
		"a missing file":           {"/nothing.js", "*/*", http.StatusNotFound, "404 page not found\n"},
		"a directory":              {"/embed/", "text/html", http.StatusNotFound, "nothing here"},
		"a directory for programs": {"/embed/", "*/*", http.StatusNotFound, "404 page not found\n"},
		"a page":                   {"/help/", "text/html", http.StatusOK, "the help"},
		"a file":                   {"/logo.svg", "text/html", http.StatusOK, "a logo"},
	} {
		request := httptest.NewRequest(http.MethodGet, test.address, nil)
		request.Header.Set("Accept", test.accept)
		response := httptest.NewRecorder()
		serveWeb(response, request)
		if response.Code != test.status || response.Body.String() != test.body {
			t.Errorf("%s: got %d %q, want %d %q", name, response.Code, response.Body, test.status, test.body)
		}
	}
}
