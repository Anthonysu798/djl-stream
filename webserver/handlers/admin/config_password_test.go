package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/auth/credentials"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
)

func TestShortAdminPasswordsAreRefused(t *testing.T) {
	configRepository := configrepository.New(testDatastore)
	before := configRepository.GetAdminPassword()
	for _, password := range []string{"", "abc123", "abc123   ", "1234567", "äöüäöü"} {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/config/adminpass", strings.NewReader(makeConfigValueBody(password)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		testAdmin.SetAdminPassword(w, req)
		if got := parseResponse(t, w); got.Success || got.Message != credentials.ErrPasswordTooShort.Error() {
			t.Errorf("%q: %+v", password, got)
		}
	}
	if configRepository.GetAdminPassword() != before {
		t.Error("a refused password was saved")
	}
	if err := credentials.CheckPassword("äöüäöüäö"); err != nil {
		t.Errorf("8 characters: %v", err)
	}
}
