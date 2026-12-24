package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	apcrypto "github.com/Anthonysu798/djl-stream/services/activitypub/crypto"
)

// Other servers fetch the key to check the message that a stream has left, which
// is sent when the stream is private already.
func TestActorWhilePrivate(t *testing.T) {
	cfg := testControllers.configRepository
	for _, err := range []error{
		cfg.SetServerURL("https://live.example.com"),
		cfg.SetServerName("Family only"),
		cfg.SetFederationUsername("live"),
		cfg.SetFederationEnabled(true),
		cfg.SetPrivateStream(models.PrivateStream{Enabled: true, PasswordHash: "x"}),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		_ = cfg.SetPrivateStream(models.PrivateStream{})
		_ = cfg.SetFederationEnabled(false)
	})
	privateKey, publicKey, err := apcrypto.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(cfg.SetPrivateKey(string(privateKey)), cfg.SetPublicKey(string(publicKey))); err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		testControllers.ActorHandler(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}

	w := get("/federation/user/live")
	var actor map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &actor); err != nil || w.Code != http.StatusOK {
		t.Fatalf("%d %v: %s", w.Code, err, w.Body)
	}
	key, _ := actor["publicKey"].(map[string]any)
	if key["publicKeyPem"] == "" || key["publicKeyPem"] == nil || key["owner"] != actor["id"] {
		t.Errorf("no key to check a signature with: %v", actor)
	}
	for name := range actor {
		if !slices.Contains([]string{"@context", "id", "type", "preferredUsername", "inbox", "publicKey"}, name) {
			t.Errorf("strangers learn the %s: %v", name, actor[name])
		}
	}

	for _, part := range []string{"inbox", "outbox", "followers"} {
		if w := get("/federation/user/live/" + part); w.Code == http.StatusOK {
			t.Errorf("the %s answers", part)
		}
	}

	if err := cfg.SetServerURL(""); err != nil {
		t.Fatal(err)
	}
	if w := get("/federation/user/live"); w.Code == http.StatusOK {
		t.Error("an actor without an address answers")
	}

	if err := errors.Join(cfg.SetServerURL("https://live.example.com"), cfg.SetFederationEnabled(false)); err != nil {
		t.Fatal(err)
	}
	if w := get("/federation/user/live"); w.Code == http.StatusOK {
		t.Error("a server that never was in the fediverse has an actor")
	}
}
