package inbox

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-fed/httpsig"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/activitypub/apmodels"
	apcrypto "github.com/Anthonysu798/djl-stream/services/activitypub/crypto"
	"github.com/Anthonysu798/djl-stream/services/activitypub/persistence/followersrepository"
	"github.com/Anthonysu798/djl-stream/services/activitypub/resolvers"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

type keyPair struct {
	private *rsa.PrivateKey
	public  string
}

func newKeyPair(t *testing.T) keyPair {
	t.Helper()
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&private.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return keyPair{private, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))}
}

func newVerifyingService(t *testing.T) *Service {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	cfg := configrepository.New(ds)
	privatePEM, publicPEM, err := apcrypto.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		cfg.SetServerURL("https://local.example"),
		cfg.SetFederationUsername("streamer"),
		cfg.SetPrivateKey(string(privatePEM)),
		cfg.SetPublicKey(string(publicPEM)),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	signer := apcrypto.New(apcrypto.Deps{ConfigRepository: cfg})
	builder := apmodels.New(apmodels.Deps{ConfigRepository: cfg, Signer: signer})
	return New(Deps{
		ConfigRepository: cfg,
		Followers:        followersrepository.New(ds),
		Resolver:         resolvers.New(resolvers.Deps{ConfigRepository: cfg, Builder: builder, Signer: signer}),
	})
}

