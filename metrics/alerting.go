package metrics

import (
	"math"
	"time"

	"github.com/shirou/gopsutil/v4/disk"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
)

const (
	// highUtilizationPCT is where the processor or the memory is busy enough to
	// disturb a stream.
	highUtilizationPCT = 85

	maxDiskAlertingThresholdPCT = 90

	// lowDiskSpaceBytes keeps a large disk from being reported while there is
	// still plenty of room on it.
	lowDiskSpaceBytes = 10 << 30
)

// alertInterval is the least time between two lines in the log about the same
// resource.
const alertInterval = 5 * time.Minute

const (
	alertingError = "%s use is at %.0f%%. Video may stutter for viewers. See https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#troubleshooting"
	diskError     = "The disk with the data directory is %.0f%% full, with %d MB left. Without space the server can't write video or settings. See https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#troubleshooting"
)

// handleAlerting writes warnings to the log. Callers must hold s.metrics.m.
func (s *Service) handleAlerting() {
	if cpu, high := isHigh(s.metrics.CPUUtilizations); high {
		s.alertf("CPU", alertingError, "CPU", cpu)
	}
	if memory, high := isHigh(s.metrics.RAMUtilizations); high {
		s.alertf("Memory", alertingError, "Memory", memory)
	}
	if usage := lowDiskSpace(); usage != nil {
		s.alertf("Disk", diskError, usage.UsedPercent, usage.Free>>20)
	}
}

func (s *Service) alertf(resource, format string, args ...any) {
	if time.Since(s.lastAlerts[resource]) < alertInterval {
		return
	}
	s.lastAlerts[resource] = time.Now()
	log.Warnf(format, args...)
}

// GetWarnings returns the problems that exist right now, the most pressing ones
// first. While a stream is live those are the ones that viewers notice, and
// otherwise the ones that keep a broadcast from going live. A wrong stream key
// always comes last, because any stranger can cause it. address is where the
// person who asks is.
func (s *Service) GetWarnings(address string) []models.ServerWarning {
	warnings := []models.ServerWarning{}
	online := s.stream.GetStatus().Online
	if online {
		warnings = append(warnings, s.liveWarnings()...)
	} else {
		warnings = append(warnings, s.stream.GetWarnings()...)
	}
	// It says more than the space on the disk, so it goes first.
	warnings = append(warnings, s.recordings.GetWarnings()...)
	if usage := lowDiskSpace(); usage != nil {
		warnings = append(warnings, models.ServerWarning{
			Code:      models.WarningLowDiskSpace,
			Percent:   int(usage.UsedPercent),
			FreeBytes: usage.Free,
		})
	}
	if online {
		warnings = append(warnings, s.stream.GetWarnings()...)
	}
	return append(warnings, s.stream.GetStreamKeyWarning(address)...)
}

// liveWarnings returns the problems that only matter to a stream that is live.
func (s *Service) liveWarnings() []models.ServerWarning {
	s.metrics.m.Lock()
	defer s.metrics.m.Unlock()

	var warnings []models.ServerWarning
	if health := s.metrics.streamHealthOverview; health != nil && !health.Healthy {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningPlaybackTrouble, Percent: health.HealthyPercentage})
	}
	if cpu, high := isHigh(s.metrics.CPUUtilizations); high {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningHighCPU, Percent: int(math.Round(cpu))})
	}
	if memory, high := isHigh(s.metrics.RAMUtilizations); high {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningHighMemory, Percent: int(math.Round(memory))})
	}
	return warnings
}

// lowDiskSpace returns the use of the disk that holds the data directory when it
// is almost full, and nil otherwise.
func lowDiskSpace() *disk.UsageStat {
	usage, err := disk.Usage(config.DataDirectory)
	if err != nil || !isDiskLow(usage) {
		return nil
	}
	return usage
}

func isDiskLow(usage *disk.UsageStat) bool {
	return usage.UsedPercent > maxDiskAlertingThresholdPCT && usage.Free < lowDiskSpaceBytes
}

// isHigh returns the average of the last two values, and whether it is too
// high. One value alone can be a short peak.
func isHigh(values []TimestampedValue) (float64, bool) {
	if len(values) < 2 {
		return 0, false
	}
	average := (values[len(values)-1].Value + values[len(values)-2].Value) / 2
	return average, average > highUtilizationPCT
}
