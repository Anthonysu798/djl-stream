package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/announcementrepository"
	"github.com/Anthonysu798/djl-stream/persistence/broadcastrepository"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/copyrightrepository"
	"github.com/Anthonysu798/djl-stream/persistence/levelrepository"
	"github.com/Anthonysu798/djl-stream/persistence/safetyrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/announcements"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/copyright"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/levels"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/services/media"
	"github.com/Anthonysu798/djl-stream/services/safety"
	"github.com/Anthonysu798/djl-stream/services/stream"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// channelSite is a handler on a real database, with nobody live.
type channelSite struct {
	*Handler
	t        *testing.T
	ds       *datastore.Datastore
	accounts *accountrepository.Repository
}

func newChannelSite(t *testing.T, usernames ...string) *channelSite {
	t.Helper()
	dir := t.TempDir()
	ds, err := datastore.SetupPersistence(filepath.Join(dir, "test.db"), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ds.DB.Close() })

	settings := configrepository.New(ds)
	mail := mailer.New(mailer.Deps{ConfigRepository: settings})
	site := &channelSite{t: t, ds: ds, accounts: accountrepository.New(ds)}
	pictures := media.New(media.Deps{Directory: filepath.Join(dir, "media")})
	keeper := safety.New(safety.Deps{Repository: safetyrepository.New(ds), Accounts: site.accounts, ConfigRepository: settings, Mailer: mail})
	people := accounts.New(accounts.Deps{Repository: site.accounts, ConfigRepository: settings, Mailer: mail, Media: pictures, Gate: keeper})
	level := levels.New(levels.Deps{Repository: levelrepository.New(ds)})
	directory := channels.New(channels.Deps{
		Repository:       channelrepository.New(ds),
		Accounts:         people,
		Levels:           level,
		ConfigRepository: settings,
		Alarm:            keeper,
	})
	history := broadcastrepository.New(ds)
	live := broadcasts.New(broadcasts.Deps{Repository: history, Channels: directory, Activity: level, ConfigRepository: settings, Config: config.NewDefault(), Gate: keeper})
	directory.SetLive(live)
	guard, err := botguard.New()
	if err != nil {
		t.Fatal(err)
	}
	messages := chatmessagerepository.New(ds)
	site.Handler = New(Deps{
		Accounts:   people,
		Channels:   directory,
		Broadcasts: live,
		Levels:     level,
		Mailer:     mail,
		Media:      pictures,
		Safety:     keeper,
		Announcements: announcements.New(announcements.Deps{
			Repository: announcementrepository.New(ds), Mailer: mail, Site: settings, SiteName: func() string { return "Site" },
		}),
		Guard: guard,
		Copyright: copyright.New(copyright.Deps{
			Repository: copyrightrepository.New(ds), Accounts: people, ConfigRepository: settings, Mailer: mail, Guard: guard, Alarm: keeper,
		}),
		Chat:                  chat.New(chat.Deps{ConfigRepository: settings, ChatMessageRepository: messages, Rooms: directory, Activity: level}),
		ChatMessageRepository: messages,
		BroadcastRepository:   history,
		Stream:                &stream.Service{},
		ConfigRepository:      settings,
	})
	for _, username := range usernames {
		site.signUp(username)
	}
	return site
}

// signUp creates an account whose session token is its username.
func (s *channelSite) signUp(username string) {
	s.t.Helper()
	account, err := s.accounts.Create(accountrepository.NewAccount{Username: username, Email: username + "@example.com", EmailKey: username + "@example.com"})
	if err != nil {
		s.t.Fatal(err)
	}
	hash := sha256.Sum256([]byte(username))
	now := time.Now().UTC()
	if _, err := s.accounts.CreateSession(models.AccountSession{AccountID: account.ID, CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(time.Hour)}, hex.EncodeToString(hash[:]), ""); err != nil {
		s.t.Fatal(err)
	}
}

// ask runs a handler as somebody, or as a guest without a username.
func (s *channelSite) ask(username, body string, handle func(http.ResponseWriter, *http.Request)) *httptest.ResponseRecorder {
	s.t.Helper()
	r := httptest.NewRequest(http.MethodPost, "http://stream.example:8080/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if username != "" {
		r.AddCookie(&http.Cookie{Name: accounts.SessionCookie, Value: username})
	}
	w := httptest.NewRecorder()
	handle(w, r)
	return w
}

func expectAnswer(t *testing.T, what string, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var refusal generated.PlatformError
	if w.Code >= http.StatusBadRequest {
		if err := json.Unmarshal(w.Body.Bytes(), &refusal); err != nil {
			t.Errorf("%s: %v in %q", what, err, w.Body)
		}
	}
	if w.Code != status || refusal.Code != code {
		t.Errorf("%s: %d %q, want %d %q", what, w.Code, refusal.Code, status, code)
	}
}

