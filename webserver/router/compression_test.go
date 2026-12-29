package router

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPCompressionAdapterStreamsSSEWithoutCompression(t *testing.T) {
	compress, err := newHTTPCompressionAdapter()
	if err != nil {
		t.Fatal(err)
	}

	flushed := make(chan struct{})
	release := make(chan struct{})

	handler := compress(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if _, err := io.WriteString(w, ": connected\n\n"); err != nil {
			t.Error(err)
			return
		}
		w.(http.Flusher).Flush()
		close(flushed)
		<-release
	}))
	server := httptest.NewServer(handler)
	defer server.Close()
	defer close(release)

	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "gzip")

	response := make(chan *http.Response, 1)
	go func() {
		resp, requestErr := client.Do(req)
		if requestErr != nil {
			t.Errorf("request: %v", requestErr)
			return
		}
		response <- resp
	}()

	select {
	case <-flushed:
	case <-time.After(20 * time.Second):
		t.Fatal("SSE handler did not flush the initial comment")
	}

	var resp *http.Response
	select {
	case resp = <-response:
	case <-time.After(20 * time.Second):
		t.Fatal("SSE response headers were not delivered")
	}
	defer resp.Body.Close()

	if got := resp.Header.Get("Content-Encoding"); got != "" {
		t.Fatalf("Content-Encoding = %q, want empty", got)
	}
	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if line != ": connected\n" {
		t.Fatalf("first SSE line = %q", line)
	}
}

func TestHTTPCompressionAdapterStillCompressesJSON(t *testing.T) {
	compress, err := newHTTPCompressionAdapter()
	if err != nil {
		t.Fatal(err)
	}

	handler := compress(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, strings.Repeat("x", 1024))
	}))
	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if got := resp.Header.Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", got)
	}
}

func compressedServer(t *testing.T, contentType, body string) *httptest.Server {
	t.Helper()
	compress, err := newHTTPCompressionAdapter()
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(compress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(body))
	})))
	t.Cleanup(server.Close)
	return server
}

func getCompressed(t *testing.T, server *httptest.Server, byteRange string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	if byteRange != "" {
		req.Header.Set("Range", byteRange)
	}
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(body)
}

func TestHTTPCompressionAdapterLeavesBinaryFilesAlone(t *testing.T) {
	want := strings.Repeat("0123456789", 100)
	for _, contentType := range []string{"video/mp2t", "video/mp4", "font/woff2", "image/png", "image/jpeg", "image/gif", "application/octet-stream"} {
		t.Run(contentType, func(t *testing.T) {
			server := compressedServer(t, contentType, want)

			resp, body := getCompressed(t, server, "")
			if got := resp.Header.Get("Content-Encoding"); got != "" {
				t.Errorf("Content-Encoding = %q, want empty", got)
			}
			if resp.ContentLength != int64(len(want)) || body != want {
				t.Errorf("got %d bytes with Content-Length %d, want %d of both", len(body), resp.ContentLength, len(want))
			}

			resp, body = getCompressed(t, server, "bytes=10-14")
			if resp.StatusCode != http.StatusPartialContent || body != "01234" {
				t.Errorf("range: status %d and body %q, want 206 and 01234", resp.StatusCode, body)
			}
			if got := resp.Header.Get("Content-Range"); got != "bytes 10-14/1000" {
				t.Errorf("Content-Range = %q", got)
			}
		})
	}
}

func TestHTTPCompressionAdapterCompressesText(t *testing.T) {
	for _, contentType := range []string{
		"text/html; charset=utf-8", "text/javascript; charset=utf-8", "text/css; charset=utf-8",
		"application/json", "application/activity+json", "application/x-mpegURL", "image/svg+xml",
	} {
		t.Run(contentType, func(t *testing.T) {
			resp, body := getCompressed(t, compressedServer(t, contentType, strings.Repeat("x", 1000)), "")
			if resp.Header.Get("Content-Encoding") == "" || len(body) >= 1000 {
				t.Errorf("got %d bytes with Content-Encoding %q, want them compressed", len(body), resp.Header.Get("Content-Encoding"))
			}
		})
	}
}

func TestRecordingsAnnounceRanges(t *testing.T) {
	compress, err := newHTTPCompressionAdapter()
	if err != nil {
		t.Fatal(err)
	}
	handler := compress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "recording.mp4", time.Now(), strings.NewReader("video"))
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/admin/recordings/2026-12-24_19-30-05", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if got := recorder.Header().Get("Accept-Ranges"); got != "bytes" {
		t.Errorf("Accept-Ranges = %q, want bytes", got)
	}
}
