package accounts

import (
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
)

func TestEmailsNameTheSite(t *testing.T) {
	t.Parallel()
	s := newSiteWithEmail(t)
	for name, want := range map[string]string{
		config.GetDefaults().Name: "DJL Stream",
		"":                        "DJL Stream",
		"Night Radio":             "Night Radio",
	} {
		if err := s.configRepository.SetServerName(name); err != nil {
			t.Fatal(err)
		}
		if got := s.siteName(); got != want {
			t.Errorf("%q is called %q, want %q", name, got, want)
		}
	}
}