func signedInboxRequest(t *testing.T, key keyPair, keyID string, body []byte) *http.Request {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, "https://local.example/inbox", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	request.Header.Set("Host", request.URL.Host)
	signer, _, err := httpsig.NewSigner([]httpsig.Algorithm{httpsig.RSA_SHA256}, httpsig.DigestSha256,
		[]string{httpsig.RequestTarget, "host", "date", "digest"}, httpsig.Signature, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := signer.SignRequest(key.private, keyID, request, body); err != nil {
		t.Fatal(err)
	}
	return request
}

type document map[string]any

func publicKey(id, owner string, key keyPair) document {
	return document{"id": id, "owner": owner, "publicKeyPem": key.public}
}

func actor(kind, id string, keys any) document {
	return document{
		"@context": []string{"https://www.w3.org/ns/activitystreams", "https://w3id.org/security/v1"},
		"id":       id, "type": kind, "preferredUsername": "alice", "inbox": id + "/inbox", "publicKey": keys,
	}
}

// Who a signature speaks for, for the ways that servers publish their keys and
// for the ways to claim somebody else's name. In the documents, BASE is the
// address of the server.
func TestKeyOwner(t *testing.T) {
	key, other := newKeyPair(t), newKeyPair(t)
	const (
		alice = "BASE/users/alice"
		eve   = "BASE/uploads/eve.json"
	)

	tests := []struct {
		name      string
		keyID     string
		documents map[string]document
		redirects map[string]string
		wantOwner string
	}{
		{
			name:      "Mastodon and Pleroma",
			keyID:     alice + "#main-key",
			documents: map[string]document{"/users/alice": actor("Person", alice, publicKey(alice+"#main-key", alice, key))},
			wantOwner: alice,
		},
		{
			name:      "Misskey, where the actor is a user by number",
			keyID:     "BASE/users/9abc#main-key",
			documents: map[string]document{"/users/9abc": actor("Person", "BASE/users/9abc", publicKey("BASE/users/9abc#main-key", "BASE/users/9abc", key))},
			wantOwner: "BASE/users/9abc",
		},
		{
			name:      "PeerTube",
			keyID:     "BASE/accounts/alice#main-key",
			documents: map[string]document{"/accounts/alice": actor("Person", "BASE/accounts/alice", publicKey("BASE/accounts/alice#main-key", "BASE/accounts/alice", key))},
			wantOwner: "BASE/accounts/alice",
		},
		{
			name:  "GoToSocial, where the key has a path of its own",
			keyID: alice + "/main-key",
			documents: map[string]document{
				"/users/alice/main-key": actor("Person", alice, publicKey(alice+"/main-key", alice, key)),
				"/users/alice":          actor("Person", alice, publicKey(alice+"/main-key", alice, key)),
			},
			wantOwner: alice,
		},
		{
			name:      "DJL Stream and Owncast",
			keyID:     "BASE/federation/user/streamer#main-key",
			documents: map[string]document{"/federation/user/streamer": actor("Service", "BASE/federation/user/streamer", publicKey("BASE/federation/user/streamer#main-key", "BASE/federation/user/streamer", key))},
			wantOwner: "BASE/federation/user/streamer",
		},
		{
			name:  "one of several keys",
			keyID: alice + "#second",
			documents: map[string]document{"/users/alice": actor("Person", alice, []document{
				publicKey(alice+"#main-key", alice, other), publicKey(alice+"#second", alice, key),
			})},
			wantOwner: alice,
		},
		{
			name:      "an actor that moved on its own server",
			keyID:     alice + "#main-key",
			documents: map[string]document{"/ap/alice": actor("Person", alice, publicKey(alice+"#main-key", alice, key))},
			redirects: map[string]string{"/users/alice": "BASE/ap/alice"},
			wantOwner: alice,
		},
		{
			name:  "an uploaded file that names somebody else as the owner",
			keyID: eve + "#main-key",
			documents: map[string]document{
				"/uploads/eve.json": actor("Person", alice, publicKey(eve+"#main-key", alice, key)),
				"/users/alice":      actor("Person", alice, publicKey(alice+"#main-key", alice, other)),
			},
		},
		{
			name:  "an uploaded file with the id of somebody else's key",
			keyID: eve + "#main-key",
			documents: map[string]document{
				"/uploads/eve.json": actor("Person", alice, publicKey(alice+"#main-key", alice, key)),
				"/users/alice":      actor("Person", alice, publicKey(alice+"#main-key", alice, other)),
			},
		},
		{
			name:  "an owner that lists the id with another key",
			keyID: eve + "#main-key",
			documents: map[string]document{
				"/uploads/eve.json": actor("Person", alice, publicKey(eve+"#main-key", alice, key)),
				"/users/alice":      actor("Person", alice, publicKey(eve+"#main-key", alice, other)),
			},
		},
		{
			name:      "a redirect to another server",
			keyID:     alice + "#main-key",
			documents: map[string]document{"/elsewhere": actor("Person", alice, publicKey(alice+"#main-key", alice, key))},
			redirects: map[string]string{"/users/alice": "OTHER/elsewhere"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var server, elsewhere *httptest.Server
			fill := func(s string) string {
				return strings.NewReplacer("BASE", server.URL, "OTHER", elsewhere.URL).Replace(s)
			}
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if target, ok := test.redirects[r.URL.Path]; ok {
					http.Redirect(w, r, fill(target), http.StatusFound)
					return
				}
				found, ok := test.documents[r.URL.Path]
				if !ok {
					http.NotFound(w, r)
					return
				}
				text, _ := json.Marshal(found)
				w.Header().Set("Content-Type", "application/activity+json")
				_, _ = w.Write([]byte(fill(string(text))))
			})
			server, elsewhere = httptest.NewTLSServer(handler), httptest.NewTLSServer(handler)
			defer server.Close()
			defer elsewhere.Close()

			body := []byte(`{"type":"Like"}`)
			owner, err := newVerifyingService(t).Verify(signedInboxRequest(t, key, fill(test.keyID), body), body)
			switch {
			case test.wantOwner == "" && err == nil:
				t.Errorf("the signature was accepted as %s", owner)
			case test.wantOwner != "" && err != nil:
				t.Errorf("the signature was turned down: %v", err)
			case test.wantOwner != "" && owner.String() != fill(test.wantOwner):
				t.Errorf("owner = %s, want %s", owner, fill(test.wantOwner))
			}
		})
	}
}
