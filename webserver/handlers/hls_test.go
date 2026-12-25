package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
)

func TestHandleHLSRequestRejectsPathTraversal(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/hls/../outside.ts", nil)
	w := httptest.NewRecorder()

	(&Handlers{cfg: &config.Config{HLSDirectory: filepath.Join(t.TempDir(), "hls")}}).HandleHLSRequest(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}
