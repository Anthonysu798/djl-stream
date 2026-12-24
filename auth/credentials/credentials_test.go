package credentials

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/utils"
)

func newServer(t *testing.T) configrepository.ConfigRepository {
	t.Helper()
	store, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return configrepository.New(store)
}

func hasPassword(repository configrepository.ConfigRepository, password string) bool {
	return utils.CompareHash(repository.GetAdminPassword(), password) == nil
}

func TestNewServerGetsItsOwnCredentials(t *testing.T) {
	logged := logtest.NewGlobal()
	repository := newServer(t)

	var out bytes.Buffer
	if err := CreateFirst(repository, "", "", &out); err != nil {
		t.Fatal(err)
	}

	if hasPassword(repository, knownCredential) {
		t.Error("a new server has the password that everyone knows")
	}
	_, line, found := strings.Cut(out.String(), "Admin password:  ")
	password, _, _ := strings.Cut(line, " ")
	if !found || !hasPassword(repository, password) {
		t.Errorf("the password was not shown:\n%s", &out)
	}

	keys := repository.GetStreamKeys()
	if len(keys) != 1 || *keys[0].Key == knownCredential || len(*keys[0].Key) < 20 {
		t.Fatalf("stream keys = %+v", keys)
	}
	if !strings.Contains(out.String(), *keys[0].Key) {
		t.Errorf("the stream key was not shown:\n%s", &out)
	}

	for _, entry := range logged.AllEntries() {
		if strings.Contains(entry.Message, password) || strings.Contains(entry.Message, *keys[0].Key) {
			t.Errorf("a secret was logged: %s", entry.Message)
		}
	}

	// The next start leaves everything alone and shows nothing.
	before := repository.GetAdminPassword()
	out.Reset()
	if err := CreateFirst(repository, "", "", &out); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 || repository.GetAdminPassword() != before || *repository.GetStreamKeys()[0].Key != *keys[0].Key {
		t.Errorf("the second start changed the credentials or showed them again:\n%s", &out)
	}
}

func TestOptionsWinOnANewServer(t *testing.T) {
	repository := newServer(t)
	var out bytes.Buffer
	if err := CreateFirst(repository, "chosen", "temporary", &out); err != nil {
		t.Fatal(err)
	}
	// main.go sets the chosen password next, as it does at any other start.
	if repository.GetAdminPassword() != "" || out.Len() != 0 {
		t.Errorf("password = %q, shown:\n%s", repository.GetAdminPassword(), &out)
	}
	// -streamkey is for one session. The next one needs a key too.
	if len(repository.GetStreamKeys()) != 1 {
		t.Error("the server has no stream key once it is started without -streamkey")
	}
}

func TestKnownCredentialsAreReported(t *testing.T) {
	known, own := knownCredential, "own"
	tests := []struct {
		name         string
		password     string
		streamKey    string
		temporaryKey string
		want         int
	}{
		{"both", known, known, "", 2},
		{"password", known, own, "", 1},
		{"stream key", own, known, "", 1},
		{"stream key that is overridden", own, known, own, 0},
		{"neither", own, own, "", 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := newServer(t)
			_ = repository.SetAdminPassword(test.password)
			_ = repository.SetStreamKeys([]models.StreamKey{{Key: &own}, {Key: &test.streamKey}})

			if err := CreateFirst(repository, "", "", io.Discard); err != nil || !hasPassword(repository, test.password) {
				t.Fatalf("a server with data was changed: %v", err)
			}

			logged := logtest.NewGlobal()
			WarnAboutKnown(&config.Config{TemporaryStreamKey: test.temporaryKey}, repository)
			warnings := 0
			for _, entry := range logged.AllEntries() {
				if entry.Level == log.WarnLevel {
					warnings++
				}
			}
			if warnings != test.want {
				t.Errorf("%d warnings, want %d", warnings, test.want)
			}
		})
	}
}

type brokenOutput struct{}

func (brokenOutput) Write([]byte) (int, error) { return 0, errors.New("closed") }

// A password that nobody has seen must not be the server's password.
func TestNothingIsSavedWhenItCannotBeShown(t *testing.T) {
	logtest.NewGlobal()
	repository := newServer(t)
	if err := CreateFirst(repository, "", "", brokenOutput{}); err == nil {
		t.Fatal("the failure was not reported")
	}
	if repository.GetAdminPassword() != "" || len(repository.GetStreamKeys()) != 0 {
		t.Error("credentials were saved that nobody has seen")
	}

	var out bytes.Buffer
	if err := CreateFirst(repository, "", "", &out); err != nil || !strings.Contains(out.String(), "Admin password") {
		t.Errorf("the next start did not make new ones: %v\n%s", err, &out)
	}
}

func TestLogSaysThatCredentialsWereMade(t *testing.T) {
	for password, want := range map[string]string{"": "-adminpassword", "chosen": ""} {
		logged := logtest.NewGlobal()
		if err := CreateFirst(newServer(t), password, "", io.Discard); err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, entry := range logged.AllEntries() {
			if strings.Contains(entry.Message, "admin password") {
				found++
				if want == "" || !strings.Contains(entry.Message, want) {
					t.Errorf("with the password %q, logged %q", password, entry.Message)
				}
			}
		}
		if (found == 1) != (want != "") {
			t.Errorf("with the password %q, %d lines about it", password, found)
		}
	}
}
