package models

import "time"

// ServerWarningCode names a problem that the streamer can do something about.
type ServerWarningCode string

const (
	// WarningLowDiskSpace means that the disk with the data directory is almost
	// full.
	WarningLowDiskSpace ServerWarningCode = "lowDiskSpace"
	// WarningHighCPU means that the processor is busy enough to disturb a stream
	// that is live.
	WarningHighCPU ServerWarningCode = "highCpu"
	// WarningHighMemory is WarningHighCPU for memory.
	WarningHighMemory ServerWarningCode = "highMemory"
	// WarningPlaybackTrouble means that many players report errors.
	WarningPlaybackTrouble ServerWarningCode = "playbackTrouble"
	// WarningFfmpegMissing means that every broadcast is refused because there is
	// no usable copy of ffmpeg.
	WarningFfmpegMissing ServerWarningCode = "ffmpegMissing"
	// WarningStorageSettings means that every broadcast is refused because the
	// storage settings are incomplete.
	WarningStorageSettings ServerWarningCode = "storageSettings"
	// WarningRefusedStreamKey means that a broadcast with a wrong stream key was
	// turned away.
	WarningRefusedStreamKey ServerWarningCode = "refusedStreamKey"
	// WarningRefusedVideo means that a broadcast without H.264 video was turned
	// away.
	WarningRefusedVideo ServerWarningCode = "refusedVideo"
	// WarningStreamHeld means that the stream was ended on the server and the
	// broadcasting software is still sending.
	WarningStreamHeld ServerWarningCode = "streamHeld"
	// WarningRecordingDiskFull means that the stream is not recorded because the
	// disk is almost full.
	WarningRecordingDiskFull ServerWarningCode = "recordingDiskFull"
	// WarningRecordingFailed means that a recording could not be written.
	WarningRecordingFailed ServerWarningCode = "recordingFailed"
	// WarningRecordingGap means that the disk was too slow to record all of the
	// stream.
	WarningRecordingGap ServerWarningCode = "recordingGap"
)

// ServerWarning is a problem that exists right now. The fields next to the code
// are only set where they mean something.
type ServerWarning struct {
	Code ServerWarningCode `json:"code"`

	// Percent is the use of a resource, or the share of players without errors.
	Percent int `json:"percent,omitempty"`
	// FreeBytes is what is left on a disk that is almost full.
	FreeBytes uint64 `json:"freeBytes,omitempty"`
	// Address and Time are where and when a broadcast was refused.
	Address string     `json:"address,omitempty"`
	Time    *time.Time `json:"time,omitempty"`
}