func readAnswer[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var answer T
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if err := json.NewDecoder(io.TeeReader(w.Body, io.Discard)).Decode(&answer); err != nil {
		t.Fatal(err)
	}
	return answer
}

func onChannel(handle string, handler func(http.ResponseWriter, *http.Request, string)) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) { handler(w, r, handle) }
}

func onPerson(handle, username string, handler func(http.ResponseWriter, *http.Request, string, string)) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) { handler(w, r, handle, username) }
}

func TestChannelPage(t *testing.T) {
	s := newChannelSite(t, "Anna", "bob")
	if _, err := s.ds.DB.Exec(`UPDATE accounts SET bio = 'Hi', links = '[{"platform":"mastodon","url":"https://example.com/@anna"}]', avatar = 'a.png', banner = 'b.png' WHERE username_key = 'anna'`); err != nil {
		t.Fatal(err)
	}
	page := readAnswer[generated.ChannelPage](t, s.ask("", "", onChannel("ANNA", s.GetChannel)))
	if page.Channel.Handle != "Anna" || page.Bio != "Hi" || *page.Channel.AvatarUrl != "/media/avatars/a.png" || *page.BannerUrl != "/media/banners/b.png" || page.Links[0].Url != "https://example.com/@anna" {
		t.Errorf("page = %+v", page)
	}
	if page.Channel.IsLive || page.PlaybackUrl != nil || page.Channel.ThumbnailUrl != nil || page.Level != 1 || page.CreatedAt.IsZero() || page.Chat.FollowersOnlyMinutes != -1 {
		t.Errorf("page = %+v", page)
	}
	if page.Viewer != (generated.ChannelViewer{}) {
		t.Errorf("a guest is %+v", page.Viewer)
	}
	if owner := readAnswer[generated.ChannelPage](t, s.ask("Anna", "", onChannel("anna", s.GetChannel))); !owner.Viewer.IsOwner {
		t.Errorf("the owner is %+v", owner.Viewer)
	}
	expectAnswer(t, "unknown", s.ask("", "", onChannel("nobody", s.GetChannel)), http.StatusNotFound, "not_found")

	w := s.ask("", "", onChannel("anna", s.GetChannel))
	for _, secret := range []string{"djl_", "@example.com\"", "password", "null"} {
		if strings.Contains(w.Body.String(), secret) {
			t.Errorf("the page has %s in it: %s", secret, w.Body)
		}
	}
}

func TestPagesAreShared(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	s.pages = utils.NewRecentCache[string, *sharedPage](10, time.Hour, time.Now)
	page := func(username, handle string) generated.ChannelPage {
		t.Helper()
		return readAnswer[generated.ChannelPage](t, s.ask(username, "", onChannel(handle, s.GetChannel)))
	}
	page("", "anna")
	if _, err := s.ds.DB.Exec(`UPDATE accounts SET bio = 'New'`); err != nil {
		t.Fatal(err)
	}
	if got := page("", "ANNA"); got.Bio != "" {
		t.Error("the page was read again")
	}

	// What depends on the person never is shared.
	readAnswer[generated.ChannelViewer](t, s.ask("bob", "", onChannel("anna", s.FollowChannel)))
	if got := page("anna", "anna").Viewer; !got.IsOwner || got.IsFollowing {
		t.Errorf("anna is %+v", got)
	}
	if got := page("bob", "anna").Viewer; got.IsOwner || !got.IsFollowing {
		t.Errorf("bob is %+v", got)
	}
	if got := page("", "anna").Viewer; got != (generated.ChannelViewer{}) {
		t.Errorf("a guest is %+v", got)
	}

	// The owner sees a change at once.
	readAnswer[generated.CreatorChannel](t, s.ask("anna", `{"title": "Friday"}`, s.UpdateCreatorChannel))
	if got := page("", "anna"); got.Channel.Title != "Friday" || got.Bio != "New" || got.Channel.FollowerCount != 1 {
		t.Errorf("after a change of the details: %+v", got)
	}
	readAnswer[generated.ChatSettings](t, s.ask("anna", `{"rules": {"rules": "Be nice."}}`, onChannel("anna", s.UpdateChannelChatSettings)))
	if got := page("", "anna"); got.Chat.Rules != "Be nice." {
		t.Errorf("after a change of the rules: %+v", got.Chat)
	}
}

func TestListsAreLimited(t *testing.T) {
	s := newChannelSite(t)
	list := func(address string) *httptest.ResponseRecorder {
		return s.ask("", "", func(w http.ResponseWriter, r *http.Request) {
			r.RemoteAddr = address
			s.GetChannels(w, r, generated.GetChannelsParams{})
		})
	}
	allowed := 0
	for allowed < 1000 && list("203.0.113.9:1234").Code == http.StatusOK {
		allowed++
	}
	if allowed != 300 {
		t.Errorf("%d lists are allowed", allowed)
	}
	expectAnswer(t, "one more", list("203.0.113.9:1234"), http.StatusTooManyRequests, "too_many_attempts")
	expectAnswer(t, "somebody else", list("203.0.113.10:1234"), http.StatusOK, "")
}

