package handlers

import (
	"bytes"
	"encoding/xml"
	"errors"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/services/plugins"
	"github.com/Anthonysu798/djl-stream/static"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// botPagesAge is how old a page for bots can be.
	botPagesAge = time.Minute

	// The sitemap has the channels that were live lately, and not more than this.
	recentlyLive       = 30 * 24 * time.Hour
	maxSitemapChannels = 1000
)

// MetadataPage is what other sites and search engines learn about a page of this
// one. They don't run its scripts. Some of it was written by visitors, so it is
// only used in templates that escape it.
type MetadataPage struct {
	Site  string
	Title string
	// Description is one or a few sentences.
	Description string
	URL         string
	Image       string
	// Video is nil unless there is something to watch right now.
	Video *metadataVideo
	Tags  []string
	Links []models.SocialHandle
	// NoIndex is for a page that search engines must not show. It leaves out what
	// only they read, and keeps what the preview of a shared link is made of.
	NoIndex bool
	// OwnIcons is whether the site has our icons, and not one of its operator.
	OwnIcons bool
}

type metadataVideo struct {
	Playlist string
	// Player is a page with nothing but the player.
	Player string
}

// FullTitle is the title of the page in a browser.
func (m MetadataPage) FullTitle() string {
	if m.Title == m.Site {
		return m.Site
	}
	return m.Title + " - " + m.Site
}

// siteAddress returns the address of this site without a slash at the end. It is
// certain when the operator has set it. Otherwise it is what the visitor sent,
// so nothing that is made with it may be shown to another visitor.
func (h *Handlers) siteAddress(r *http.Request) (address string, isCertain bool) {
	if server, err := url.Parse(h.configRepository.GetServerURL()); err == nil && server.Host != "" {
		return server.Scheme + "://" + server.Host, true
	}
	scheme := "http"
	if plugins.RequestIsSecure(r) {
		scheme = "https"
	}
	return scheme + "://" + r.Host, false
}

