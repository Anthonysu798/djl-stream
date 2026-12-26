package configrepository

import (
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
)

type named string

func (n named) GetServerName() string { return string(n) }

func TestPublicName(t *testing.T) {
	for name, want := range map[string]string{
		config.GetDefaults().Name: "DJL Stream",
		"New DJL Stream Server":   "DJL Stream",
		"":                        "DJL Stream",
		"  ":                      "DJL Stream",
		"Night Radio":             "Night Radio",
		" DJL Stream Berlin ":     "DJL Stream Berlin",
	} {
		if got := PublicName(named(name)); got != want {
			t.Errorf("PublicName(%q) = %q, want %q", name, got, want)
		}
	}
}
