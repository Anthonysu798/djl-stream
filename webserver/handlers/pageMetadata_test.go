package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/broadcastrepository"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/levelrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/services/cache"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/levels"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
	"github.com/Anthonysu798/djl-stream/services/stream"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/platform"
)

const (
	browser    = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36"
	discordBot = "Mozilla/5.0 (compatible; Discordbot/2.0; +https://discordapp.com)"
)

// pageSite is a server with one channel, "vinylbea", and nobody live.
type pageSite struct {
	*Handlers
	t       *testing.T
	account *models.Account
	channel *models.Channel
	people  *accountrepository.Repository
	ds      *datastore.Datastore
}

func newPageSite(t *testing.T) *pageSite {
	t.Helper()
	useWebFiles(t, map[string]string{
		"index.html":             "home",
		channelPage:              "the page of a channel",
		categoryPage:             "the page of a category",
		"browse/index.html":      "browse",
		"help/index.html":        "help",
		"settings/index.html":    "settings",
		"embed/video/index.html": "the player",
		"legal/terms/index.html": "terms",
		"help/go-live/index.html": `<html><head><title>How do I go live? - DJL Stream</title><link rel="icon" href="/favicon.ico"/>` +
			`<meta name="description" content="Open &quot;OBS&quot; &amp; start."/><meta property="og:site_name" content="DJL Stream"/>` +
			`<meta property="og:title" content="How do I go live?"/></head><body><h1>How do I go live?</h1></body></html>`,
	})

	dir := t.TempDir()
	ds, err := datastore.SetupPersistence(filepath.Join(dir, "test.db"), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ds.DB.Close() })
	settings := configrepository.New(ds)
	if err := settings.SetServerName("Night <Radio>"); err != nil {
		t.Fatal(err)
	}
	if err := settings.SetServerURL("https://live.example.com"); err != nil {
		t.Fatal(err)
	}
	cfg := config.NewDefault()
	cfg.TempDir = dir

	mail := mailer.New(mailer.Deps{ConfigRepository: settings})
	people := accountrepository.New(ds)
	accountsSvc := accounts.New(accounts.Deps{Repository: people, ConfigRepository: settings, Mailer: mail})
	level := levels.New(levels.Deps{Repository: levelrepository.New(ds)})
	directory := channels.New(channels.Deps{Repository: channelrepository.New(ds), Accounts: accountsSvc, Levels: level, ConfigRepository: settings})
	live := broadcasts.New(broadcasts.Deps{Repository: broadcastrepository.New(ds), Channels: directory, Activity: level, ConfigRepository: settings, Config: cfg})
	directory.SetLive(live)

	account, err := people.Create(accountrepository.NewAccount{Username: "VinylBea", Email: "bea@example.com", EmailKey: "bea@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	channel, err := directory.ChannelByHandle("vinylbea")
	if err != nil {
		t.Fatal(err)
	}
	pages := cache.New()
	t.Cleanup(pages.Stop)
	return &pageSite{
		Handlers: &Handlers{
			cache:            pages,
			stream:           &stream.Service{},
			configRepository: settings,
			privateStream:    privatestream.New(privatestream.Deps{ConfigRepository: settings}),
			cfg:              cfg,
			platform:         platform.New(platform.Deps{Accounts: accountsSvc, Channels: directory, Broadcasts: live, ConfigRepository: settings, Config: cfg}),
		},
		t:       t,
		account: account,
		channel: channel,
		people:  people,
		ds:      ds,
	}
}

// showInSearchEngines is what the owner of the channel chooses.
func (s *pageSite) showInSearchEngines(show bool) {
	s.t.Helper()
	details := channels.Details{Title: "Late set", Tags: []string{"vinyl"}, SearchEngines: &show}
	if _, err := s.platform.Channels.SetDetails(s.channel.ID, details); err != nil {
		s.t.Fatal(err)
	}
}

func (s *pageSite) get(address, userAgent string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, address, nil)
	request.Header.Set("User-Agent", userAgent)
	response := httptest.NewRecorder()
	s.IndexHandler(response, request)
	return response
}

