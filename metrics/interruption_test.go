package metrics

import "testing"

func TestStallsWithoutABroadcasterAreNoTrouble(t *testing.T) {
	s := newTestService()
	interrupted := true
	s.wasInterrupted = func() bool { return interrupted }
	report := PlaybackReport{ClientID: "a", ViewerID: "a", ErrorCount: 3, HasErrorCount: true, ClientReported: true}

	s.RegisterPlaybackReport(report)
	if healthy := s.getClientErrorHeathyPercentage(); healthy != 100 {
		t.Errorf("%d%% of the players count as healthy while the stream waits, want 100%%", healthy)
	}

	interrupted = false
	s.RegisterPlaybackReport(report)
	if healthy := s.getClientErrorHeathyPercentage(); healthy != 0 {
		t.Errorf("%d%% of the players count as healthy, want none", healthy)
	}
}
