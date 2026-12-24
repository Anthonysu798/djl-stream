package configrepository

import (
	"testing"
	"time"
)

func TestReconnectWait(t *testing.T) {
	repo := newAutoplayTestRepo(t)
	if got := repo.GetReconnectWait(); got != 20*time.Second {
		t.Errorf("default = %s, want 20s", got)
	}
	for _, seconds := range []float64{0, 1, 60} {
		if err := repo.SetReconnectWait(seconds); err != nil {
			t.Fatal(err)
		}
		if got := repo.GetReconnectWait(); got != time.Duration(seconds)*time.Second {
			t.Errorf("after setting %v seconds got %s", seconds, got)
		}
	}
	for _, seconds := range []float64{-1, 61, 2.5} {
		if err := repo.SetReconnectWait(seconds); err == nil {
			t.Errorf("%v seconds were accepted", seconds)
		}
	}
	if got := repo.GetReconnectWait(); got != time.Minute {
		t.Errorf("a refused value changed the setting to %s", got)
	}
}
