package config

import "path/filepath"

const (
	// ProjectURL is the public home of this project.
	ProjectURL = "https://github.com/Anthonysu798/djl-stream"
	// StaticVersionNumber is the version of DJL Stream that is used when it's not overwritten via build-time settings.
	StaticVersionNumber = "0.4.0" // Shown when you build from develop
	// FfmpegSuggestedVersion is the version of ffmpeg we suggest.
	FfmpegSuggestedVersion = "v4.1.5" // Requires the v
	// DataDirectory is the directory we save data to.
	DataDirectory = "data"
	// EmojiDir defines the URL route prefix for emoji requests.
	EmojiDir = "/img/emoji/"
	// MaxUserColor is the largest color value available to assign to users.
	// They start at 0 and can be treated as IDs more than colors themselves.
	MaxUserColor = 7
	// MaxChatDisplayNameLength is the maximum length of a chat display name.
	MaxChatDisplayNameLength = 30

	// ActivityPub namespace properties for DJL Stream metadata.
	APNamespaceStreamStatus      = "https://owncast.online/ns#streamStatus"
	APNamespaceStreamTitle       = "https://owncast.online/ns#streamTitle"
	APNamespaceServerName        = "https://owncast.online/ns#serverName"
	APNamespaceStreamDescription = "https://owncast.online/ns#streamDescription"
	APNamespaceLogoURL           = "https://owncast.online/ns#logoUrl"
	APNamespaceThumbnailURL      = "https://owncast.online/ns#thumbnailUrl"
	APNamespaceStreamTags        = "https://owncast.online/ns#streamTags"
	// APNamespaceDirectory marks a Follow as coming from a directory (or a
	// DJL Stream server featuring another). Its presence is what makes the receiver
	// hold the follow for operator approval and, once approved, send it stream
	// pings. Unlike the stream-metadata fields above, a directory has no stream of
	// its own, so this explicit marker is how it identifies itself.
	APNamespaceDirectory = "https://owncast.online/ns#directory"

	// APStreamStatusLive is the stream status value for a live stream.
	APStreamStatusLive = "live"
	// APStreamStatusOffline is the stream status value for an offline stream.
	APStreamStatusOffline = "offline"
)

var (
	// HLSStoragePath is the directory HLS video is written to.
	HLSStoragePath = filepath.Join(DataDirectory, "hls")

	// RecordingsPath is the directory that recorded streams are kept in. It is
	// not served to the public.
	RecordingsPath = filepath.Join(DataDirectory, "recordings")

	// CustomEmojiPath is the emoji directory.
	CustomEmojiPath = filepath.Join(DataDirectory, "emoji")

	// PublicFilesPath is the optional directory for hosting public files.
	PublicFilesPath = filepath.Join(DataDirectory, "public")
)
