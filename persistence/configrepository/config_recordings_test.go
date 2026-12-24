package configrepository

import "testing"

func TestRecordings(t *testing.T) {
	repo := newAutoplayTestRepo(t)
	if repo.GetRecordingsEnabled() || repo.GetRecordingsLimit() != 0 {
		t.Error("nothing should be recorded, or deleted, by default")
	}

	if err := repo.SetRecordingsEnabled(true); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetRecordingsLimit(50); err != nil {
		t.Fatal(err)
	}
	for _, gigabytes := range []float64{-1, 0.5, 1 << 21} {
		if err := repo.SetRecordingsLimit(gigabytes); err == nil {
			t.Errorf("%v gigabytes were accepted", gigabytes)
		}
	}
	if got := repo.GetRecordingsLimit(); !repo.GetRecordingsEnabled() || got != 50<<30 {
		t.Errorf("the limit is %d bytes", got)
	}
}
