package handlers

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	contentTypeJPEG = "image/jpeg"
	contentTypeGIF  = "image/gif"

	thumbnailFilename = "thumbnail.jpg"
)

// GetThumbnail will return the thumbnail image as a response.
func (h *Handlers) GetThumbnail(w http.ResponseWriter, r *http.Request) {
	imageFilename := thumbnailFilename
	imagePath := filepath.Join(h.cfg.TempDir, imageFilename)
	httpCacheTime := utils.GetCacheDurationSecondsForPath(imagePath)
	inMemoryCacheTime := time.Duration(15) * time.Second

	var imageBytes []byte
	var err error

	if h.previewThumbCache.Get(imagePath) != nil {
		ci := h.previewThumbCache.Get(imagePath)
		imageBytes = ci.Value()
	} else if utils.DoesFileExists(imagePath) {
		imageBytes, err = getImage(imagePath)
		h.previewThumbCache.Set(imagePath, imageBytes, inMemoryCacheTime)
	} else {
		h.GetLogo(w, r)
		return
	}

	if err != nil {
		h.GetLogo(w, r)
		return
	}

	writeBytesAsImage(imageBytes, contentTypeJPEG, w, httpCacheTime)
}

// GetPreview will return the preview gif as a response.
func (h *Handlers) GetPreview(w http.ResponseWriter, r *http.Request) {
	imageFilename := "preview.gif"
	imagePath := filepath.Join(h.cfg.TempDir, imageFilename)
	httpCacheTime := utils.GetCacheDurationSecondsForPath(imagePath)
	inMemoryCacheTime := time.Duration(15) * time.Second

	var imageBytes []byte
	var err error

	if h.previewThumbCache.Get(imagePath) != nil {
		ci := h.previewThumbCache.Get(imagePath)
		imageBytes = ci.Value()
	} else if utils.DoesFileExists(imagePath) {
		imageBytes, err = getImage(imagePath)
		h.previewThumbCache.Set(imagePath, imageBytes, inMemoryCacheTime)
	} else {
		h.GetLogo(w, r)
		return
	}

	if err != nil {
		h.GetLogo(w, r)
		return
	}

	writeBytesAsImage(imageBytes, contentTypeGIF, w, httpCacheTime)
}

// GetChannelPicture answers for the pictures of the channels that are live, at
// /media/channels/{channelID}/{file}. There is only the thumbnail.
func (h *Handlers) GetChannelPicture(w http.ResponseWriter, r *http.Request) {
	// Like for the video, the folder doesn't come from the request.
	directory, isLive := h.platform.Broadcasts.PicturesDirectory(chi.URLParam(r, "channelID"))
	if chi.URLParam(r, "file") != broadcasts.ThumbnailFile || !isLive {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if !h.platform.Channels.IsLiveForSearchEngines(chi.URLParam(r, "channelID")) {
		keepOutOfSearchEngines(w)
	}
	// It is replaced all the time.
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", contentTypeJPEG)
	serveFileInRoot(w, r, directory, broadcasts.ThumbnailFile)
}
