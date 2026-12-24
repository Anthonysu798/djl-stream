package stream

import (
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
)

func TestWarningsAreGoneWhenResolved(t *testing.T) {
	ts := newTestStream(t)
	if err := ts.config.SetS3Config(models.S3{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	warnings := ts.GetWarnings()
	if len(warnings) != 2 || warnings[0].Code != models.WarningFfmpegMissing || warnings[1].Code != models.WarningStorageSettings {
		t.Errorf("warnings = %+v", warnings)
	}

	installFfmpeg(t, quickFfmpeg)
	if err := ts.config.SetS3Config(models.S3{}); err != nil {
		t.Fatal(err)
	}
	if warnings := ts.GetWarnings(); len(warnings) != 0 {
		t.Errorf("warnings = %+v, want none", warnings)
	}
}