func TestFollowing(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	expectAnswer(t, "a guest", s.ask("", "", onChannel("anna", s.FollowChannel)), http.StatusUnauthorized, "signed_out")
	expectAnswer(t, "oneself", s.ask("anna", "", onChannel("anna", s.FollowChannel)), http.StatusBadRequest, "own_channel")
	expectAnswer(t, "the server", s.ask("bob", "", onChannel("main", s.FollowChannel)), http.StatusNotFound, "not_found")
	if viewer := readAnswer[generated.ChannelViewer](t, s.ask("bob", "", onChannel("anna", s.FollowChannel))); !viewer.IsFollowing || viewer.FollowedAt == nil {
		t.Errorf("viewer = %+v", viewer)
	}
	list := readAnswer[generated.ChannelList](t, s.ask("bob", "", s.GetFollowedChannels))
	if list.Total != 1 || list.Channels[0].Handle != "anna" || list.Channels[0].FollowerCount != 1 {
		t.Errorf("list = %+v", list)
	}
	people := readAnswer[generated.ChannelPeople](t, s.ask("anna", "", func(w http.ResponseWriter, r *http.Request) {
		s.GetCreatorFollowers(w, r, generated.GetCreatorFollowersParams{})
	}))
	if people.Total != 1 || people.People[0].Username != "bob" || people.People[0].Level != 1 {
		t.Errorf("people = %+v", people)
	}
	if viewer := readAnswer[generated.ChannelViewer](t, s.ask("bob", "", onChannel("anna", s.UnfollowChannel))); viewer.IsFollowing {
		t.Errorf("viewer = %+v", viewer)
	}
}

func TestLevelPage(t *testing.T) {
	s := newChannelSite(t, "anna")
	details := readAnswer[generated.LevelDetails](t, s.ask("anna", "", s.GetLevel))
	if !details.Summary.CanClaim || details.Summary.NextReward != 60 || len(details.Today) != 5 || details.ClaimedDays == nil {
		t.Errorf("details = %+v", details)
	}
	claimed := readAnswer[generated.LevelDetails](t, s.ask("anna", "", s.ClaimDailyReward))
	if claimed.Summary.CanClaim || claimed.Summary.Xp != 60 || claimed.Summary.StreakDays != 1 || len(claimed.ClaimedDays) != 1 {
		t.Errorf("claimed = %+v", claimed)
	}
	expectAnswer(t, "again", s.ask("anna", "", s.ClaimDailyReward), http.StatusConflict, "already_claimed")
	expectAnswer(t, "a guest", s.ask("", "", s.GetLevel), http.StatusUnauthorized, "signed_out")
}

func TestModeration(t *testing.T) {
	s := newChannelSite(t, "anna", "mod", "bob")
	expectAnswer(t, "a new moderator", s.ask("anna", "", onPerson("anna", "mod", s.AddChannelModerator)), http.StatusNoContent, "")
	expectAnswer(t, "by a moderator", s.ask("mod", "", onPerson("anna", "bob", s.AddChannelModerator)), http.StatusForbidden, "forbidden")
	expectAnswer(t, "a ban", s.ask("mod", `{"minutes": 5, "reason": "loud"}`, onPerson("anna", "bob", s.BanFromChannel)), http.StatusNoContent, "")
	expectAnswer(t, "a ban of the owner", s.ask("mod", `{}`, onPerson("anna", "anna", s.BanFromChannel)), http.StatusForbidden, "forbidden")
	expectAnswer(t, "a ban by a viewer", s.ask("bob", `{}`, onPerson("anna", "mod", s.BanFromChannel)), http.StatusForbidden, "forbidden")
	expectAnswer(t, "a wrong ban", s.ask("mod", `{"minutes": 0}`, onPerson("anna", "bob", s.BanFromChannel)), http.StatusBadRequest, "invalid")
	expectAnswer(t, "in the server's own chat", s.ask("mod", `{}`, onPerson("main", "bob", s.BanFromChannel)), http.StatusNotFound, "not_found")

	bans := func(username string) *httptest.ResponseRecorder {
		return s.ask(username, "", func(w http.ResponseWriter, r *http.Request) {
			s.GetChannelBans(w, r, "anna", generated.GetChannelBansParams{})
		})
	}
	list := readAnswer[generated.ChannelPeople](t, bans("anna"))
	if list.Total != 1 || list.People[0].Username != "bob" || *list.People[0].Reason != "loud" || list.People[0].Until == nil {
		t.Errorf("bans = %+v", list)
	}
	expectAnswer(t, "bans for a viewer", bans("bob"), http.StatusForbidden, "forbidden")
	page := readAnswer[generated.ChannelPage](t, s.ask("bob", "", onChannel("anna", s.GetChannel)))
	if !page.Viewer.IsBanned || page.Viewer.BannedUntil == nil {
		t.Errorf("bob is %+v", page.Viewer)
	}
	expectAnswer(t, "the end of a ban", s.ask("mod", "", onPerson("anna", "bob", s.UnbanFromChannel)), http.StatusNoContent, "")

	moderators := readAnswer[generated.ChannelPeople](t, s.ask("mod", "", onChannel("anna", s.GetChannelModerators)))
	if moderators.Total != 1 || moderators.People[0].Username != "mod" {
		t.Errorf("moderators = %+v", moderators)
	}
	expectAnswer(t, "the end of a role", s.ask("anna", "", onPerson("anna", "mod", s.RemoveChannelModerator)), http.StatusNoContent, "")
	expectAnswer(t, "without the role", s.ask("mod", "", onChannel("anna", s.GetChannelModerators)), http.StatusForbidden, "forbidden")
}

