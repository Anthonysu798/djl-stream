package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/persistence/migrations"
	"github.com/Anthonysu798/djl-stream/services/activitypub"
	apPersistence "github.com/Anthonysu798/djl-stream/services/activitypub/persistence"
	"github.com/Anthonysu798/djl-stream/services/activitypub/persistence/followersrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

// The offset counts activities, not pages, so the second page of three with two
// per page starts at the third activity.
func TestFederatedActionsPagination(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := migrations.Run(ds.DB, t.TempDir()); err != nil {
		t.Fatal(err)
	}

	store := apPersistence.New(ds, nil)
	start := time.Now()
	for i := range 3 {
		iri := fmt.Sprintf("https://example.com/activity/%d", i)
		if err := store.SaveInboundFediverseActivity(iri, "https://example.com/user", "FEDIVERSE_ENGAGEMENT_LIKE", start.Add(-time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	admin := &Admin{activitypub: activitypub.New(activitypub.Deps{
		Datastore:           ds,
		FollowersRepository: followersrepository.New(ds),
	})}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/admin/federation/actions?offset=2&limit=2", nil)
	middleware.HandlePagination(admin.GetFederatedActions)(recorder, request)

	var response struct {
		Total   int `json:"total"`
		Results []struct {
			IRI string `json:"iri"`
		} `json:"results"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Total != 3 || len(response.Results) != 1 || response.Results[0].IRI != "https://example.com/activity/2" {
		t.Fatalf("second page = %+v, want only the third of 3 activities", response)
	}
}
