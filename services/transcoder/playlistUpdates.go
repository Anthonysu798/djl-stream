package transcoder

import (
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Anthonysu798/djl-stream/config"
)

// playlistUpdates describes the transcoder that writes the variant playlists
// now, and what it carries on after the broadcaster lost the connection.
type playlistUpdates struct {
	// identifier is part of the name of every segment of the transcoder.
	identifier string

	// earlier holds the last playlists of the transcoder before, by path. Nil
	// when this one is the first of the broadcast.
	earlier map[string]playlist

	// over has the identifier of a transcoder whose broadcast has ended. What it
	// still uploads would undo the end of the playlist.
	over string

	// size is the number of segments in a full playlist. first is the number
	// of new ones that players get to see at once in the beginning.
	size, first int

	// onVideo is told once that the first video of the transcoder can be
	// played.
	onVideo func()
}

// StartBroadcast prepares for a transcoder whose segments carry identifier.
// onVideo is called when its first video can be played.
func (s *FileWriterReceiverService) StartBroadcast(identifier string, onVideo func()) {
	s.updatesMu.Lock()
	defer s.updatesMu.Unlock()
	s.updates = playlistUpdates{identifier: identifier, over: s.updates.over, onVideo: onVideo}
}

// ContinueBroadcast is StartBroadcast for a transcoder that carries on what an
// earlier one wrote, in playlists of size segments. Players see the new video
// when there are first segments of it.
func (s *FileWriterReceiverService) ContinueBroadcast(identifier string, size, first int, onVideo func()) error {
	paths, err := filepath.Glob(filepath.Join(config.HLSStoragePath, "*", "stream.m3u8"))
	if err != nil {
		return err
	}
	earlier := make(map[string]playlist, len(paths))
	for _, name := range paths {
		content, err := os.ReadFile(name) //nolint:gosec
		if err != nil {
			return err
		}
		relativePath, err := filepath.Rel(config.HLSStoragePath, name)
		if err != nil {
			return err
		}
		earlier[filepath.ToSlash(relativePath)] = parsePlaylist(string(content))
	}
	s.setUpdates(playlistUpdates{identifier: identifier, earlier: earlier, size: size, first: first, onVideo: onVideo})
	return nil
}

// EndBroadcast lets go of the current transcoder before the end of its broadcast
// is written. The offline clip starts playlists of its own.
func (s *FileWriterReceiverService) EndBroadcast() {
	s.updatesMu.Lock()
	defer s.updatesMu.Unlock()
	s.updates = playlistUpdates{over: s.updates.identifier}
}

func (s *FileWriterReceiverService) setUpdates(updates playlistUpdates) {
	s.updatesMu.Lock()
	defer s.updatesMu.Unlock()
	s.updates = updates
}

// takeOnVideo returns the function to tell about new video, once.
func (s *FileWriterReceiverService) takeOnVideo(identifier string) func() {
	s.updatesMu.Lock()
	defer s.updatesMu.Unlock()
	if s.updates.identifier != identifier {
		return nil
	}
	onVideo := s.updates.onVideo
	s.updates.onVideo = nil
	return onVideo
}

func (u playlistUpdates) isCurrent(content string) bool {
	return listsSegmentsOf(u.identifier, content)
}

func listsSegmentsOf(identifier, content string) bool {
	return identifier != "" && strings.Contains(content, "stream-"+identifier+"-")
}

// apply returns what players get to see of an update to a variant playlist. It
// returns false when they see nothing of it.
func (u playlistUpdates) apply(relativePath, content string) (string, bool) {
	if u.earlier == nil {
		return content, !listsSegmentsOf(u.over, content)
	}
	if !u.isCurrent(content) {
		// A late one of the transcoder before.
		return "", false
	}
	update := parsePlaylist(content)
	if update.sequence == 0 && len(update.segments) < u.first {
		return "", false
	}
	return u.earlier[relativePath].continueWith(update, u.size).String(), true
}

// isVariantPlaylist reports whether an uploaded file lists the segments of one
// output, rather than the outputs.
func isVariantPlaylist(relativePath string) bool {
	return path.Ext(relativePath) == ".m3u8" && path.Dir(relativePath) != "."
}

// writeVariantPlaylist stores an update from the transcoder. Players read the
// file at any time, so it is replaced as a whole. It returns false when there
// was nothing to write.
func (s *FileWriterReceiverService) writeVariantPlaylist(root *os.Root, relativePath string, body io.Reader) (bool, error) {
	update, err := io.ReadAll(body)
	if err != nil {
		return false, err
	}

	s.updatesMu.Lock()
	updates := s.updates
	s.updatesMu.Unlock()
	content, ok := updates.apply(relativePath, string(update))
	if !ok {
		return false, nil
	}

	temporary := relativePath + ".tmp"
	if err := root.WriteFile(temporary, []byte(content), 0o640); err != nil {
		return false, err
	}
	if err := root.Rename(temporary, relativePath); err != nil {
		return false, err
	}

	if updates.isCurrent(content) {
		if onVideo := s.takeOnVideo(updates.identifier); onVideo != nil {
			onVideo()
		}
	}
	return true, nil
}
