package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/static"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

// IndexHandler handles the default index route.
func (h *Handlers) IndexHandler(w http.ResponseWriter, r *http.Request) {
	middleware.EnableCors(w)

	isIndexRequest := r.URL.Path == "/" || filepath.Base(r.URL.Path) == "index.html" || filepath.Base(r.URL.Path) == ""
	wantsVideo := utils.IsUserAgentAPlayer(r.UserAgent()) || requestAcceptsVideo(r)

	// The start page belongs to the whole site and stays open while the server's
	// own stream is private. Then it must not tell anything about that stream.
	isPrivate := isIndexRequest && h.privateStream.Enabled()

	if isIndexRequest && wantsVideo && !isPrivate {
		http.Redirect(w, r, "/hls/stream.m3u8", http.StatusTemporaryRedirect)
		return
	}

	// For search engine bots and social scrapers return a special
	// server-rendered page.
	if utils.IsUserAgentABot(r.UserAgent()) && isIndexRequest {
		h.handleScraperMetadataPage(w, r, isPrivate)
		return
	}

	// Set a cache control max-age header
	middleware.SetCachingHeaders(w, r)

	nonceRandom, _ := utils.GenerateRandomString(16)

	// Set our global HTTP headers
	middleware.SetHeaders(w, r, fmt.Sprintf("nonce-%s", nonceRandom))

	if isIndexRequest {
		h.renderIndexHtml(w, r, nonceRandom, isPrivate)
		return
	}

	if handle := channelHandle(r.URL.Path); handle != "" {
		h.serveChannelPage(w, r, handle, wantsVideo)
		return
	}
	if slug := categorySlug(r.URL.Path); slug != "" {
		h.serveCategoryPage(w, r, slug)
		return
	}
	if utils.IsUserAgentABot(r.UserAgent()) && h.serveExportedPageToBot(w, r) {
		return
	}

	h.markEmbed(w, r)
	serveWeb(w, r)
}

func requestAcceptsVideo(r *http.Request) bool {
	for _, accept := range r.Header.Values("Accept") {
		for _, mediaRange := range strings.Split(accept, ",") {
			mediaType, params, err := mime.ParseMediaType(strings.TrimSpace(mediaRange))
			if err != nil {
				continue
			}

			if quality, ok := params["q"]; ok {
				q, err := strconv.ParseFloat(quality, 64)
				if err != nil || q <= 0 || q > 1 {
					continue
				}
			}

			if strings.HasPrefix(mediaType, "video/") ||
				mediaType == "application/vnd.apple.mpegurl" ||
				mediaType == "application/x-mpegurl" {
				return true
			}
		}
	}

	return false
}

// serverSideContent is what the server fills into the start page.
type serverSideContent struct {
	Name             string
	Summary          string
	RequestedURL     string
	TagsString       string
	ThumbnailURL     string
	Thumbnail        string
	Image            string
	StatusJSON       string
	ServerConfigJSON string
	EmbedVideo       string
	Nonce            string
}

// startPageContent returns what the start page starts with. For a private
// stream that is the name and the logo of the site and nothing else.
func (h *Handlers) startPageContent(r *http.Request, nonce string, isPrivate bool) (serverSideContent, error) {
	settings := h.configRepository
	content := serverSideContent{
		Name:         configrepository.PublicName(settings),
		RequestedURL: settings.GetServerURL() + "/",
		Image:        "logo/external",
		Nonce:        nonce,
	}
	if isPrivate {
		site, err := json.Marshal(map[string]string{"name": content.Name})
		content.ThumbnailURL, content.Thumbnail = content.Image, content.Image
		content.StatusJSON, content.ServerConfigJSON = "{}", string(site)
		return content, err
	}

	status, err := json.Marshal(h.getStatusResponse())
	if err != nil {
		return content, err
	}
	config, err := json.Marshal(h.getConfigResponse(r))
	content.Summary = settings.GetServerSummary()
	content.TagsString = strings.Join(settings.GetServerMetadataTags(), ",")
	content.ThumbnailURL, content.Thumbnail = thumbnailFilename, thumbnailFilename
	content.StatusJSON, content.ServerConfigJSON = string(status), string(config)
	content.EmbedVideo = "embed/video"
	return content, err
}

func (h *Handlers) renderIndexHtml(w http.ResponseWriter, r *http.Request, nonce string, isPrivate bool) {
	content, err := h.startPageContent(r, nonce, isPrivate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	index, err := static.GetWebIndexTemplate()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Use a buffer to ensure that we do not write a partial response header before checking for errors
	var buf bytes.Buffer
	if err := index.Execute(&buf, content); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}
