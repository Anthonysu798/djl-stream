package models

import (
	"runtime"
	"testing"
)

func TestDefaultMaxLiveChannelsFollowsTheProcessor(t *testing.T) {
	before := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(before)
	for cores, want := range map[int]int{1: 1, 4: 4, 10: 10, 64: 10} {
		runtime.GOMAXPROCS(cores)
		if got := DefaultPlatformSettings().MaxLiveChannels; got != want {
			t.Errorf("%d cores: %d channels, want %d", cores, got, want)
		}
	}
}