func TestChatSettingsLeftOutGetTheirDefault(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	saved := readAnswer[generated.ChatSettings](t, s.ask("anna", `{"rules": {"slowModeSeconds": 10, "rules": "Be nice."}}`, onChannel("anna", s.UpdateChannelChatSettings)))
	want := generated.ChatRules{Protection: "medium", SlowModeSeconds: 10, FollowersOnlyMinutes: -1, AllowLinks: true, Rules: "Be nice."}
	if saved.Rules != want || saved.BlockedWords == nil {
		t.Errorf("saved %+v", saved)
	}
	expectAnswer(t, "a wrong value", s.ask("anna", `{"rules": {"slowModeSeconds": 601}}`, onChannel("anna", s.UpdateChannelChatSettings)), http.StatusBadRequest, "invalid")
	expectAnswer(t, "a viewer", s.ask("bob", "", onChannel("anna", s.GetChannelChatSettings)), http.StatusForbidden, "forbidden")
	if settings := readAnswer[generated.ChatSettings](t, s.ask("anna", "", onChannel("anna", s.GetChannelChatSettings))); settings.Rules != want {
		t.Errorf("read %+v", settings)
	}
	if page := readAnswer[generated.ChannelPage](t, s.ask("", "", onChannel("anna", s.GetChannel))); page.Chat != want {
		t.Errorf("visitors see %+v", page.Chat)
	}
}

func TestCreatorChannel(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	saved := readAnswer[generated.CreatorChannel](t, s.ask("anna", `{"title": " Friday ", "categorySlug": "music", "language": "de", "tags": ["House"], "mature": true, "searchEngines": true}`, s.UpdateCreatorChannel))
	if saved.Title != "Friday" || saved.CategorySlug != "music" || saved.Language != "de" || saved.Tags[0] != "House" || !saved.Mature || saved.SearchEngines == nil || !*saved.SearchEngines {
		t.Errorf("saved %+v", saved)
	}
	expectAnswer(t, "a wrong category", s.ask("anna", `{"categorySlug": "nothing"}`, s.UpdateCreatorChannel), http.StatusBadRequest, "invalid")

	key := readAnswer[generated.StreamKeyDetails](t, s.ask("anna", "", s.GetCreatorStreamKey))
	if key.ServerUrl != "rtmp://stream.example:1935/live" || !strings.HasPrefix(key.StreamKey, "djl_") {
		t.Errorf("server %s", key.ServerUrl)
	}
	reset := readAnswer[generated.StreamKeyDetails](t, s.ask("anna", "", s.ResetCreatorStreamKey))
	if reset.StreamKey == key.StreamKey || len(reset.StreamKey) != 36 {
		t.Error("the stream key did not change")
	}
	settings := s.ConfigRepository.GetPlatformSettings()
	settings.StreamServerURL = "rtmp://ingest.example/live"
	settings.SMTP.Host, settings.SMTP.From = "smtp.example", "a@example.com"
	if err := s.ConfigRepository.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	expectAnswer(t, "before the email address is proven", s.ask("anna", "", s.GetCreatorStreamKey), http.StatusForbidden, "email_unverified")
	expectAnswer(t, "following before that", s.ask("bob", "", onChannel("anna", s.FollowChannel)), http.StatusForbidden, "email_unverified")
	readAnswer[generated.ChannelViewer](t, s.ask("bob", "", onChannel("anna", s.UnfollowChannel)))
	if _, err := s.ds.DB.Exec(`UPDATE accounts SET email_verified_at = CURRENT_TIMESTAMP`); err != nil {
		t.Fatal(err)
	}
	if key := readAnswer[generated.StreamKeyDetails](t, s.ask("anna", "", s.GetCreatorStreamKey)); key.ServerUrl != "rtmp://ingest.example/live" || key.StreamKey != reset.StreamKey {
		t.Errorf("server %s", key.ServerUrl)
	}
}

