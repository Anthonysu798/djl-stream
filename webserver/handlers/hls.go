package handlers

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/metrics"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

const (
	playlistExtension = ".m3u8"

	// masterPlaylist lists the qualities of a stream.
	masterPlaylist = "stream.m3u8"
)

// HandleHLSRequest will manage all requests to HLS content.
func (h *Handlers) HandleHLSRequest(w http.ResponseWriter, r *http.Request) {
	// Sanity check to limit requests to HLS file types.
	if filepath.Ext(r.URL.Path) != playlistExtension && filepath.Ext(r.URL.Path) != ".ts" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	requestedPath := r.URL.Path
	relativePath := strings.TrimPrefix(requestedPath, "/hls/")
	if !filepath.IsLocal(relativePath) {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// The channels have their video next to that of the server's own stream.
	if channelPath, isChannel := strings.CutPrefix(relativePath, "channels/"); isChannel {
		h.handleChannelHLSRequest(w, r, channelPath)
		return
	}

	// If using external storage then only allow requests for the
	// master playlist at stream.m3u8, no variants or segments.
	if h.configRepository.GetS3Config().Enabled && relativePath != masterPlaylist {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Players that support CMCD attach their own playback measurements to
	// media requests; harvest them from every request that carries them.
	// The CMCD identity, when present, is the client's metrics identity.
	requestClientID := utils.GenerateClientIDFromRequest(r)
	cmcdKeys := parseCMCDRequest(r)
	if cmcdKeys != nil {
		h.registerCMCDKeys(cmcdClientID(r, cmcdKeys), requestClientID, cmcdKeys)
	}

	isPlaylist := path.Ext(r.URL.Path) == playlistExtension
	setHLSHeaders(w, relativePath)
	if isPlaylist {
		// Use this as an opportunity to mark this viewer as active.
		viewer := models.GenerateViewerFromRequest(r)
		h.stream.SetViewerActive(&viewer)
	}

	// Time online segment transfers as a server-side observation. Playlist
	// requests and offline streams cannot be observed, so avoid their metrics
	// lock acquisition on this hot path.
	observe := !isPlaylist && h.stream.GetStatus().Online
	var observation metrics.ServerObservation
	if observe {
		observation = h.metrics.ServerObservationFor(requestClientID)
		observe = !observation.Suppressed
	}

	cw := &countingResponseWriter{ResponseWriter: w}
	start := time.Now()
	if serveFileInRoot(cw, r, h.cfg.HLSDirectory, relativePath) && observe {
		h.registerServedSegmentMetrics(r, observation.ClientID, requestClientID, cw.bytes, time.Since(start), observation.SpeedKnown)
	}
}

// handleChannelHLSRequest answers for the video of a channel. channelPath
// follows on /hls/channels/. It leaves out what the server measures about its
// own stream. The page of a channel reports its viewers itself.
func (h *Handlers) handleChannelHLSRequest(w http.ResponseWriter, r *http.Request, channelPath string) {
	channelID, relativePath, _ := strings.Cut(channelPath, "/")
	// The folder comes from the channels that are live, never from the request.
	directory, found := h.platform.Broadcasts.VideoDirectory(channelID)
	if !found || !filepath.IsLocal(relativePath) ||
		(h.configRepository.GetS3Config().Enabled && relativePath != masterPlaylist) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	setHLSHeaders(w, relativePath)
	serveFileInRoot(w, r, directory, relativePath)
}

// setHLSHeaders sets what caches, players and other websites have to know.
func setHLSHeaders(w http.ResponseWriter, relativePath string) {
	if path.Ext(relativePath) == playlistExtension {
		// Playlists should never be cached.
		middleware.DisableCache(w)

		// Force the correct content type
		w.Header().Set("Content-Type", "application/x-mpegURL")
	} else {
		cacheTime := utils.GetCacheDurationSecondsForPath(relativePath)
		w.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(cacheTime))
	}
	middleware.EnableCors(w)
}

// serveFileInRoot answers with a file that has to be within a directory. It
// returns false when there is none.
func serveFileInRoot(w http.ResponseWriter, r *http.Request, directory, relativePath string) bool {
	file, err := os.OpenInRoot(directory, relativePath)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return false
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || info.IsDir() {
		w.WriteHeader(http.StatusNotFound)
		return false
	}
	http.ServeContent(w, r, relativePath, info.ModTime(), file)
	return true
}
