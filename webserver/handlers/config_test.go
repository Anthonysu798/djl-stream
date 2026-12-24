package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConfigDoesNotCountFollowersWithoutFederation(t *testing.T) {
	if err := testHandlers.configRepository.SetFederationEnabled(false); err != nil {
		t.Fatal(err)
	}

	// testHandlers has no federation service, so asking it for followers panics.
	got := testHandlers.getConfigResponse(httptest.NewRequest(http.MethodGet, "/api/config", nil))
	if got.Federation != (federationConfigResponse{}) {
		t.Errorf("federation = %+v, want nothing", got.Federation)
	}
}
