package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
)

// The name that a new server comes with is for the admin, which asks for
// another one.
func TestNewSiteHasAPublicName(t *testing.T) {
	site := newPageSite(t)
	if err := site.configRepository.SetServerName(config.GetDefaults().Name); err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{"/", "/vinylbea/", "/category/music/", "/main/"} {
		page := site.get(address, discordBot).Body.String()
		wantParts(t, page, "DJL Stream")
		if strings.Contains(page, config.GetDefaults().Name) {
			t.Errorf("%s has the name for the admin:\n%s", address, page)
		}
	}
	content, err := site.startPageContent(httptest.NewRequest(http.MethodGet, "/", nil), "", true)
	if err != nil || content.Name != "DJL Stream" {
		t.Errorf("the start page is called %q, %v", content.Name, err)
	}
}
