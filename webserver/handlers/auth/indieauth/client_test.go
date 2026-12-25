package indieauth

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	ia "github.com/Anthonysu798/djl-stream/auth/indieauth"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

func TestStartingSignInsIsLimited(t *testing.T) {
	h := New(Deps{IndieAuth: ia.New(ia.Deps{}), UserRepository: newUsers(t)})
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

// newUsers returns a repository without anybody in it.
func newUsers(t *testing.T) userrepository.UserRepository {
	t.Helper()
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "users.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	return userrepository.New(ds)
}