func TestDiscovery(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	list := func(params generated.GetChannelsParams) *httptest.ResponseRecorder {
		return s.ask("", "", func(w http.ResponseWriter, r *http.Request) { s.GetChannels(w, r, params) })
	}
	if live := readAnswer[generated.ChannelList](t, list(generated.GetChannelsParams{})); live.Total != 0 || live.Channels == nil {
		t.Errorf("live = %+v", live)
	}
	all, wrong, tooMany, one := generated.GetChannelsParamsStateAll, generated.GetChannelsParamsSort("size"), 1000, 1
	if everybody := readAnswer[generated.ChannelList](t, list(generated.GetChannelsParams{State: &all, Limit: &tooMany})); everybody.Total != 2 {
		t.Errorf("everybody = %+v", everybody)
	}
	if page := readAnswer[generated.ChannelList](t, list(generated.GetChannelsParams{State: &all, Limit: &one, Offset: &one})); page.Total != 2 || len(page.Channels) != 1 {
		t.Errorf("page = %+v", page)
	}
	expectAnswer(t, "a wrong order", list(generated.GetChannelsParams{Sort: &wrong}), http.StatusBadRequest, "invalid")

	search := func(text string) *httptest.ResponseRecorder {
		return s.ask("", "", func(w http.ResponseWriter, r *http.Request) {
			r.RemoteAddr = "203.0.113.9:1234"
			s.SearchPlatform(w, r, generated.SearchPlatformParams{Q: text})
		})
	}
	if found := readAnswer[generated.PlatformSearchResults](t, search("AN")); len(found.Channels) != 1 || found.Categories == nil {
		t.Errorf("found %+v", found)
	}
	for range 40 {
		if w := search("an"); w.Code != http.StatusOK {
			expectAnswer(t, "many searches", w, http.StatusTooManyRequests, "too_many_attempts")
			return
		}
	}
	t.Error("searches are not limited")
}

func TestPlatformInfo(t *testing.T) {
	s := newChannelSite(t)
	if info := readAnswer[generated.PlatformInfo](t, s.ask("", "", s.GetPlatformInfo)); info.Name != "DJL Stream" {
		t.Errorf("a new site is called %q", info.Name)
	}
	if main := readAnswer[generated.ChannelPage](t, s.ask("", "", onChannel("main", s.GetChannel))); main.Channel.Name != "DJL Stream" {
		t.Errorf("a new server is called %q", main.Channel.Name)
	}
	if err := s.ConfigRepository.SetServerName("Night Radio"); err != nil {
		t.Fatal(err)
	}
	if info := readAnswer[generated.PlatformInfo](t, s.ask("", "", s.GetPlatformInfo)); info != (generated.PlatformInfo{Name: "Night Radio", SignupsOpen: true}) {
		t.Errorf("info = %+v", info)
	}
	if categories := readAnswer[[]generated.Category](t, s.ask("", "", s.GetCategories)); len(categories) != 16 || categories[0].Slug != "just-chatting" {
		t.Errorf("categories = %+v", categories)
	}
}

func TestOwnChannel(t *testing.T) {
	s := newChannelSite(t)
	page := readAnswer[generated.ChannelPage](t, s.ask("", "", onChannel("Main", s.GetChannel)))
	if page.Channel.Id != "" || page.Channel.Handle != "main" || *page.Channel.AvatarUrl != "/logo" || page.Channel.IsLive || page.PlaybackUrl != nil {
		t.Errorf("page = %+v", page)
	}
	if s.listedOwnChannel() != nil {
		t.Error("it is listed while it is not live")
	}

	started := time.Now().Add(-time.Hour)
	status := models.Status{Online: true, ViewerCount: 7, LastConnectTime: &utils.NullTime{Time: started, Valid: true}}
	listing := ownListing(status, models.Channel{Handle: "main"}, false)
	card := s.toCard(listing)
	if !card.IsLive || card.Viewers != 7 || !card.StartedAt.Equal(started) || *card.ThumbnailUrl != "/thumbnail.jpg" {
		t.Errorf("card = %+v", card)
	}
	if hidden := ownListing(status, models.Channel{}, true); hidden.Live.Viewers != 0 {
		t.Error("the number of viewers is not hidden")
	}
	if playbackURL("") != "/hls/stream.m3u8" || playbackURL("x") != "/hls/channels/x/stream.m3u8" || thumbnailURL("x") != "/media/channels/x/thumbnail.jpg" {
		t.Error("the addresses of the video are wrong")
	}
}

