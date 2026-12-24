package configrepository

import (
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
)

func TestPrivateStreamRoundTrip(t *testing.T) {
	repo := newAutoplayTestRepo(t)
	if settings, err := repo.GetPrivateStream(); err != nil || settings.Enabled {
		t.Fatalf("a new server: %+v, %v", settings, err)
	}

	want := models.PrivateStream{Enabled: true, PasswordHash: "hash", GuestKey: "key", SessionKey: []byte{1, 2}, SessionsSince: time.Now()}
	if err := repo.SetPrivateStream(want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetPrivateStream()
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.PasswordHash != want.PasswordHash || got.GuestKey != want.GuestKey ||
		string(got.SessionKey) != string(want.SessionKey) || !got.SessionsSince.Equal(want.SessionsSince) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestPrivateStreamPausesFederation(t *testing.T) {
	repo := newAutoplayTestRepo(t)
	if err := repo.SetFederationEnabled(true); err != nil {
		t.Fatal(err)
	}
	if repo.GetFederationEnabled() {
		t.Error("federation is on without an address")
	}
	if err := repo.SetServerURL("https://live.example.com"); err != nil {
		t.Fatal(err)
	}
	for _, private := range []bool{true, false} {
		if err := repo.SetPrivateStream(models.PrivateStream{Enabled: private}); err != nil {
			t.Fatal(err)
		}
		if got := repo.GetFederationEnabled(); got == private {
			t.Errorf("private %v: federation is on: %v", private, got)
		}
		if !repo.GetFederationSetting() {
			t.Error("the owner's choice was lost")
		}
	}
}

func TestUnreadablePrivateStreamIsPrivate(t *testing.T) {
	repo := newAutoplayTestRepo(t).(*SqlConfigRepository)
	repo.datastore.SetCachedValue(privateStreamKey, []byte("not a setting"))
	if _, err := repo.GetPrivateStream(); err == nil {
		t.Error("no error for a setting that cannot be read")
	}
	if !repo.IsStreamPrivate() {
		t.Error("a setting that cannot be read makes the stream public")
	}
}
