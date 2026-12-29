package channels

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/levelrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/levels"
	"github.com/Anthonysu798/djl-stream/services/mailer"
)

// fakeLive is a set of live channels.
type fakeLive struct {
	channels []models.LiveChannel
	ended    []string
}

func (f *fakeLive) Live() []models.LiveChannel { return slices.Clone(f.channels) }

func (f *fakeLive) LiveChannel(id string) (models.LiveChannel, bool) {
	for _, channel := range f.channels {
		if channel.ChannelID == id {
			return channel, true
		}
	}
	return models.LiveChannel{}, false
}

func (f *fakeLive) End(id string) bool {
	f.ended = append(f.ended, id)
	return true
}

type testChannels struct {
	*Service
	t     *testing.T
	ds    *datastore.Datastore
	live  *fakeLive
	clock time.Time
}

func newTestChannels(t *testing.T, usernames ...string) *testChannels {
	t.Helper()
	dir := t.TempDir()
	ds, err := datastore.SetupPersistence(filepath.Join(dir, "test.db"), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ds.DB.Close() })
	config := configrepository.New(ds)
	s := &testChannels{
		Service: New(Deps{
			Repository:       channelrepository.New(ds),
			Accounts:         accounts.New(accounts.Deps{Repository: accountrepository.New(ds), ConfigRepository: config, Mailer: mailer.New(mailer.Deps{ConfigRepository: config})}),
			Levels:           levels.New(levels.Deps{Repository: levelrepository.New(ds)}),
			ConfigRepository: config,
		}),
		t:     t,
		ds:    ds,
		live:  &fakeLive{},
		clock: time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC),
	}
	s.now = func() time.Time { return s.clock }
	s.SetLive(s.live)
	for _, username := range usernames {
		s.addAccount(username)
	}
	return s
}

