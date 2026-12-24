package indieauth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ia "github.com/Anthonysu798/djl-stream/auth/indieauth"
	"github.com/Anthonysu798/djl-stream/models"
)

func TestStartingSignInsIsLimited(t *testing.T) {
	h := New(Deps{IndieAuth: ia.New(ia.Deps{})})
	start := func(address string) int {
		// Turned down before this server contacts anyone.
		req := httptest.NewRequest(http.MethodPost, "/api/auth/indieauth?accessToken=token", strings.NewReader(`{"authHost":"not a url"}`))
		req.RemoteAddr = address
		rec := httptest.NewRecorder()
		h.StartAuthFlow(models.User{}, rec, req)
		return rec.Code
	}

	for i := range signInsPerAddress {
		if got := start("198.51.100.7:80"); got != http.StatusBadRequest {
			t.Fatalf("sign-in %d: status = %d", i+1, got)
		}
	}
	if got := start("198.51.100.7:80"); got != http.StatusTooManyRequests {
		t.Errorf("status over the limit = %d, want %d", got, http.StatusTooManyRequests)
	}
	if got := start("198.51.100.8:80"); got != http.StatusBadRequest {
		t.Errorf("another address: status = %d", got)
	}
}