// openReports returns the first page of what the operator has to handle.
func (s *channelSite) openReports() []generated.ChannelReport {
	s.t.Helper()
	list := readAnswer[generated.ChannelReportList](s.t, s.ask("", "", func(w http.ResponseWriter, r *http.Request) {
		s.GetPlatformReports(w, r, generated.GetPlatformReportsParams{})
	}))
	if list.Total < len(list.Reports) {
		s.t.Errorf("%d of %d reports", len(list.Reports), list.Total)
	}
	return list.Reports
}

func TestReportsForTheOperator(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	expectAnswer(t, "a wrong reason", s.ask("bob", `{"reason": "boring"}`, onChannel("anna", s.ReportChannel)), http.StatusBadRequest, "invalid")
	expectAnswer(t, "nobody", s.ask("bob", `{"reason": "spam"}`, onChannel("nobody", s.ReportChannel)), http.StatusNotFound, "not_found")
	expectAnswer(t, "a guest", s.ask("", `{"reason": "spam"}`, onChannel("main", s.ReportChannel)), http.StatusUnauthorized, "signed_out")
	expectAnswer(t, "oneself", s.ask("anna", `{"reason": "spam"}`, onChannel("anna", s.ReportChannel)), http.StatusForbidden, "forbidden")
	for range 2 {
		expectAnswer(t, "a report", s.ask("bob", `{"reason": "spam", "details": "Ads"}`, onChannel("anna", s.ReportChannel)), http.StatusNoContent, "")
	}
	reports := s.openReports()
	if len(reports) != 1 || reports[0].Channel != "anna" || reports[0].Reporter != "bob" || reports[0].Details != "Ads" {
		t.Fatalf("reports = %+v", reports)
	}
	expectAnswer(t, "handled", s.ask("", "", onChannel(reports[0].Id, s.ResolvePlatformReport)), http.StatusNoContent, "")
	expectAnswer(t, "unknown", s.ask("", "", onChannel("nothing", s.ResolvePlatformReport)), http.StatusNotFound, "not_found")
	if left := s.openReports(); len(left) != 0 {
		t.Errorf("left = %+v", left)
	}

	if category := readAnswer[generated.Category](t, s.ask("", `{"name": "Chess"}`, onChannel("chess", s.SavePlatformCategory))); category.Slug != "chess" || category.Name != "Chess" {
		t.Errorf("category = %+v", category)
	}
	expectAnswer(t, "a wrong address", s.ask("", `{"name": "Chess"}`, onChannel("Chess!", s.SavePlatformCategory)), http.StatusBadRequest, "invalid")
	expectAnswer(t, "deleting", s.ask("", "", onChannel("chess", s.DeletePlatformCategory)), http.StatusNoContent, "")
	expectAnswer(t, "deleting again", s.ask("", "", onChannel("chess", s.DeletePlatformCategory)), http.StatusNotFound, "not_found")
}

// The server's own channel has no account that could be suspended.
func TestReportsAboutTheServersOwnChannel(t *testing.T) {
	s := newChannelSite(t, "bob")
	for range 2 {
		expectAnswer(t, "a report", s.ask("bob", `{"reason": "minors", "details": "Look"}`, onChannel("Main", s.ReportChannel)), http.StatusNoContent, "")
	}
	reports := s.openReports()
	if len(reports) != 1 || reports[0].Channel != "main" || reports[0].AccountId != "" || reports[0].Username != "" || !reports[0].Urgent || reports[0].Message != nil {
		t.Fatalf("reports = %+v", reports)
	}
	expectAnswer(t, "handled", s.ask("", `{"note": "Stopped it"}`, onChannel(reports[0].Id, s.ResolvePlatformReport)), http.StatusNoContent, "")
	if did := s.did(); did != "report_resolved main Stopped it" {
		t.Errorf("the operator did %q", did)
	}
	if export := readAnswer[generated.AccountExport](t, s.ask("bob", "", s.ExportAccount)); len(export.Reports) != 1 || export.Reports[0].Channel != "main" {
		t.Errorf("the export has %+v", export.Reports)
	}
}