func wantParts(t *testing.T, page string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(page, part) {
			t.Errorf("%s is missing in\n%s", part, page)
		}
	}
}

func TestStatusOfChannelsAndCategories(t *testing.T) {
	site := newPageSite(t)
	for _, userAgent := range []string{browser, discordBot} {
		for address, want := range map[string]int{
			"/vinylbea":           http.StatusOK,
			"/VINYLBEA/":          http.StatusOK,
			"/main":               http.StatusOK,
			"/nobody":             http.StatusNotFound,
			"/category/music/":    http.StatusOK,
			"/category/knitting/": http.StatusNotFound,
			"/help/go-live/":      http.StatusOK,
			"/help/nothing/":      http.StatusNotFound,
		} {
			if got := site.get(address, userAgent).Code; got != want {
				t.Errorf("%s answers %d to %.20s, want %d", address, got, userAgent, want)
			}
		}
	}
	if got := site.get("/nobody", browser).Body.String(); got != "the page of a channel" {
		t.Errorf("somebody at a channel that does not exist gets %q, want the page", got)
	}
}

func TestSuspendedChannelIsMissing(t *testing.T) {
	site := newPageSite(t)
	if err := site.people.Suspend(site.account, "spam"); err != nil {
		t.Fatal(err)
	}
	if got := site.get("/vinylbea", browser).Code; got != http.StatusNotFound {
		t.Errorf("status = %d, want 404", got)
	}
}

