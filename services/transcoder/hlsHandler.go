package transcoder

import (
	"sync"

	"github.com/Anthonysu798/djl-stream/models"
)

// HLSHandler gets told about available HLS playlists and segments.
type HLSHandler struct {
	// mu guards storage, which is replaced when a broadcast starts while
	// files of an earlier transcoder can still be arriving.
	mu      sync.RWMutex
	storage models.StorageProvider
}

// SetStorage replaces the storage provider that is told about new files.
func (h *HLSHandler) SetStorage(storage models.StorageProvider) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.storage = storage
}

func (h *HLSHandler) getStorage() models.StorageProvider {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.storage
}

// SegmentWritten is fired when a HLS segment is written to disk.
func (h *HLSHandler) SegmentWritten(localFilePath string) {
	h.getStorage().SegmentWritten(localFilePath)
}

// VariantPlaylistWritten is fired when a HLS variant playlist is written to disk.
func (h *HLSHandler) VariantPlaylistWritten(localFilePath string) {
	h.getStorage().VariantPlaylistWritten(localFilePath)
}

// MasterPlaylistWritten is fired when a HLS master playlist is written to disk.
func (h *HLSHandler) MasterPlaylistWritten(localFilePath string) {
	h.getStorage().MasterPlaylistWritten(localFilePath)
}