// serveToBot answers a bot. render gets the address of the site. name tells the
// pages apart in the cache, and is empty for one that is not kept.
func (h *Handlers) serveToBot(w http.ResponseWriter, r *http.Request, status int, name string, render func(site string) ([]byte, error)) {
	site, isCertain := h.siteAddress(r)
	keep := name != "" && isCertain
	pages := h.cache.GetOrCreate("bot-pages", botPagesAge)

	var page []byte
	if keep {
		page = pages.Get(site + name)
	}
	if page == nil {
		var err error
		if page, err = render(site); err != nil {
			log.Errorln("unable to make a page for a bot:", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if keep {
			pages.Set(site+name, page)
		}
	}

	// People get something else at this address.
	w.Header().Add("Vary", "User-Agent")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(page) //nolint:gosec // G705: rendered by html/template, or a page of our own
}

func (h *Handlers) newMetadata(site, title, description, address string) MetadataPage {
	return MetadataPage{
		Site:        configrepository.PublicName(h.configRepository),
		Title:       title,
		Description: description,
		URL:         site + address,
		Image:       site + "/logo/external",
		OwnIcons:    h.configRepository.GetFaviconPath() == "",
	}
}

func renderMetadata(metadata MetadataPage) ([]byte, error) {
	return renderMetadataPart("metadata.html.tmpl", metadata)
}

func renderMetadataPart(name string, metadata MetadataPage) ([]byte, error) {
	tmpl, err := static.GetBotMetadataTemplate()
	if err != nil {
		return nil, err
	}
	var page bytes.Buffer
	err = tmpl.ExecuteTemplate(&page, name, metadata)
	return page.Bytes(), err
}

// handleScraperMetadataPage gives a bot the start page.
func (h *Handlers) handleScraperMetadataPage(w http.ResponseWriter, r *http.Request, isPrivate bool) {
	h.serveOwnMetadata(w, r, "/", isPrivate)
}

// serveOwnMetadata keeps what was made while the stream was public apart from
// what is made while it is private.
func (h *Handlers) serveOwnMetadata(w http.ResponseWriter, r *http.Request, address string, isPrivate bool) {
	name := address
	if isPrivate {
		name += " private"
	}
	h.serveToBot(w, r, http.StatusOK, name, func(site string) ([]byte, error) {
		return renderMetadata(h.ownMetadata(site, address, isPrivate))
	})
}

// ownMetadata describes the server and its own stream. Of a private stream it
// tells nothing, not even that there is one.
func (h *Handlers) ownMetadata(site, address string, isPrivate bool) MetadataPage {
	settings := h.configRepository
	if isPrivate {
		name := configrepository.PublicName(settings)
		return h.newMetadata(site, name, "Live channels on "+name+".", address)
	}
	metadata := h.newMetadata(site, configrepository.PublicName(settings), settings.GetServerSummary(), address)
	metadata.Tags = settings.GetServerMetadataTags()
	metadata.Links = settings.GetSocialHandles()
	if !h.stream.GetStatus().Online {
		return metadata
	}
	metadata.Video = &metadataVideo{Playlist: site + "/hls/stream.m3u8", Player: site + "/embed/video"}
	if utils.DoesFileExists(filepath.Join(h.cfg.TempDir, thumbnailFilename)) {
		metadata.Image = site + "/" + thumbnailFilename
	}
	return metadata
}

// serveChannelPage answers for a channel. A channel that does not exist has a
// page that says so, and the status says it to programs.
func (h *Handlers) serveChannelPage(w http.ResponseWriter, r *http.Request, handle string, wantsVideo bool) {
	isBot := utils.IsUserAgentABot(r.UserAgent())
	if strings.EqualFold(handle, models.MainChannelHandle) {
		switch {
		case wantsVideo && h.stream.GetStatus().Online:
			redirectToVideo(w, r, "/hls/stream.m3u8")
		case isBot:
			h.serveOwnMetadata(w, r, "/"+models.MainChannelHandle+"/", h.privateStream.Enabled())
		default:
			serveWebPage(w, r, channelPage, http.StatusOK)
		}
		return
	}

	channel, err := h.platform.Channels.ChannelByHandle(handle)
	switch {
	case errors.Is(err, models.ErrChannelNotFound):
		h.serveMissing(w, r, channelPage, "This channel does not exist")
		return
	case err != nil:
		// The page asks again and can say what is wrong. Whether search engines may
		// show the channel is not known either.
		log.Errorln("unable to look up a channel:", err)
		keepOutOfSearchEngines(w)
		serveWebPage(w, r, channelPage, http.StatusOK)
		return
	}
	if !channel.SearchEngines {
		keepOutOfSearchEngines(w)
	}

	if wantsVideo {
		if _, isLive := h.platform.Broadcasts.LiveChannel(channel.ID); isLive {
			redirectToVideo(w, r, channelPlaylist(channel.ID))
			return
		}
	}
	if isBot {
		name := "/" + channel.Handle
		if !channel.SearchEngines {
			// So that a change counts at once.
			name += " noindex"
		}
		h.serveToBot(w, r, http.StatusOK, name, func(site string) ([]byte, error) {
			metadata, err := h.channelMetadata(site, channel)
			if err != nil {
				return nil, err
			}
			return renderMetadata(metadata)
		})
		return
	}
	serveWebPage(w, r, channelPage, http.StatusOK)
}

// keepOutOfSearchEngines tells search engines not to show this answer. They have
// to be able to read it for that, so robots.txt must not close the address. It
// would also tell everybody which channels these are.
func keepOutOfSearchEngines(w http.ResponseWriter) {
	w.Header().Set("X-Robots-Tag", "noindex")
}

// markEmbed keeps the player and the chat of a channel out of search engines
// when its page is.
func (h *Handlers) markEmbed(w http.ResponseWriter, r *http.Request) {
	handle := r.URL.Query().Get("channel")
	if !strings.HasPrefix(r.URL.Path, "/embed/") || handle == "" || strings.EqualFold(handle, models.MainChannelHandle) {
		return
	}
	if channel, err := h.platform.Channels.ChannelByHandle(handle); err != nil || !channel.SearchEngines {
		keepOutOfSearchEngines(w)
	}
}

func channelPlaylist(channelID string) string {
	return "/hls/channels/" + channelID + "/stream.m3u8"
}

// redirectToVideo sends a player from a page to what the page plays.
func redirectToVideo(w http.ResponseWriter, r *http.Request, playlist string) {
	// Browsers get the page at this address.
	w.Header().Add("Vary", "Accept, User-Agent")
	http.Redirect(w, r, playlist, http.StatusTemporaryRedirect)
}

func (h *Handlers) channelMetadata(site string, channel *models.Channel) (MetadataPage, error) {
	profile, err := h.platform.Channels.Profile(channel)
	if err != nil {
		return MetadataPage{}, err
	}
	metadata := h.newMetadata(site, channel.Handle, profile.Bio, "/"+channel.Handle+"/")
	metadata.NoIndex = !channel.SearchEngines
	metadata.Tags = channel.Tags
	metadata.Links = profile.Links
	if channel.Avatar != "" {
		metadata.Image = site + "/media/avatars/" + channel.Avatar
	}
	if metadata.Description == "" {
		metadata.Description = channel.Title
	}
	if metadata.Description == "" {
		metadata.Description = channel.Handle + " streams on " + metadata.Site + "."
	}
	if directory, isLive := h.platform.Broadcasts.PicturesDirectory(channel.ID); isLive {
		metadata.goLive(site, channel, utils.DoesFileExists(filepath.Join(directory, broadcasts.ThumbnailFile)))
	}
	return metadata, nil
}

// goLive adds what there is only while a channel is live.
func (m *MetadataPage) goLive(site string, channel *models.Channel, hasThumbnail bool) {
	m.Video = &metadataVideo{Playlist: site + channelPlaylist(channel.ID), Player: site + "/embed/video?channel=" + channel.Handle}
	if channel.Title != "" {
		m.Title = channel.Handle + ": " + channel.Title
	}
	if hasThumbnail {
		m.Image = site + "/media/channels/" + channel.ID + "/" + broadcasts.ThumbnailFile
	}
}

// serveCategoryPage answers for a category.
func (h *Handlers) serveCategoryPage(w http.ResponseWriter, r *http.Request, slug string) {
	category, err := h.platform.Channels.Category(slug)
	switch {
	case errors.Is(err, channels.ErrCategoryNotFound):
		h.serveMissing(w, r, categoryPage, "This category does not exist")
	case err == nil && utils.IsUserAgentABot(r.UserAgent()):
		h.serveToBot(w, r, http.StatusOK, "/category/"+slug, func(site string) ([]byte, error) {
			name := category.Category.Name
			description := "Live channels in " + name + " on " + configrepository.PublicName(h.configRepository) + "."
			return renderMetadata(h.newMetadata(site, name, description, "/category/"+slug+"/"))
		})
	default:
		if err != nil {
			log.Errorln("unable to look up a category:", err)
		}
		serveWebPage(w, r, categoryPage, http.StatusOK)
	}
}

// serveMissing answers for something that isn't there. People see the page, which
// says so in their language.
func (h *Handlers) serveMissing(w http.ResponseWriter, r *http.Request, page, message string) {
	if !utils.IsUserAgentABot(r.UserAgent()) {
		serveWebPage(w, r, page, http.StatusNotFound)
		return
	}
	// Anybody can ask for any address, so this is not kept.
	h.serveToBot(w, r, http.StatusNotFound, "", func(site string) ([]byte, error) {
		metadata := h.newMetadata(site, message, "It was deleted, or the address is wrong.", r.URL.Path)
		metadata.NoIndex = true
		return renderMetadata(metadata)
	})
}

var (
	// exportedTags are the tags of web/components/platform/info/PageHead.tsx.
	exportedTags = regexp.MustCompile(`<title[^>]*>[^<]*</title>|<meta [^>]*(?:name|property)="(?:description|og:[a-z_:]+|twitter:[a-z_:]+)"[^>]*>`)

	exportedTitle       = regexp.MustCompile(`<meta property="og:title" content="([^"]*)"`)
	exportedDescription = regexp.MustCompile(`<meta name="description" content="([^"]*)"`)
)

// serveExportedPageToBot gives a bot a page that is the same for everybody, such
// as the help. The export already has its text. What is missing is what the
// build can't know: the name and the address of the site. It returns false for
// an address that has no such page.
func (h *Handlers) serveExportedPageToBot(w http.ResponseWriter, r *http.Request) bool {
	name, isPage := exportedPage(r.URL.Path)
	if !isPage {
		return false
	}
	page, err := fs.ReadFile(webFiles, name)
	if err != nil {
		return false
	}
	h.serveToBot(w, r, http.StatusOK, r.URL.Path, func(site string) ([]byte, error) {
		return h.withMetadata(page, site, r.URL.Path)
	})
	return true
}

// exportedPage returns the file of a page that anybody can look at.
func exportedPage(urlPath string) (name string, ok bool) {
	if !strings.HasSuffix(urlPath, "/") || path.Clean(urlPath)+"/" != urlPath {
		return "", false
	}
	part, _, _ := strings.Cut(strings.Trim(urlPath, "/"), "/")
	switch part {
	case "", "admin", "embed", "private", "_next":
		return "", false
	}
	return strings.TrimPrefix(urlPath, "/") + "index.html", true
}

func (h *Handlers) withMetadata(page []byte, site, address string) ([]byte, error) {
	title := exported(exportedTitle, page)
	if title == "" {
		title = configrepository.PublicName(h.configRepository)
	}
	tags, err := renderMetadataPart("tags", h.newMetadata(site, title, exported(exportedDescription, page), address))
	if err != nil {
		return nil, err
	}
	head, body, found := bytes.Cut(page, []byte("</head>"))
	if !found {
		return page, nil
	}
	return bytes.Join([][]byte{exportedTags.ReplaceAll(head, nil), tags, []byte("</head>"), body}, nil), nil
}

func exported(tag *regexp.Regexp, page []byte) string {
	match := tag.FindSubmatch(page)
	if match == nil {
		return ""
	}
	return html.UnescapeString(string(match[1]))
}

type sitemapURL struct {
	Address  string `xml:"loc"`
	Modified string `xml:"lastmod,omitempty"`
}

type sitemap struct {
	XMLName xml.Name     `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []sitemapURL `xml:"url"`
}

// GetSitemap tells search engines about the pages that are the same for
// everybody and the channels that were live lately and may be shown there.
func (h *Handlers) GetSitemap(w http.ResponseWriter, r *http.Request) {
	if h.configRepository.GetDisableSearchIndexing() {
		http.NotFound(w, r)
		return
	}
	site, isCertain := h.siteAddress(r)
	pages := h.cache.GetOrCreate("sitemap", botPagesAge)
	var answer []byte
	if isCertain {
		answer = pages.Get(site)
	}
	if answer == nil {
		content, err := h.sitemap(site)
		if err == nil {
			answer, err = xml.Marshal(content)
		}
		if err != nil {
			log.Errorln("unable to make the sitemap:", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if isCertain {
			pages.Set(site, answer)
		}
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write(append([]byte(xml.Header), answer...)) //nolint:gosec // G705: encoded as XML
}

func (h *Handlers) sitemap(site string) (*sitemap, error) {
	content := &sitemap{URLs: []sitemapURL{{Address: site + "/"}}}
	for _, pattern := range []string{"browse/index.html", "help/index.html", "help/*/index.html", "legal/*/index.html"} {
		files, err := fs.Glob(webFiles, pattern)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			content.URLs = append(content.URLs, sitemapURL{Address: site + "/" + strings.TrimSuffix(file, "index.html")})
		}
	}

	listings, _, err := h.platform.Channels.List(channels.Query{All: true, Limit: maxSitemapChannels}, nil)
	if err != nil {
		return nil, err
	}
	for _, listing := range listings {
		last := listing.Channel.LastLiveAt
		if !listing.Channel.SearchEngines {
			continue
		}
		if listing.Live == nil && (last == nil || time.Since(*last) > recentlyLive) {
			continue
		}
		entry := sitemapURL{Address: site + "/" + listing.Channel.Handle + "/"}
		if last != nil {
			entry.Modified = last.UTC().Format(time.DateOnly)
		}
		content.URLs = append(content.URLs, entry)
	}
	return content, nil
}