func TestBotsLearnAboutAChannel(t *testing.T) {
	site := newPageSite(t)
	site.showInSearchEngines(true)
	if err := site.people.SetProfile(site.account.ID, `Vinyl "only" <script>alert(1)</script>`, []models.SocialHandle{{Platform: "site", URL: "javascript:alert(1)"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := site.people.SetAvatar(site.account.ID, "0123.png"); err != nil {
		t.Fatal(err)
	}
	response := site.get("/vinylbea", discordBot)
	page := response.Body.String()
	wantParts(t, page,
		`<title>VinylBea - Night &lt;Radio&gt;</title>`,
		`<link rel="canonical" href="https://live.example.com/VinylBea/">`,
		`<meta property="og:site_name" content="Night &lt;Radio&gt;">`,
		`<meta property="og:image" content="https://live.example.com/media/avatars/0123.png">`,
		`content="Vinyl &#34;only&#34; &lt;script&gt;`,
	)
	for _, unwanted := range []string{"<script>", "javascript:alert", "og:video", "ZgotmplZ</", "noindex"} {
		if strings.Contains(page, unwanted) {
			t.Errorf("the page has %s:\n%s", unwanted, page)
		}
	}
	if got := response.Header().Get("Vary"); !strings.Contains(got, "User-Agent") {
		t.Errorf("Vary = %q, so a cache could give people the page for bots", got)
	}
}

func TestBotsLearnThatAChannelIsLive(t *testing.T) {
	channel := &models.Channel{ID: "abc", Handle: "bea", Title: "All <vinyl>"}
	metadata := MetadataPage{Site: "Radio", Title: "bea", Image: "https://x.example/logo", URL: "https://x.example/bea/"}
	metadata.goLive("https://x.example", channel, true)
	page, err := renderMetadata(metadata)
	if err != nil {
		t.Fatal(err)
	}
	wantParts(t, string(page),
		`<meta property="og:title" content="bea: All &lt;vinyl&gt;">`,
		`<meta property="og:image" content="https://x.example/media/channels/abc/thumbnail.jpg">`,
		`<meta property="og:video" content="https://x.example/hls/channels/abc/stream.m3u8">`,
		`<meta property="twitter:player" content="https://x.example/embed/video?channel=bea">`,
	)
}

func TestMissingChannelIsNotIndexed(t *testing.T) {
	page := newPageSite(t).get("/nobody", discordBot).Body.String()
	wantParts(t, page, `<meta name="robots" content="noindex">`)
	if strings.Contains(page, "canonical") {
		t.Error("a page that does not exist has a canonical address")
	}
}

func TestNewChannelIsKeptOutOfSearchEngines(t *testing.T) {
	site := newPageSite(t)
	if _, err := site.ds.DB.Exec("UPDATE channels SET last_live_at = ?, tags = '[\"vinyl\"]'", time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	const (
		tag       = `<meta name="robots" content="noindex">`
		canonical = `<link rel="canonical"`
		tagList   = "<li>vinyl</li>"
	)
	inSitemap := func() bool {
		t.Helper()
		content, err := site.sitemap("https://live.example.com")
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(content.URLs, func(entry sitemapURL) bool { return strings.HasSuffix(entry.Address, "/VinylBea/") })
	}
	check := func(when string, shown bool) {
		t.Helper()
		for _, userAgent := range []string{browser, discordBot} {
			for _, address := range []string{"/vinylbea", "/VinylBea/", "/embed/video/?channel=vinylbea"} {
				want := "noindex"
				if shown {
					want = ""
				}
				response := site.get(address, userAgent)
				if got := response.Header().Get("X-Robots-Tag"); response.Code != http.StatusOK || got != want {
					t.Errorf("%s: %s answers %d with X-Robots-Tag %q to %.20s, want %q", when, address, response.Code, got, userAgent, want)
				}
			}
		}
		page := site.get("/vinylbea", discordBot).Body.String()
		// Somebody can share the link either way.
		wantParts(t, page, `<meta property="og:title" content="VinylBea">`, `<meta property="twitter:card"`)
		if strings.Contains(page, tag) == shown || strings.Contains(page, canonical) != shown || strings.Contains(page, tagList) != shown {
			t.Errorf("%s: the page for bots is\n%s", when, page)
		}
	}

	check("new", false)
	if inSitemap() {
		t.Error("the sitemap has a channel that search engines must not show")
	}
	if listed, _, err := site.platform.Channels.List(channels.Query{All: true, Limit: 10}, nil); err != nil || len(listed) != 1 {
		t.Errorf("the site itself lists %d channels, %v, want the one there is", len(listed), err)
	}
	// Both count at once, although pages for bots are kept for a minute.
	site.showInSearchEngines(true)
	check("turned on", true)
	site.showInSearchEngines(false)
	check("turned off", false)

	// A cache that has the page with the header must not be told that it is current.
	etagOf := func(show bool) string {
		site.showInSearchEngines(show)
		return site.get("/vinylbea", browser).Header().Get("ETag")
	}
	hidden, shown := etagOf(false), etagOf(true)
	if hidden == "" || shown == "" || hidden == shown {
		t.Errorf("the ETags are %s and %s", hidden, shown)
	}
	for etag, want := range map[string]int{hidden: http.StatusOK, shown: http.StatusNotModified} {
		request := httptest.NewRequest(http.MethodGet, "/vinylbea", nil)
		request.Header.Set("User-Agent", browser)
		request.Header.Set("If-None-Match", etag)
		response := httptest.NewRecorder()
		site.IndexHandler(response, request)
		if response.Code != want {
			t.Errorf("a cache with %s gets %d, want %d", etag, response.Code, want)
		}
	}

	for _, address := range []string{"/main", "/embed/video/", "/embed/video/?channel=main", "/help/go-live/", "/category/music/"} {
		if got := site.get(address, browser).Header().Get("X-Robots-Tag"); got != "" {
			t.Errorf("%s has X-Robots-Tag %q", address, got)
		}
	}
}

func TestBotsGetTheTextOfTheHelp(t *testing.T) {
	page := newPageSite(t).get("/help/go-live/", discordBot).Body.String()
	wantParts(t, page,
		`<title>How do I go live? - Night &lt;Radio&gt;</title>`,
		`<meta name="description" content="Open &#34;OBS&#34; &amp; start.">`,
		`<link rel="canonical" href="https://live.example.com/help/go-live/">`,
		`<link rel="icon" href="/favicon.ico"/>`,
		`<h1>How do I go live?</h1>`,
	)
	for _, once := range []string{"<title>", `name="description"`, `property="og:title"`, `property="og:site_name"`, "</head>"} {
		if got := strings.Count(page, once); got != 1 {
			t.Errorf("%s is there %d times", once, got)
		}
	}
}

func TestPagesForBotsAreCachedApart(t *testing.T) {
	site := newPageSite(t)
	home, channel := site.get("/", discordBot).Body.String(), site.get("/vinylbea", discordBot).Body.String()
	if home == channel {
		t.Error("the start page and a channel are the same for bots")
	}
	if err := site.people.SetProfile(site.account.ID, "changed", nil); err != nil {
		t.Fatal(err)
	}
	if got := site.get("/VinylBea/", discordBot).Body.String(); got != channel {
		t.Error("the page of the channel was made again within a minute")
	}
}

func TestPagesWithAnAddressFromTheVisitorAreNotCached(t *testing.T) {
	site := newPageSite(t)
	if err := site.configRepository.SetServerURL(""); err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"attacker.example", "live.example.com"} {
		request := httptest.NewRequest(http.MethodGet, "/vinylbea", nil)
		request.Host = host
		request.Header.Set("User-Agent", discordBot)
		response := httptest.NewRecorder()
		site.IndexHandler(response, request)
		wantParts(t, response.Body.String(), `<meta property="og:url" content="http://`+host+`/VinylBea/">`)
	}
}

func TestPlayersOfAnOfflineChannelGetThePage(t *testing.T) {
	site := newPageSite(t)
	if got := site.get("/vinylbea", "VLC/3.0.20 LibVLC/3.0.20").Code; got != http.StatusOK {
		t.Errorf("status = %d, want 200", got)
	}
}

func TestSitemap(t *testing.T) {
	site := newPageSite(t)
	get := func() *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		site.GetSitemap(response, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
		return response
	}

	content, err := site.sitemap("https://live.example.com")
	if err != nil {
		t.Fatal(err)
	}
	addresses := map[string]bool{}
	for _, entry := range content.URLs {
		addresses[strings.TrimPrefix(entry.Address, "https://live.example.com")] = true
	}
	for address, want := range map[string]bool{
		"/": true, "/help/": true, "/help/go-live/": true, "/legal/terms/": true, "/settings/": false, "/VinylBea/": false,
	} {
		if addresses[address] != want {
			t.Errorf("%s is in the sitemap: %t, want %t", address, addresses[address], want)
		}
	}

	// The list of channels is kept for a moment, so this takes another site.
	site = newPageSite(t)
	site.showInSearchEngines(true)
	if _, err := site.ds.DB.Exec("UPDATE channels SET last_live_at = ?", time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	wantParts(t, get().Body.String(), "<?xml", "<loc>https://live.example.com/VinylBea/</loc><lastmod>")

	if err := site.configRepository.SetDisableSearchIndexing(true); err != nil {
		t.Fatal(err)
	}
	if got := get().Code; got != http.StatusNotFound {
		t.Errorf("status = %d while search engines are to stay away, want 404", got)
	}
}

// Visitors choose the address then, so each of them would get a new one.
func TestNoSitemapWithoutAnAddress(t *testing.T) {
	site := newPageSite(t)
	if err := site.configRepository.SetServerURL(""); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	site.GetSitemap(response, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	if response.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", response.Code)
	}
	response = httptest.NewRecorder()
	site.GetRobotsDotTxt(response, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	if strings.Contains(response.Body.String(), "Sitemap") {
		t.Errorf("robots.txt says %s", response.Body.String())
	}
}

func TestRobotsKeepsPrivatePagesOut(t *testing.T) {
	site := newPageSite(t)
	response := httptest.NewRecorder()
	site.GetRobotsDotTxt(response, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	wantParts(t, response.Body.String(),
		"Disallow: /settings/", "Disallow: /dashboard/", "Disallow: /admin/", "Sitemap: https://live.example.com/sitemap.xml")
}
