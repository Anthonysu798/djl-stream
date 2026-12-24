package metrics

import (
	"testing"

	"github.com/shirou/gopsutil/v4/disk"
)

func TestIsHigh(t *testing.T) {
	values := func(numbers ...float64) []TimestampedValue {
		list := make([]TimestampedValue, len(numbers))
		for i, number := range numbers {
			list[i].Value = number
		}
		return list
	}
	for name, test := range map[string]struct {
		values []TimestampedValue
		high   bool
	}{
		"nothing measured yet": {nil, false},
		"one value":            {values(100), false},
		"a short peak":         {values(20, 100), false},
		"busy for a while":     {values(20, 90, 95), true},
		"back to normal":       {values(100, 100, 50), false},
	} {
		if _, high := isHigh(test.values); high != test.high {
			t.Errorf("%s: high = %t, want %t", name, high, test.high)
		}
	}
}

func TestIsDiskLow(t *testing.T) {
	const gigabyte = 1 << 30
	for name, test := range map[string]struct {
		usedPercent float64
		free        uint64
		low         bool
	}{
		"half full":                 {50, 5 * gigabyte, false},
		"large disk with room left": {95, 50 * gigabyte, false},
		"small disk almost full":    {95, gigabyte, true},
	} {
		if low := isDiskLow(&disk.UsageStat{UsedPercent: test.usedPercent, Free: test.free}); low != test.low {
			t.Errorf("%s: low = %t, want %t", name, low, test.low)
		}
	}
}