func TestReportsAboutMessages(t *testing.T) {
	s, olga, paul := newChatSite(t)
	s.write(olga.ID, "m1", paul)
	s.write(olga.ID, "m2", paul)
	report := func(who, where, body string) *httptest.ResponseRecorder {
		return s.ask(who, body, onChannel(where, s.ReportChannel))
	}
	const spam = `{"reason": "spam", "messageId": "m1"}`
	expectAnswer(t, "a guest", report("", "olga", spam), http.StatusUnauthorized, "signed_out")
	expectAnswer(t, "one's own message", report("paul", "olga", spam), http.StatusForbidden, "forbidden")
	expectAnswer(t, "a message of another channel", report("vic", "paul", spam), http.StatusNotFound, "message_gone")
	expectAnswer(t, "no message", report("vic", "olga", `{"reason": "spam", "messageId": ""}`), http.StatusNotFound, "message_gone")
	expectAnswer(t, "a wrong reason", report("vic", "olga", `{"reason": "boring", "messageId": "m1"}`), http.StatusBadRequest, "invalid")
	for range 2 {
		expectAnswer(t, "a report", report("vic", "olga", spam), http.StatusNoContent, "")
	}
	// The owner can report who writes there, and an open report about a message says
	// nothing about the channel.
	expectAnswer(t, "of the owner", report("olga", "olga", spam), http.StatusNoContent, "")
	expectAnswer(t, "about the channel", report("vic", "olga", `{"reason": "hate"}`), http.StatusNoContent, "")
	// Hiding a message keeps nothing from the operator.
	expectAnswer(t, "hiding", s.ask("mia", `{"ids": ["m2"], "visible": false}`, onChannel("olga", s.HideChannelMessages)), http.StatusNoContent, "")
	expectAnswer(t, "a hidden message", report("vic", "olga", `{"reason": "minors", "messageId": "m2", "details": "Look"}`), http.StatusNoContent, "")

	if _, err := s.ds.DB.Exec("DELETE FROM messages"); err != nil {
		t.Fatal(err)
	}
	expectAnswer(t, "a message that is gone", report("mia", "olga", spam), http.StatusNotFound, "message_gone")
	// The clock of Windows stands still for a moment, and then the order is any.
	if _, err := s.ds.DB.Exec("UPDATE channel_reports SET created_at = datetime('2026-12-29', '+' || rowid || ' seconds')"); err != nil {
		t.Fatal(err)
	}
	reports := s.openReports()
	if len(reports) != 4 {
		t.Fatalf("reports = %+v", reports)
	}
	first, second, last := reports[0], reports[1], reports[3]
	if !first.Urgent || first.Message == nil || !first.Message.Hidden || first.Message.Html != "<p>m2</p>" {
		t.Errorf("the first is %+v", first)
	}
	if second.Channel != "olga" || second.Username != "paul" || second.AccountId != paul.AccountID || second.Reporter != "vic" || second.Message == nil || second.Message.Html != "<p>m1</p>" || second.Message.SentAt == nil || second.Message.Hidden {
		t.Errorf("the second is %+v, %+v", second, second.Message)
	}
	if last.Message != nil || last.Username != "olga" || last.AccountId != olga.AccountID {
		t.Errorf("the last is %+v", last)
	}

	export := readAnswer[generated.AccountExport](t, s.ask("vic", "", s.ExportAccount))
	if len(export.Reports) != 3 {
		t.Fatalf("the export has %+v", export.Reports)
	}
	if message := export.Reports[0].Message; message == nil || *message.Author != "paul" || *message.Html != "<p>m1</p>" || message.SentAt == nil || export.Reports[0].Channel != "olga" {
		t.Errorf("the export has %+v", export.Reports[0])
	}
	// Vic may never have seen this one.
	if message := export.Reports[2].Message; message == nil || *message != (generated.ExportedReportedMessage{Hidden: true}) {
		t.Errorf("the export has %+v", message)
	}

	expectAnswer(t, "handled", s.ask("", "", onChannel(second.Id, s.ResolvePlatformReport)), http.StatusNoContent, "")
	if did := s.did(); did != "report_resolved paul" {
		t.Errorf("the operator did %q", did)
	}
	// It is about paul, so it outlives the channel.
	if err := s.Accounts.Remove(s.accountOf("olga")); err != nil {
		t.Fatal(err)
	}
	left := s.openReports()
	if len(left) != 2 || left[0].Channel != "" || left[0].Username != "paul" || left[1].Reporter != "" {
		t.Errorf("left = %+v", left)
	}
	if err := s.Accounts.Remove(s.accountOf("paul")); err != nil {
		t.Fatal(err)
	}
	if left := s.openReports(); len(left) != 0 {
		t.Errorf("left = %+v", left)
	}
}

