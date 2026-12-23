package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
)

func TestSetServerURLClearing(t *testing.T) {
	configRepository := configrepository.New(testDatastore)
	set := func(value string) bool {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/config/serverurl", strings.NewReader(makeConfigValueBody(value)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		testAdmin.SetServerURL(w, req)
		return parseResponse(t, w).Success
	}
	t.Cleanup(func() {
		_ = configRepository.SetFederationEnabled(false)
		_ = configRepository.SetServerURL("")
	})

	const url = "https://stream.example.com"
	if err := configRepository.SetFederationEnabled(true); err != nil {
		t.Fatal(err)
	}
	if !set(url + "/") {
		t.Fatal("expected a valid address to be accepted")
	}
	if set("") {
		t.Error("expected the address to stay while federation needs it")
	}
	if got := configRepository.GetServerURL(); got != url {
		t.Errorf("address = %q, want %q", got, url)
	}

	if err := configRepository.SetFederationEnabled(false); err != nil {
		t.Fatal(err)
	}
	if !set("") {
		t.Error("expected the address to be removable without federation")
	}
	if got := configRepository.GetServerURL(); got != "" {
		t.Errorf("address = %q, want it removed", got)
	}
	if set("not an address") {
		t.Error("expected an invalid address to be refused")
	}
}
