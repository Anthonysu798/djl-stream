package storage

// Location is where the video of one stream is kept.
type Location struct {
	// Directory is the folder that it is written to.
	Directory string

	// Path is where this server offers it, without a slash at either end.
	Path string

	// RemotePrefix is what the names of its files in an object storage begin
	// with, after the prefix from the settings. Old video is found by it, so the
	// one of a stream must not be within that of another.
	RemotePrefix string
}

// ServerLocation is where the server's own stream is kept.
func ServerLocation(directory string) Location {
	return Location{Directory: directory, Path: "hls", RemotePrefix: "hls"}
}

// ChannelLocation is where one stream of a channel is kept. folder is its own,
// while all streams of the channel have the same address.
func ChannelLocation(directory, channelID, folder string) Location {
	return Location{
		Directory:    directory,
		Path:         "hls/channels/" + channelID,
		RemotePrefix: "channels/" + folder + "/hls",
	}
}