// Somebody writes something terrible and deletes the account before anybody can
// report it.
func TestReportOfAMessageWhoseAuthorIsGone(t *testing.T) {
	s, olga, paul := newChatSite(t)
	s.write(olga.ID, "m1", paul)
	s.write(models.MainChannelID, "m2", &models.Channel{OwnerUserID: "a guest"})
	if err := s.Accounts.Remove(s.accountOf("paul")); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		expectAnswer(t, "a report", s.ask("vic", `{"reason": "minors", "messageId": "m1"}`, onChannel("olga", s.ReportChannel)), http.StatusNoContent, "")
	}
	expectAnswer(t, "a guest never had an account", s.ask("vic", `{"reason": "minors", "messageId": "m2"}`, onChannel("main", s.ReportChannel)), http.StatusNotFound, "message_gone")

	reports := s.openReports()
	if len(reports) != 1 || reports[0].AccountId != "" || reports[0].Username != "" || reports[0].Channel != "olga" || reports[0].Message == nil || reports[0].Message.Html != "<p>m1</p>" || !reports[0].Urgent {
		t.Fatalf("reports = %+v", reports)
	}
	export := readAnswer[generated.AccountExport](t, s.ask("vic", "", s.ExportAccount))
	if len(export.Reports) != 1 || export.Reports[0].Channel != "olga" || export.Reports[0].Message.Author != nil || *export.Reports[0].Message.Html != "<p>m1</p>" {
		t.Errorf("the export has %+v", export.Reports)
	}
	expectAnswer(t, "handled", s.ask("", `{"note": "Told the police"}`, onChannel(reports[0].Id, s.ResolvePlatformReport)), http.StatusNoContent, "")
	if did := s.did(); did != "report_resolved  Told the police" {
		t.Errorf("the operator did %q", did)
	}
	// Nothing of it is about olga, and nothing was kept of paul.
	if err := s.Accounts.Remove(s.accountOf("olga")); err != nil {
		t.Fatal(err)
	}
	if records := s.records(); len(records) != 0 {
		t.Errorf("records = %+v", records)
	}
}

func TestCreatorStats(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	stats := func(days int) *httptest.ResponseRecorder {
		return s.ask("anna", "", func(w http.ResponseWriter, r *http.Request) {
			s.GetCreatorStats(w, r, generated.GetCreatorStatsParams{Days: &days})
		})
	}
	readAnswer[generated.ChannelViewer](t, s.ask("bob", "", onChannel("anna", s.FollowChannel)))
	for _, days := range []int{7, 30, 90} {
		answer := readAnswer[generated.CreatorStats](t, stats(days))
		today := time.Now().UTC().Format(time.DateOnly)
		if len(answer.Followers) != days || len(answer.Viewers) != days || answer.Followers[days-1] != (generated.DayCount{Day: today, Count: 1}) || answer.NewFollowers != 1 || answer.FollowerCount != 1 || answer.Broadcasts == nil {
			t.Errorf("%d days: %+v", days, answer)
		}
	}
	expectAnswer(t, "other days", stats(8), http.StatusBadRequest, "invalid")
}

func TestStatsSplitStreamsAtMidnight(t *testing.T) {
	at := func(text string) time.Time {
		moment, err := time.Parse("2006-01-02 15:04", text)
		if err != nil {
			t.Fatal(err)
		}
		return moment
	}
	end := func(text string) *time.Time {
		moment := at(text)
		return &moment
	}
	stats := newChannelStats(at("2026-03-10 12:00").In(time.FixedZone("far", 14*3600)), 7)
	answer := stats.summarize([]models.Broadcast{
		{ID: "on", StartedAt: at("2026-03-10 11:00"), AverageViewers: 4, PeakViewers: 9},
		{ID: "night", StartedAt: at("2026-03-08 23:00"), EndedAt: end("2026-03-09 03:00"), AverageViewers: 20, PeakViewers: 30},
		{ID: "evening", StartedAt: at("2026-03-08 20:00"), EndedAt: end("2026-03-08 23:00"), AverageViewers: 10, PeakViewers: 12},
		{ID: "edge", StartedAt: at("2026-03-03 23:00"), EndedAt: end("2026-03-04 01:00"), AverageViewers: 8, PeakViewers: 50},
		{ID: "before", StartedAt: at("2026-03-03 01:00"), EndedAt: end("2026-03-03 02:00"), AverageViewers: 99, PeakViewers: 99},
	}, map[string]int{"2026-03-04": 2, "2026-03-10": 1})

	// The 8th had three hours with 10 and one with 20.
	if got := fmt.Sprint(answer.Viewers); got != "[{8 2026-03-04} {0 2026-03-05} {0 2026-03-06} {0 2026-03-07} {13 2026-03-08} {20 2026-03-09} {4 2026-03-10}]" {
		t.Errorf("viewers = %s", got)
	}
	if got := fmt.Sprint(answer.Followers[0], answer.Followers[6]); got != "{2 2026-03-04} {1 2026-03-10}" || answer.NewFollowers != 3 {
		t.Errorf("followers = %s, %d", got, answer.NewFollowers)
	}
	// 1 + 4 + 3 + 1 hours, with 4 + 80 + 30 + 8 viewer hours.
	if answer.MinutesLive != 540 || answer.AverageViewers != 14 || answer.PeakViewers != 50 || len(answer.Broadcasts) != 4 {
		t.Errorf("answer = %+v", answer)
	}
}
