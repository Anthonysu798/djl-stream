package storage

import (
	"bufio"
	"os"

	"github.com/grafov/m3u8"
	log "github.com/sirupsen/logrus"
)

// rewritePlaylistLocations will take a local playlist and rewrite it to have absolute URLs to a specified location.
func rewritePlaylistLocations(localFilePath, remoteServingEndpoint, hlsPrefix string) error {
	f, err := os.Open(localFilePath) // nolint
	if err != nil {
		return err
	}
	defer f.Close()

	p := m3u8.NewMasterPlaylist()
	if err := p.DecodeFrom(bufio.NewReader(f), false); err != nil {
		log.Warnln(err)
	}

	for _, item := range p.Variants {
		item.URI = remoteServingEndpoint + "/" + hlsPrefix + "/" + item.URI
	}

	newPlaylist := p.String()

	return writePlaylist(newPlaylist, localFilePath)
}
