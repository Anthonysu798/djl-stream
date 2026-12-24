package utils

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadLimited(t *testing.T) {
	for size, ok := range map[int]bool{0: true, 9: true, 10: true, 11: false} {
		data, err := ReadLimited(strings.NewReader(strings.Repeat("a", size)), 10)
		if (err == nil) != ok || (ok && len(data) != size) {
			t.Errorf("%d bytes: read %d, %v", size, len(data), err)
		}
	}
}

func TestReadLimitedMeasuresAfterDecompression(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		zipped := gzip.NewWriter(w)
		_, _ = io.CopyN(zipped, zeros{}, 2*MaxResponseBytes)
		_ = zipped.Close()
	}))
	defer server.Close()

	response, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if data, err := ReadLimited(response.Body, MaxResponseBytes); err == nil {
		t.Errorf("read %d bytes", len(data))
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}
