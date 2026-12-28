package handlers

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/andybalholm/brotli"
)

func requestWeb(handler http.HandlerFunc, method, path string, headers map[string]string) *http.Response {
	req := httptest.NewRequest(method, path, nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	handler(w, req)
	return w.Result()
}

func unpack(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	var body io.Reader = resp.Body
	switch encoding := resp.Header.Get("Content-Encoding"); encoding {
	case "":
	case "br":
		body = brotli.NewReader(resp.Body)
	case "gzip":
		unzipped, err := gzip.NewReader(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		body = unzipped
	default:
		t.Fatalf("Content-Encoding = %q", encoding)
	}
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func aScript(t *testing.T) string {
	t.Helper()
	files, err := fs.Glob(webFiles, "_next/static/chunks/*.js")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts in the web build: %v", err)
	}
	return files[0]
}

func TestWebFilesAreSentCompressed(t *testing.T) {
	script := aScript(t)
	pages := map[string]string{"/" + script: script, "/ui-boot.js": "ui-boot.js", "/browse/": "browse/index.html"}
	for path, file := range pages {
		want, err := fs.ReadFile(webFiles, file)
		if err != nil {
			t.Fatal(err)
		}
		plain := requestWeb(serveWeb, http.MethodGet, path, nil)
		for accept, encoding := range map[string]string{
			"gzip, deflate, br, zstd": "br",
			"gzip, deflate":           "gzip",
			"br;q=0, gzip;q=0.5":      "gzip",
			"GZIP":                    "gzip",
			"gzip;q=1, br;q=0.1":      "gzip",
			"gzip;q=0.5;foo=bar":      "gzip",
			"gzip;Q=0":                "",
			"gzip;q=0":                "",
			"identity":                "",
		} {
			t.Run(path+" "+accept, func(t *testing.T) {
				resp := requestWeb(serveWeb, http.MethodGet, path, map[string]string{"Accept-Encoding": accept})
				if got := resp.Header.Get("Content-Encoding"); got != encoding {
					t.Fatalf("Content-Encoding = %q, want %q", got, encoding)
				}
				for _, name := range []string{"Content-Type", "Cache-Control", "ETag"} {
					if got, want := resp.Header.Get(name), plain.Header.Get(name); got != want || got == "" {
						t.Errorf("%s = %q, want %q as without compression", name, got, want)
					}
				}
				if encoding != "" {
					if resp.Header.Get("Accept-Ranges") != "" {
						t.Error("ranges of a compressed file are offered")
					}
					if got := resp.Header.Get("Vary"); got != "Accept-Encoding" {
						t.Errorf("Vary = %q", got)
					}
				}
				length := resp.Header.Get("Content-Length")
				body, _ := io.ReadAll(resp.Body)
				if length != strconv.Itoa(len(body)) {
					t.Errorf("Content-Length = %q for %d bytes", length, len(body))
				}
				resp.Body = io.NopCloser(bytes.NewReader(body))
				if !bytes.Equal(unpack(t, resp), want) {
					t.Error("the file came out different")
				}
			})
		}
	}
}

func TestCompressedWebFilesAreRevalidated(t *testing.T) {
	accept := map[string]string{"Accept-Encoding": "br"}
	etag := requestWeb(serveWeb, http.MethodGet, "/ui-boot.js", accept).Header.Get("ETag")
	resp := requestWeb(serveWeb, http.MethodGet, "/ui-boot.js", map[string]string{"Accept-Encoding": "br", "If-None-Match": etag})
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusNotModified || len(body) != 0 || resp.Header.Get("Content-Encoding") != "" {
		t.Errorf("got status %d, %d bytes, Content-Encoding %q; want 304 and nothing else", resp.StatusCode, len(body), resp.Header.Get("Content-Encoding"))
	}
	if head := requestWeb(serveWeb, http.MethodHead, "/ui-boot.js", accept); head.StatusCode != http.StatusOK || head.Header.Get("Content-Encoding") != "br" {
		t.Errorf("HEAD: status %d, Content-Encoding %q", head.StatusCode, head.Header.Get("Content-Encoding"))
	}
}

func TestRangesAndPicturesAreNotCompressed(t *testing.T) {
	resp := requestWeb(serveWeb, http.MethodGet, "/ui-boot.js", map[string]string{"Accept-Encoding": "br", "Range": "bytes=0-9"})
	if body, _ := io.ReadAll(resp.Body); resp.StatusCode != http.StatusPartialContent || len(body) != 10 {
		t.Errorf("a range: status %d, %d bytes", resp.StatusCode, len(body))
	}

	pictures, _ := fs.Glob(webFiles, "img/*.png")
	if len(pictures) == 0 {
		t.Skip("no pictures in the web build")
	}
	resp = requestWeb(serveWeb, http.MethodGet, "/"+pictures[0], map[string]string{"Accept-Encoding": "br"})
	if got := resp.Header.Get("Content-Encoding"); got != "" {
		t.Errorf("a picture was compressed with %q", got)
	}
}

func TestExportedPagesAreSentCompressed(t *testing.T) {
	want, err := fs.ReadFile(webFiles, missingPage)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{http.StatusOK, http.StatusNotFound} {
		resp := requestWeb(func(w http.ResponseWriter, r *http.Request) { serveWebPage(w, r, missingPage, status) },
			http.MethodGet, "/somebody/", map[string]string{"Accept-Encoding": "gzip"})
		if resp.StatusCode != status || resp.Header.Get("Content-Encoding") != "gzip" {
			t.Errorf("status %d, Content-Encoding %q, want %d and gzip", resp.StatusCode, resp.Header.Get("Content-Encoding"), status)
		}
		if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("Content-Type = %q", got)
		}
		if !bytes.Equal(unpack(t, resp), want) {
			t.Error("the page came out different")
		}
	}
}

func TestManyVisitorsShareOneCompressedCopy(t *testing.T) {
	name := aScript(t)
	copies := make([][]byte, 16)
	var visitors sync.WaitGroup
	for i := range copies {
		visitors.Go(func() { copies[i] = compressedWebFile(name, "br") })
	}
	visitors.Wait()
	for _, data := range copies {
		if len(data) == 0 || &data[0] != &copies[0][0] {
			t.Fatal("a file was compressed more than once")
		}
	}
}

func BenchmarkWebFile(b *testing.B) {
	files, _ := fs.Glob(webFiles, "_next/static/chunks/*.js")
	for b.Loop() {
		requestWeb(serveWeb, http.MethodGet, "/"+files[0], map[string]string{"Accept-Encoding": "gzip"})
	}
}
