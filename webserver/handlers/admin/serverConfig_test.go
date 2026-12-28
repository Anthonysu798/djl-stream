package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
)

func newServerConfigAdmin() *Admin {
	return &Admin{
		configRepository: testAdmin.configRepository,
		privateStream:    privatestream.New(privatestream.Deps{ConfigRepository: testAdmin.configRepository}),
		cfg:              config.NewDefault(),
		hasShortPassword: func() bool { return false },
	}
}

// The admin is where a wrong path to ffmpeg is corrected, so it has to load
// without a usable ffmpeg.
func TestGetServerConfigWithoutFfmpeg(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	t.Setenv("PATH", "")
	missing := filepath.Join(directory, "missing-ffmpeg")
	if err := testAdmin.configRepository.SetFfmpegPath(missing); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = testAdmin.configRepository.SetFfmpegPath("") })

	handler := newServerConfigAdmin()
	recorder := httptest.NewRecorder()
	handler.GetServerConfig(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/serverconfig", nil))

	var response struct {
		FFmpegPath      string   `json:"ffmpegPath"`
		SupportedCodecs []string `json:"supportedCodecs"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.FFmpegPath != missing {
		t.Errorf("ffmpegPath = %q, want %q", response.FFmpegPath, missing)
	}
	if response.SupportedCodecs == nil || len(response.SupportedCodecs) != 0 {
		t.Errorf("supportedCodecs = %v, want an empty list", response.SupportedCodecs)
	}
}

// The setup checklist asks for a password and a logo of the owner's own.
func TestGetServerConfigTellsDefaults(t *testing.T) {
	repository := testAdmin.configRepository
	t.Cleanup(func() {
		_ = repository.SetAdminPassword("abc123")
		_ = repository.SetLogoUniquenessString("")
	})
	handler := newServerConfigAdmin()
	defaults := func() (password, logo bool) {
		recorder := httptest.NewRecorder()
		handler.GetServerConfig(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/serverconfig", nil))
		var response struct {
			AdminPasswordIsDefault bool `json:"adminPasswordIsDefault"`
			LogoIsDefault          bool `json:"logoIsDefault"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response.AdminPasswordIsDefault, response.LogoIsDefault
	}

	if err := repository.SetAdminPassword("abc123"); err != nil {
		t.Fatal(err)
	}
	if err := repository.SetLogoUniquenessString(""); err != nil {
		t.Fatal(err)
	}
	if password, logo := defaults(); !password || !logo {
		t.Errorf("with the defaults: password %v, logo %v", password, logo)
	}

	if err := repository.SetAdminPassword("my own"); err != nil {
		t.Fatal(err)
	}
	if err := repository.SetLogoUniquenessString("uploaded"); err != nil {
		t.Fatal(err)
	}
	if password, logo := defaults(); password || logo {
		t.Errorf("after changing both: password %v, logo %v", password, logo)
	}
}
