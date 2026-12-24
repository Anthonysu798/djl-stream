package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

func TestActivityPubReachesTheHandlers(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := configrepository.New(ds)
	handler := (&Middleware{configRepository: cfg}).RequireActivityPubOrRedirect(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})

	for _, tc := range []struct {
		name                 string
		isEnabled, isPrivate bool
		want                 int
	}{
		{"off", false, false, http.StatusMethodNotAllowed},
		{"off and private", false, true, http.StatusMethodNotAllowed},
		{"on", true, false, http.StatusTeapot},
		// They answer with the key of the actor and nothing else.
		{"paused, because the stream is private", true, true, http.StatusTeapot},
	} {
		if err := cfg.SetFederationEnabled(tc.isEnabled); err != nil {
			t.Fatal(err)
		}
		if err := cfg.SetPrivateStream(models.PrivateStream{Enabled: tc.isPrivate}); err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodGet, "/federation/user/live", nil)
		r.Header.Set("Accept", "application/activity+json")
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, w.Code, tc.want)
		}
	}
}
