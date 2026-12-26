package configrepository

import (
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
)

func TestPlatformSettingsKeepWhatIsOff(t *testing.T) {
	repo := newAutoplayTestRepo(t)
	if got := repo.GetPlatformSettings(); got != models.DefaultPlatformSettings() {
		t.Errorf("a new server has %+v", got)
	}

	// Values that are false or 0 are the ones that could fall back to a default.
	want := models.PlatformSettings{SMTP: models.SMTPSettings{Security: models.SMTPSecurityNone}}
	if err := repo.SetPlatformSettings(want); err != nil {
		t.Fatal(err)
	}
	if got := repo.GetPlatformSettings(); got != want {
		t.Errorf("saved %+v and got %+v", want, got)
	}
}