// addAccount adds what signing up does. The ids follow from the username: its
// key for the account, "u-" for the chat user and "c-" for the channel.
func (s *testChannels) addAccount(username string) {
	s.t.Helper()
	key := strings.ToLower(username)
	s.exec(`INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash, created_at) VALUES (?, ?, ?, ?, ?, ?, '', ?)`,
		key, "u-"+key, username, key, key+"@example.com", key+"@example.com", s.clock)
	s.exec(`INSERT INTO channels (id, account_id, stream_key, stream_key_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		"c-"+key, key, "djl_"+key, models.HashChannelStreamKey("djl_"+key), s.clock)
	s.exec(`INSERT INTO account_levels (account_id) VALUES (?)`, key)
}

// addMany adds accounts from n0000 on. Each was live a minute before the one
// ahead of it.
func (s *testChannels) addMany(count int) {
	s.t.Helper()
	tx, err := s.ds.DB.Begin()
	if err != nil {
		s.t.Fatal(err)
	}
	defer tx.Rollback() //nolint:errcheck
	for i := range count {
		name := fmt.Sprintf("n%04d", i)
		if _, err := tx.Exec(`INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash) VALUES (?1, ?1, ?1, ?1, ?1, ?1, '')`, name); err != nil {
			s.t.Fatal(err)
		}
		if _, err := tx.Exec(`INSERT INTO channels (id, account_id, stream_key, stream_key_hash, last_live_at, created_at) VALUES (?1, ?2, ?2, ?2, ?3, ?3)`,
			"c-"+name, name, s.clock.Add(-time.Duration(i+10)*time.Minute)); err != nil {
			s.t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		s.t.Fatal(err)
	}
}

func (s *testChannels) exec(query string, args ...any) {
	s.t.Helper()
	if _, err := s.ds.DB.Exec(query, args...); err != nil {
		s.t.Fatal(err)
	}
}

func (s *testChannels) channel(handle string) *models.Channel {
	s.t.Helper()
	channel, err := s.ChannelByHandle(handle)
	if err != nil {
		s.t.Fatalf("channel %s: %v", handle, err)
	}
	return channel
}

func (s *testChannels) goLive(username string, viewers int, minutesAgo int) {
	s.live.channels = append(s.live.channels, models.LiveChannel{
		ChannelID:   "c-" + strings.ToLower(username),
		BroadcastID: "live-" + username,
		StartedAt:   s.clock.Add(-time.Duration(minutesAgo) * time.Minute),
		Viewers:     viewers,
	})
	s.directory.forget()
}

func (s *testChannels) setDetails(username string, details Details) {
	s.t.Helper()
	if _, err := s.SetDetails("c-"+strings.ToLower(username), details); err != nil {
		s.t.Fatal(err)
	}
}

func handles(listings []Listing) string {
	names := make([]string, 0, len(listings))
	for _, listing := range listings {
		names = append(names, listing.Channel.Handle)
	}
	return strings.Join(names, " ")
}

func (s *testChannels) expectList(query Query, own *Listing, want string, wantTotal int) {
	s.t.Helper()
	if query.Limit == 0 {
		query.Limit = 24
	}
	listings, total, err := s.List(query, own)
	if err != nil {
		s.t.Fatal(err)
	}
	if got := handles(listings); got != want || total != wantTotal {
		s.t.Errorf("%+v lists %q of %d, want %q of %d", query, got, total, want, wantTotal)
	}
}

func expectInvalid(t *testing.T, err error, field string) {
	t.Helper()
	var invalid *InvalidError
	if !errors.As(err, &invalid) || invalid.Field != field {
		t.Errorf("error = %v, want %s to be refused", err, field)
	}
}

func expectError(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("%s: %v, want %v", what, err, want)
	}
}

func atOnce(times int, run func(i int)) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range times {
		wg.Go(func() {
			<-start
			run(i)
		})
	}
	close(start)
	wg.Wait()
}

func TestLookups(t *testing.T) {
	s := newTestChannels(t, "Anna", "bob")
	s.exec(`UPDATE accounts SET avatar = 'a.png' WHERE id = 'anna'`)
	for name, find := range map[string]func() (*models.Channel, error){
		"handle":  func() (*models.Channel, error) { return s.ChannelByHandle("aNNa") },
		"id":      func() (*models.Channel, error) { return s.ChannelByID("c-anna") },
		"account": func() (*models.Channel, error) { return s.ChannelByAccountID("anna") },
		"key":     func() (*models.Channel, error) { return s.ChannelByStreamKey("djl_anna") },
	} {
		channel, err := find()
		if err != nil {
			t.Errorf("by %s: %v", name, err)
			continue
		}
		if channel.ID != "c-anna" || channel.AccountID != "anna" || channel.OwnerUserID != "u-anna" || channel.Handle != "Anna" || channel.Avatar != "a.png" || !channel.EmailVerified || channel.Suspended {
			t.Errorf("by %s: %+v", name, channel)
		}
	}
	for name, find := range map[string]func() (*models.Channel, error){
		"handle":  func() (*models.Channel, error) { return s.ChannelByHandle("an") },
		"main":    func() (*models.Channel, error) { return s.ChannelByHandle(models.MainChannelHandle) },
		"no id":   func() (*models.Channel, error) { return s.ChannelByID("") },
		"account": func() (*models.Channel, error) { return s.ChannelByAccountID("Anna") },
		"key":     func() (*models.Channel, error) { return s.ChannelByStreamKey("DJL_anna") },
		"no key":  func() (*models.Channel, error) { return s.ChannelByStreamKey("") },
	} {
		_, err := find()
		expectError(t, name, err, models.ErrChannelNotFound)
	}
}

func TestSuspendedChannelsAreGoneForVisitors(t *testing.T) {
	s := newTestChannels(t, "anna", "bob")
	s.setDetails("anna", Details{Tags: []string{"techno"}})
	s.exec(`UPDATE accounts SET suspended_at = ? WHERE id = 'anna'`, s.clock)
	s.goLive("anna", 5, 1)

	_, err := s.ChannelByHandle("anna")
	expectError(t, "the page", err, models.ErrChannelNotFound)
	_, err = s.ChatRoom("c-anna")
	expectError(t, "the chat", err, models.ErrChannelNotFound)
	if channel, err := s.ChannelByStreamKey("djl_anna"); err != nil || !channel.Suspended {
		t.Errorf("the stream has to know why it is refused: %+v, %v", channel, err)
	}
	s.expectList(Query{}, nil, "", 0)
	s.expectList(Query{All: true}, nil, "bob", 1)
	for _, text := range []string{"anna", "techno"} {
		if found, _, err := s.Search(text, nil); err != nil || len(found) != 0 {
			t.Errorf("searching %s finds %s, %v", text, handles(found), err)
		}
	}
	if streaming, watching, err := s.Totals(nil); streaming != 0 || watching != 0 || err != nil {
		t.Errorf("totals = %d, %d, %v", streaming, watching, err)
	}
	s.exec(`INSERT INTO channel_follows (account_id, channel_id, created_at) VALUES ('bob', 'c-anna', ?)`, s.clock)
	if followed, total, err := s.Followed("bob"); len(followed) != 0 || total != 0 || err != nil {
		t.Errorf("bob follows %s, %d, %v", handles(followed), total, err)
	}
}

func TestEmailVerification(t *testing.T) {
	s := newTestChannels(t, "anna", "bob")
	s.exec(`UPDATE accounts SET email_verified_at = ? WHERE id = 'bob'`, s.clock)
	settings := s.configRepository.GetPlatformSettings()
	settings.SMTP.Host, settings.SMTP.From = "smtp.example.com", "a@example.com"
	if err := s.configRepository.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	if !s.accounts.EmailRequired() {
		t.Skip("the mailer is not ready")
	}
	for username, verified := range map[string]bool{"anna": false, "bob": true} {
		if channel := s.channel(username); channel.EmailVerified != verified {
			t.Errorf("%s: EmailVerified = %v", username, channel.EmailVerified)
		}
		if member, err := s.ChatMember("c-anna", "u-"+username); err != nil || member.MayChat != verified {
			t.Errorf("%s: %+v, %v", username, member, err)
		}
	}
}

func TestDetails(t *testing.T) {
	s := newTestChannels(t, "anna")
	channel, err := s.SetDetails("c-anna", Details{
		Title: "  Friday\n night \x07 ", CategorySlug: "dj-sets", Language: "pt_br", Mature: true,
		Tags: []string{" House ", "house", "Drum & Bass"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if channel.Title != "Friday night" || channel.Category.Name != "DJ Sets" || channel.Language != "pt-BR" || !channel.Mature || fmt.Sprint(channel.Tags) != "[House Drum & Bass]" {
		t.Errorf("saved %+v", channel)
	}
	if again := s.channel("anna"); fmt.Sprint(again.Tags) != fmt.Sprint(channel.Tags) || again.Category.Slug != "dj-sets" {
		t.Errorf("read %+v", again)
	}

	for field, details := range map[string]Details{
		"title":        {Title: strings.Repeat("ä", 141)},
		"categorySlug": {CategorySlug: "nothing"},
		"language":     {Language: "klingon!"},
		"tags":         {Tags: []string{"1", "2", "3", "4", "5", "6"}},
	} {
		_, err := s.SetDetails("c-anna", details)
		expectInvalid(t, err, field)
	}
	for _, tag := range []string{"", " ", "\u200b", strings.Repeat("x", 26)} {
		_, err := s.SetDetails("c-anna", Details{Tags: []string{tag}})
		expectInvalid(t, err, "tags")
	}

	channel, err = s.SetDetails("c-anna", Details{Title: strings.Repeat("ä", 140), Tags: []string{strings.Repeat("ö", 25)}})
	if err != nil || channel.Category != nil || channel.Language != "" || channel.Mature {
		t.Errorf("empty details: %+v, %v", channel, err)
	}
	_, err = s.SetDetails("c-gone", Details{})
	expectError(t, "no channel", err, models.ErrChannelNotFound)
}

func TestSearchEnginesStayAsChosen(t *testing.T) {
	s := newTestChannels(t, "anna")
	if s.channel("anna").SearchEngines {
		t.Error("search engines may show a new channel")
	}
	yes, no := true, false
	for _, step := range []struct {
		choice *bool
		want   bool
	}{{nil, false}, {&yes, true}, {nil, true}, {&no, false}} {
		channel, err := s.SetDetails("c-anna", Details{Title: "Night", SearchEngines: step.choice})
		if err != nil || channel.SearchEngines != step.want {
			t.Errorf("SearchEngines = %+v, %v, want %t", channel, err, step.want)
		}
	}
}

func TestStreamKeys(t *testing.T) {
	s := newTestChannels(t, "anna", "bob")
	old, err := s.StreamKey("c-anna")
	if err != nil || old != "djl_anna" {
		t.Fatalf("StreamKey = %q, %v", old, err)
	}
	seen := map[string]bool{old: true}
	for range 5 {
		key, err := s.ResetStreamKey("c-anna")
		if err != nil {
			t.Fatal(err)
		}
		if len(key) != 36 || !strings.HasPrefix(key, "djl_") || seen[key] {
			t.Errorf("key %q", key)
		}
		if channel, err := s.ChannelByStreamKey(key); err != nil || channel.Handle != "anna" {
			t.Errorf("the new key: %+v, %v", channel, err)
		}
		for before := range seen {
			_, err := s.ChannelByStreamKey(before)
			expectError(t, "an old key", err, models.ErrChannelNotFound)
		}
		seen[key] = true
	}
	_, err = s.ResetStreamKey("c-anna")
	expectError(t, "a sixth reset", err, ErrTooMany)
	if _, err := s.ResetStreamKey("c-bob"); err != nil {
		t.Errorf("somebody else: %v", err)
	}
	if strings.Join(s.live.ended, " ") != "c-anna c-anna c-anna c-anna c-anna c-bob" {
		t.Errorf("ended the streams of %v", s.live.ended)
	}
}

func TestChatSettings(t *testing.T) {
	s := newTestChannels(t, "anna", "mod", "viewer")
	if got := s.channel("anna").Chat; fmt.Sprint(got) != fmt.Sprint(models.DefaultChatSettings()) {
		t.Errorf("a new channel has %+v", got)
	}
	s.exec(`UPDATE channels SET chat_settings = '{"slowModeSeconds": 5}' WHERE id = 'c-anna'`)
	room, err := s.ChatRoom("c-anna")
	if err != nil {
		t.Fatal(err)
	}
	if want := (models.ChatSettings{Protection: "medium", SlowModeSeconds: 5, FollowersOnlyMinutes: -1, AllowLinks: true}); fmt.Sprint(room.Settings) != fmt.Sprint(want) {
		t.Errorf("missing fields are read as %+v", room.Settings)
	}
	if room.Handle != "anna" || room.OwnerUserID != "u-anna" || room.ChannelID != "c-anna" {
		t.Errorf("room = %+v", room)
	}

	if _, err := s.AddModerator("c-anna", "anna", "mod"); err != nil {
		t.Fatal(err)
	}
	wanted := models.ChatSettings{
		Protection: "high", SlowModeSeconds: 600, FollowersOnlyMinutes: 129600, MinAccountAgeMinutes: 525600, MinLevel: 100,
		BlockedWords: []string{" Spam ", "spam", "bad  word"}, Rules: "Be nice.\r\nNo\x00 spam.",
	}
	saved, err := s.SetChatSettings("c-anna", "mod", wanted)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%q", saved.BlockedWords) != `["Spam" "bad word"]` || saved.Rules != "Be nice.\nNo spam." {
		t.Errorf("saved %+v", saved)
	}
	if read, err := s.ChatSettings(s.channel("anna"), "mod"); err != nil || fmt.Sprint(read) != fmt.Sprint(saved) {
		t.Errorf("read %+v, %v", read, err)
	}

	_, err = s.ChatSettings(s.channel("anna"), "viewer")
	expectError(t, "a viewer reads", err, ErrNotAllowed)
	_, err = s.SetChatSettings("c-anna", "viewer", wanted)
	expectError(t, "a viewer writes", err, ErrNotAllowed)

	for field, change := range map[string]func(*models.ChatSettings){
		"protection":           func(c *models.ChatSettings) { c.Protection = "max" },
		"slowModeSeconds":      func(c *models.ChatSettings) { c.SlowModeSeconds = 601 },
		"followersOnlyMinutes": func(c *models.ChatSettings) { c.FollowersOnlyMinutes = -2 },
		"minAccountAgeMinutes": func(c *models.ChatSettings) { c.MinAccountAgeMinutes = 525601 },
		"minLevel":             func(c *models.ChatSettings) { c.MinLevel = -1 },
		"rules":                func(c *models.ChatSettings) { c.Rules = strings.Repeat("x", 501) },
		"blockedWords":         func(c *models.ChatSettings) { c.BlockedWords = make([]string, 501) },
	} {
		settings := models.DefaultChatSettings()
		change(&settings)
		_, err := s.SetChatSettings("c-anna", "anna", settings)
		expectInvalid(t, err, field)
	}
	settings := models.DefaultChatSettings()
	settings.BlockedWords = []string{strings.Repeat("x", 51)}
	_, err = s.SetChatSettings("c-anna", "anna", settings)
	expectInvalid(t, err, "blockedWords")
}

func TestFollows(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo")
	anna := s.channel("anna")
	expectError(t, "oneself", s.Follow("anna", anna), ErrOwnChannel)
	for range 2 {
		if err := s.Follow("bob", anna); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Follow("cleo", anna); err != nil {
		t.Fatal(err)
	}
	listing, err := s.Describe(anna)
	if err != nil || listing.Followers != 2 {
		t.Errorf("%d followers, %v", listing.Followers, err)
	}
	relation, err := s.Relation("c-anna", "bob")
	if err != nil || relation.FollowedAt == nil || !relation.FollowedAt.Equal(s.clock) {
		t.Errorf("relation = %+v, %v", relation, err)
	}

	// Leaving and coming back does not pay again.
	for range 3 {
		if err := errors.Join(s.Unfollow("bob", anna), s.Unfollow("bob", anna), s.Follow("bob", anna)); err != nil {
			t.Fatal(err)
		}
	}
	if summary, err := s.levels.Summary("bob"); err != nil || summary.XP != 10 {
		t.Errorf("bob has %d XP, %v", summary.XP, err)
	}

	followed, total, err := s.Followed("bob")
	if err != nil || handles(followed) != "anna" || total != 1 || followed[0].Followers != 2 {
		t.Errorf("bob follows %s, %d, %v", handles(followed), total, err)
	}
	people, total, err := s.Followers("c-anna", 0, 1)
	if err != nil || total != 2 || len(people) != 1 {
		t.Errorf("followers = %+v, %d, %v", people, total, err)
	}

	if err := s.Follow("nobody", anna); err != nil {
		t.Errorf("a deleted account: %v", err)
	}
	if listing, _ := s.Describe(anna); listing.Followers != 2 {
		t.Errorf("a deleted account counts as a follower")
	}
}

func TestFollowsAreLimited(t *testing.T) {
	s := newTestChannels(t, "anna", "bob")
	anna := s.channel("anna")
	for i := range followsPerHour / 2 {
		if err := errors.Join(s.Follow("bob", anna), s.Unfollow("bob", anna)); err != nil {
			t.Fatalf("change %d: %v", i, err)
		}
	}
	expectError(t, "one more", s.Follow("bob", anna), ErrTooMany)
}

func TestFollowsAtTheSameMoment(t *testing.T) {
	s := newTestChannels(t, "anna", "bob")
	anna := s.channel("anna")
	atOnce(20, func(int) {
		if err := s.Follow("bob", anna); err != nil {
			t.Error(err)
		}
	})
	if listing, err := s.Describe(anna); err != nil || listing.Followers != 1 {
		t.Errorf("%d followers, %v", listing.Followers, err)
	}
	if summary, err := s.levels.Summary("bob"); err != nil || summary.XP != 10 {
		t.Errorf("bob has %d XP, %v", summary.XP, err)
	}
}

func TestFollowedShowsLiveChannelsFirst(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo", "dan", "me")
	s.exec(`UPDATE channels SET last_live_at = ? WHERE id = 'c-bob'`, s.clock.Add(-time.Hour))
	s.exec(`UPDATE channels SET last_live_at = ? WHERE id = 'c-anna'`, s.clock.Add(-2*time.Hour))
	for _, handle := range []string{"anna", "bob", "cleo", "dan"} {
		if err := s.Follow("me", s.channel(handle)); err != nil {
			t.Fatal(err)
		}
	}
	s.goLive("cleo", 1, 1)
	s.goLive("dan", 9, 1)
	followed, total, err := s.Followed("me")
	if err != nil || handles(followed) != "dan cleo bob anna" || total != 4 {
		t.Errorf("order = %s, %d, %v", handles(followed), total, err)
	}
}

func TestBans(t *testing.T) {
	s := newTestChannels(t, "anna", "mod", "mod2", "bob", "cleo")
	for _, username := range []string{"mod", "Mod2"} {
		if _, err := s.AddModerator("c-anna", "anna", username); err != nil {
			t.Fatal(err)
		}
	}
	minutes := 10
	if userID, err := s.Ban("c-anna", "mod", "BOB", &minutes, " too\nloud "); err != nil || userID != "u-bob" {
		t.Fatalf("Ban = %q, %v", userID, err)
	}
	member, err := s.ChatMember("c-anna", "u-bob")
	if err != nil || !member.Banned || !member.BannedUntil.Equal(s.clock.Add(10*time.Minute)) {
		t.Errorf("member = %+v, %v", member, err)
	}
	if elsewhere, err := s.ChatMember("c-cleo", "u-bob"); err != nil || elsewhere.Banned {
		t.Errorf("in another channel: %+v, %v", elsewhere, err)
	}
	people, total, err := s.Bans("c-anna", "mod", 0, 10)
	if err != nil || total != 1 || people[0].Username != "bob" || people[0].Reason != "too loud" || people[0].Until == nil {
		t.Errorf("bans = %+v, %d, %v", people, total, err)
	}

	// It ends by itself.
	s.clock = s.clock.Add(10 * time.Minute)
	if member, err := s.ChatMember("c-anna", "u-bob"); err != nil || member.Banned || member.BannedUntil != nil {
		t.Errorf("after the end: %+v, %v", member, err)
	}
	if _, total, err := s.Bans("c-anna", "mod", 0, 10); total != 0 || err != nil {
		t.Errorf("%d bans after the end, %v", total, err)
	}

	if _, err := s.Ban("c-anna", "anna", "bob", nil, ""); err != nil {
		t.Fatal(err)
	}
	s.clock = s.clock.AddDate(10, 0, 0)
	if relation, err := s.Relation("c-anna", "bob"); err != nil || !relation.Banned || relation.BannedUntil != nil {
		t.Errorf("a ban without an end: %+v, %v", relation, err)
	}
	for range 2 {
		if userID, err := s.Unban("c-anna", "mod", "bob"); err != nil || userID != "u-bob" {
			t.Errorf("Unban = %q, %v", userID, err)
		}
	}

	for name, ban := range map[string]struct {
		actor, target string
		want          error
	}{
		"the owner":          {"mod", "anna", ErrNotAllowed},
		"another moderator":  {"mod", "mod2", ErrNotAllowed},
		"oneself":            {"mod", "mod", ErrNotAllowed},
		"oneself as owner":   {"anna", "anna", ErrNotAllowed},
		"without a role":     {"cleo", "bob", ErrNotAllowed},
		"by somebody banned": {"bob", "cleo", ErrNotAllowed},
		"somebody unknown":   {"mod", "nobody", models.ErrAccountNotFound},
	} {
		_, err := s.Ban("c-anna", ban.actor, ban.target, nil, "")
		expectError(t, "banning "+name, err, ban.want)
	}
	for _, wrong := range []int{0, -1, maxBanMinutes + 1} {
		_, err := s.Ban("c-anna", "mod", "bob", &wrong, "")
		expectInvalid(t, err, "minutes")
	}
	_, err = s.Ban("c-anna", "mod", "bob", nil, strings.Repeat("x", 201))
	expectInvalid(t, err, "reason")

	// The owner can ban a moderator, who is not one afterwards.
	if _, err := s.Ban("c-anna", "anna", "mod2", nil, ""); err != nil {
		t.Fatal(err)
	}
	if member, err := s.ChatMember("c-anna", "u-mod2"); err != nil || member.Role != "" || !member.Banned {
		t.Errorf("member = %+v, %v", member, err)
	}
	// And a moderator again is not banned.
	if _, err := s.AddModerator("c-anna", "anna", "mod2"); err != nil {
		t.Fatal(err)
	}
	if member, err := s.ChatMember("c-anna", "u-mod2"); err != nil || member.Role != models.ChatRoleModerator || member.Banned {
		t.Errorf("member = %+v, %v", member, err)
	}
}

func TestModerators(t *testing.T) {
	s := newTestChannels(t, "anna", "mod", "bob")
	for range 2 {
		if userID, err := s.AddModerator("c-anna", "anna", "mod"); err != nil || userID != "u-mod" {
			t.Fatalf("AddModerator = %q, %v", userID, err)
		}
	}
	_, err := s.AddModerator("c-anna", "mod", "bob")
	expectError(t, "added by a moderator", err, ErrNotAllowed)
	_, err = s.RemoveModerator("c-anna", "mod", "mod")
	expectError(t, "removed by a moderator", err, ErrNotAllowed)
	_, err = s.AddModerator("c-anna", "bob", "bob")
	expectError(t, "added by a viewer", err, ErrNotAllowed)
	_, err = s.Moderators("c-anna", "bob")
	expectError(t, "listed by a viewer", err, ErrNotAllowed)
	_, err = s.AddModerator("c-anna", "anna", "anna")
	expectInvalid(t, err, "username")
	_, err = s.AddModerator("c-anna", "anna", "nobody")
	expectError(t, "somebody unknown", err, models.ErrAccountNotFound)

	people, err := s.Moderators("c-anna", "mod")
	if err != nil || len(people) != 1 || people[0].Username != "mod" || people[0].Level != 1 {
		t.Errorf("moderators = %+v, %v", people, err)
	}
	if _, err := s.RemoveModerator("c-anna", "anna", "mod"); err != nil {
		t.Fatal(err)
	}
	if member, err := s.ChatMember("c-anna", "u-mod"); err != nil || member.Role != "" {
		t.Errorf("member = %+v, %v", member, err)
	}

	for i := range maxModerators + 10 {
		s.addAccount(fmt.Sprintf("m%d", i))
	}
	var refused atomic.Int32
	atOnce(maxModerators+10, func(i int) {
		if _, err := s.AddModerator("c-anna", "anna", fmt.Sprintf("m%d", i)); errors.Is(err, ErrTooManyModerators) {
			refused.Add(1)
		} else if err != nil {
			t.Error(err)
		}
	})
	if people, err := s.Moderators("c-anna", "anna"); len(people) != maxModerators || refused.Load() != 10 || err != nil {
		t.Errorf("%d moderators, %d refused, %v", len(people), refused.Load(), err)
	}
}

func TestChatMember(t *testing.T) {
	s := newTestChannels(t, "anna", "bob")
	s.exec(`UPDATE account_levels SET xp = 300 WHERE account_id = 'bob'`)
	if err := s.Follow("bob", s.channel("anna")); err != nil {
		t.Fatal(err)
	}
	member, err := s.ChatMember("c-anna", "u-bob")
	if err != nil {
		t.Fatal(err)
	}
	if member.AccountID != "bob" || member.Username != "bob" || member.Role != "" || member.Level != 3 || !member.AccountCreatedAt.Equal(s.clock) || member.FollowedAt == nil || !member.MayChat || member.Suspended || member.Banned {
		t.Errorf("member = %+v", member)
	}
	if owner, err := s.ChatMember("c-anna", "u-anna"); err != nil || owner.Role != models.ChatRoleOwner {
		t.Errorf("owner = %+v, %v", owner, err)
	}
	if stranger, err := s.ChatMember(models.MainChannelID, "u-bob"); err != nil || stranger.Level != 3 || stranger.Role != "" || stranger.FollowedAt != nil {
		t.Errorf("in the server's own chat: %+v, %v", stranger, err)
	}
	_, err = s.ChatMember("c-anna", "guest")
	expectError(t, "a guest", err, models.ErrAccountNotFound)
	_, err = s.ChatMember("c-gone", "u-bob")
	expectError(t, "no channel", err, models.ErrChannelNotFound)
	_, err = s.ChatRoom(models.MainChannelID)
	expectError(t, "the server's own room", err, models.ErrChannelNotFound)
}
