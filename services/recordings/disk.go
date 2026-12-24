package recordings

import (
	"github.com/shirou/gopsutil/v4/disk"
)

// The space that recordings leave free: a twentieth of the disk, within these
// limits. The live video, the database and the logs need some of it.
const (
	leastReserve = 500 << 20
	mostReserve  = 2 << 30
)

// Disk is the space on the disk that the recordings are on.
type Disk struct {
	FreeBytes  uint64
	TotalBytes uint64
	// ReservedBytes is what has to stay free. Recording stops there.
	ReservedBytes uint64
}

func (d Disk) isFull() bool {
	return d.FreeBytes < d.ReservedBytes
}

// hasRoomAgain is stricter than isFull, so that recording doesn't start and stop
// all the time.
func (d Disk) hasRoomAgain() bool {
	return d.FreeBytes >= d.ReservedBytes+d.ReservedBytes/4
}

func reserveOf(total uint64) uint64 {
	return min(max(total/20, leastReserve), mostReserve)
}

func diskOf(directory string) (Disk, error) {
	usage, err := disk.Usage(directory)
	if err != nil {
		return Disk{}, err
	}
	return Disk{FreeBytes: usage.Free, TotalBytes: usage.Total, ReservedBytes: reserveOf(usage.Total)}, nil
}
