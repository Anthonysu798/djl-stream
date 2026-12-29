package channels

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/utils"
)

func ownListing(viewers int) *Listing {
	return &Listing{
		Channel: models.Channel{ID: models.MainChannelID, Handle: models.MainChannelHandle, Title: "The server itself", Tags: []string{"own"}},
		Live:    &models.LiveChannel{Viewers: viewers},
	}
}

func TestListLiveChannels(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo", "dan")
	s.setDetails("anna", Details{CategorySlug: "music", Language: "pt-BR"})
	s.setDetails("bob", Details{CategorySlug: "music", Language: "pt", Mature: true})
	s.setDetails("cleo", Details{Language: "de"})
	s.goLive("anna", 5, 30)
	s.goLive("bob", 50, 60)
	s.goLive("cleo", 5, 10)

	s.expectList(Query{}, nil, "bob cleo anna", 3)
	s.expectList(Query{Newest: true}, nil, "cleo anna bob", 3)
	s.expectList(Query{CategorySlug: "music"}, nil, "bob anna", 2)
	s.expectList(Query{CategorySlug: "nothing"}, nil, "", 0)
	s.expectList(Query{CategorySlug: "*", All: true}, nil, "", 0)
	s.expectList(Query{Language: "PT"}, nil, "bob anna", 2)
	s.expectList(Query{Language: "pt-br"}, nil, "anna", 1)
	s.expectList(Query{Limit: 1, Offset: 1}, nil, "cleo", 3)
	s.expectList(Query{Offset: 9}, nil, "", 3)
	s.expectList(Query{Offset: math.MaxInt}, nil, "", 3)
	s.expectList(Query{Offset: math.MaxInt, All: true}, nil, "", 4)
	s.expectList(Query{}, ownListing(20), "bob main cleo anna", 4)
	s.expectList(Query{Language: "de"}, ownListing(20), "cleo", 1)

	_, _, err := s.List(Query{Language: "*", Limit: 5}, nil)
	expectInvalid(t, err, "language")
}

func TestListAllChannels(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo", "dan", "eve", "fay")
	s.setDetails("bob", Details{CategorySlug: "art", Language: "pt-BR"})
	s.setDetails("eve", Details{CategorySlug: "art"})
	s.goLive("dan", 1, 5)
	s.goLive("eve", 2, 5)
	s.exec(`UPDATE channels SET last_live_at = ? WHERE id = 'c-anna'`, s.clock.Add(-2*time.Hour))
	s.exec(`UPDATE channels SET last_live_at = ? WHERE id = 'c-bob'`, s.clock.Add(-time.Hour))
	s.exec(`UPDATE channels SET created_at = ? WHERE id = 'c-cleo'`, s.clock.Add(time.Hour))

	all := []string{"eve", "dan", "bob", "anna", "cleo", "fay"}
	s.expectList(Query{All: true}, nil, strings.Join(all, " "), 6)
	s.expectList(Query{All: true}, ownListing(9), "main "+strings.Join(all, " "), 7)
	for size := 1; size <= 4; size++ {
		var pages []string
		for offset := 0; offset < len(all); offset += size {
			listings, total, err := s.List(Query{All: true, Offset: offset, Limit: size}, nil)
			if err != nil || total != 6 {
				t.Fatalf("total = %d, %v", total, err)
			}
			pages = append(pages, handles(listings))
		}
		if got := strings.Join(pages, " "); got != strings.Join(all, " ") {
			t.Errorf("pages of %d are %q", size, got)
		}
	}
	s.expectList(Query{All: true, CategorySlug: "art"}, nil, "eve bob", 2)
	s.expectList(Query{All: true, Language: "pt"}, nil, "bob", 1)
	s.expectList(Query{All: true, Language: "pt-BR"}, nil, "bob", 1)
}

func TestListOfAllChannelsIsKeptForAMoment(t *testing.T) {
	s := newTestChannels(t, "anna", "bob")
	s.expectList(Query{All: true}, nil, "bob anna", 2)
	s.addAccount("cleo")
	s.expectList(Query{All: true}, nil, "bob anna", 2)
	// Who goes live is not there twice, and who is deleted not at all.
	s.goLive("bob", 1, 1)
	s.expectList(Query{All: true}, nil, "bob anna", 3)
	s.clock = s.clock.Add(offlineAge)
	s.expectList(Query{All: true}, nil, "bob cleo anna", 3)
	s.exec(`DELETE FROM channels WHERE id = 'c-anna'`)
	s.clock = s.clock.Add(offlineAge)
	s.expectList(Query{All: true}, nil, "bob cleo", 2)
}

// Whatever is asked for, the database gets the same few questions.
func TestListOfAllChannelsIsBounded(t *testing.T) {
	s := newTestChannels(t, "live")
	s.addMany(1100)
	s.goLive("live", 1, 1)
	page := func(offset, limit int) string {
		listings, total, err := s.List(Query{All: true, Offset: offset, Limit: limit}, nil)
		if err != nil || total != maxOffset+limit {
			t.Fatalf("%d channels, %v", total, err)
		}
		return handles(listings)
	}
	if got := page(0, 3); got != "live n0000 n0001" {
		t.Errorf("the start is %q", got)
	}
	// Across the border of two parts.
	if got := page(59, 4); got != "n0058 n0059 n0060 n0061" {
		t.Errorf("the middle is %q", got)
	}
	if got := page(maxOffset, 2); got != "n0599 n0600" {
		t.Errorf("the end is %q", got)
	}
	if got := page(maxOffset+1, 2); got != "" {
		t.Errorf("after the end there is %q", got)
	}
	if listings, _, err := s.List(Query{All: true, Limit: 1000}, nil); len(listings) != 1000 || err != nil {
		t.Errorf("a long list has %d channels, %v", len(listings), err)
	}

	list, err := s.offlineList(channelrepository.Filter{}, &directory{})
	if err != nil || len(list.ids) != maxOfflineListed || len(list.parts) != (maxOfflineListed+offlinePart-1)/offlinePart {
		t.Errorf("%d channels in %d parts, %v", len(list.ids), len(list.parts), err)
	}
	atOnce(20, func(i int) {
		if _, _, err := s.List(Query{All: true, Offset: i * 31, Limit: 60, Language: []string{"", "de"}[i%2]}, nil); err != nil {
			t.Error(err)
		}
	})
}

func TestForSearchEngines(t *testing.T) {
	s := newTestChannels(t, "asked", "always", "hidden")
	yes := true
	for _, name := range []string{"asked", "always"} {
		s.setDetails(name, Details{SearchEngines: &yes})
	}
	// More that said no, and all of them later.
	s.addMany(1200)
	s.exec("UPDATE channels SET last_live_at = ? WHERE id = 'c-asked'", s.clock.Add(-29*24*time.Hour))
	s.exec("UPDATE channels SET last_live_at = ? WHERE id = 'c-always'", s.clock.Add(-40*24*time.Hour))
	names := func() string {
		t.Helper()
		found, err := s.ForSearchEngines(s.clock.Add(-30*24*time.Hour), 1000)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, channel := range found {
			names = append(names, channel.Handle)
		}
		return strings.Join(names, " ")
	}
	if got := names(); got != "asked" {
		t.Errorf("found %q", got)
	}

	s.goLive("always", 1, 40*24*60)
	s.goLive("hidden", 1, 5)
	if got := names(); got != "always asked" {
		t.Errorf("with a stream that began long ago: %q", got)
	}
	for id, want := range map[string]bool{"c-always": true, "c-hidden": false, "c-asked": false, "c-nobody": false} {
		if got := s.IsLiveForSearchEngines(id); got != want {
			t.Errorf("%s: %t, want %t", id, got, want)
		}
	}
	no := false
	s.setDetails("always", Details{SearchEngines: &no})
	if s.IsLiveForSearchEngines("c-always") || names() != "asked" {
		t.Error("a change does not count at once")
	}
	if _, err := s.ds.DB.Exec("UPDATE accounts SET suspended_at = ? WHERE id = 'asked'", s.clock); err != nil {
		t.Fatal(err)
	}
	if got := names(); got != "" {
		t.Errorf("a suspended channel is there: %q", got)
	}
}

func TestListingsHaveFollowers(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo")
	for _, follow := range [][2]string{{"bob", "anna"}, {"cleo", "anna"}, {"anna", "bob"}} {
		if err := s.Follow(follow[0], s.channel(follow[1])); err != nil {
			t.Fatal(err)
		}
	}
	s.goLive("anna", 1, 1)
	listings, _, err := s.List(Query{All: true, Limit: 10}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, listing := range listings {
		got[listing.Channel.Handle] = listing.Followers
	}
	if fmt.Sprint(got) != "map[anna:2 bob:1 cleo:0]" {
		t.Errorf("followers = %v", got)
	}
}

func TestDirectoryIsKeptForAMoment(t *testing.T) {
	s := newTestChannels(t, "anna", "bob")
	s.expectList(Query{}, nil, "", 0)
	s.live.channels = []models.LiveChannel{{ChannelID: "c-anna", Viewers: 3}}
	s.expectList(Query{}, nil, "", 0)
	s.clock = s.clock.Add(directoryAge)
	s.expectList(Query{}, nil, "anna", 1)

	// The owner sees changes at once.
	s.setDetails("anna", Details{Title: "New"})
	listings, _, err := s.List(Query{Limit: 1}, nil)
	if err != nil || listings[0].Channel.Title != "New" {
		t.Errorf("listings = %+v, %v", listings, err)
	}

	// Adding the server's own channel leaves no trace in what is kept.
	s.expectList(Query{}, ownListing(9), "main anna", 2)
	s.expectList(Query{}, nil, "anna", 1)
	atOnce(10, func(i int) {
		if _, _, err := s.List(Query{Newest: i%2 == 0, Limit: 5}, ownListing(i)); err != nil {
			t.Error(err)
		}
	})
}

func TestSearch(t *testing.T) {
	s := newTestChannels(t, "anna", "Joanna", "ann_x", "annexe", "bob", "cleo")
	s.setDetails("bob", Details{Title: "Anna and friends", Tags: []string{"ÉTÉ", "deep house"}})
	s.setDetails("cleo", Details{Title: "Anna at night", Tags: []string{"House", "100%"}})
	s.goLive("cleo", 3, 1)

	for text, want := range map[string]string{
		"anna":     "anna cleo Joanna",
		"ANN":      "cleo annexe anna ann_x Joanna",
		"ann_":     "ann_x",
		"n_":       "ann_x",
		"%%":       "",
		"0%":       "cleo",
		"house":    "cleo bob",
		"été":      "bob",
		" at  ni ": "cleo",
		"friends":  "",
		`","`:      "",
		"a":        "",
		"":         "",
		"\x00a":    "",
	} {
		found, _, err := s.Search(text, nil)
		if err != nil {
			t.Errorf("searching %q: %v", text, err)
		}
		if got := handles(found); got != want {
			t.Errorf("searching %q finds %q, want %q", text, got, want)
		}
	}
	if found, categories, err := s.Search(strings.Repeat("a", 51), nil); len(found)+len(categories) != 0 || err != nil {
		t.Errorf("a long text finds %v, %v, %v", found, categories, err)
	}
	if found, _, _ := s.Search("server", ownListing(1)); handles(found) != "main" {
		t.Errorf("the server's own channel is not found: %s", handles(found))
	}

	_, categories, err := s.Search("so", nil)
	if err != nil || len(categories) != 1 || categories[0].Category.Slug != "software" {
		t.Errorf("categories = %+v, %v", categories, err)
	}
	_, categories, err = s.Search("mu", nil)
	if err != nil || len(categories) != 1 || categories[0].Category.Slug != "music" {
		t.Errorf("categories = %+v, %v", categories, err)
	}
}

func TestSearchIsNotCutOffBeforeTheBestMatch(t *testing.T) {
	s := newTestChannels(t, "dj")
	for i := range maxFoundChannels + 5 {
		s.addAccount(fmt.Sprintf("dj%02d", i))
		s.exec(`UPDATE channels SET last_live_at = ? WHERE id = ?`, s.clock, fmt.Sprintf("c-dj%02d", i))
	}
	found, _, err := s.Search("dj", nil)
	if err != nil || len(found) != maxFoundChannels || found[0].Channel.Handle != "dj" {
		t.Errorf("found %s, %v", handles(found), err)
	}
}

func TestSearchFindsEveryHandleByItsStart(t *testing.T) {
	s := newTestChannels(t)
	s.addMany(maxSearchable + 10)
	s.exec(`UPDATE channels SET tags_key = char(10) || 'jazz' WHERE id IN ('c-n0001', 'c-n5009')`)
	for text, want := range map[string]string{
		// The last one was live before all that are looked through.
		"n5009": "n5009",
		"5009":  "",
		"0001":  "n0001",
		"jazz":  "n0001",
	} {
		if found, _, err := s.Search(text, nil); handles(found) != want || err != nil {
			t.Errorf("searching %s finds %q, %v", text, handles(found), err)
		}
	}
}

func TestVisitorsAreLimited(t *testing.T) {
	s := newTestChannels(t)
	for name, test := range map[string]struct {
		allow         func([]string) bool
		limit, shared int
	}{
		"searches": {s.AllowSearch, searchesPerPeriod, sharedSearchesPerPeriod},
		"lists":    {s.AllowList, listsPerPeriod, sharedListsPerPeriod},
	} {
		for i := range test.limit {
			if !test.allow([]string{"192.0.2.1"}) {
				t.Fatalf("%s: number %d is refused", name, i)
			}
		}
		if test.allow([]string{"192.0.2.1"}) {
			t.Errorf("%s: one more is allowed", name)
		}
		if !test.allow([]string{"192.0.2.2"}) {
			t.Errorf("%s: somebody else is refused", name)
		}
		// With made-up addresses there is one limit for all.
		allowed := 0
		for i := range test.shared + 100 {
			if test.allow([]string{fmt.Sprint(i), ""}) {
				allowed++
			}
		}
		if allowed != test.shared {
			t.Errorf("%s: %d made-up addresses are allowed", name, allowed)
		}
	}
}

func TestCategories(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo", "dan")
	s.setDetails("anna", Details{CategorySlug: "games"})
	s.setDetails("bob", Details{CategorySlug: "games"})
	s.setDetails("cleo", Details{CategorySlug: "asmr"})
	s.goLive("anna", 2, 1)
	s.goLive("bob", 3, 1)
	s.goLive("cleo", 9, 1)
	s.goLive("dan", 90, 1)

	categories, err := s.Categories()
	if err != nil || len(categories) != 16 {
		t.Fatalf("%d categories, %v", len(categories), err)
	}
	var got []string
	for _, listing := range categories[:4] {
		got = append(got, fmt.Sprint(listing.Category.Slug, listing.Channels, listing.Viewers))
	}
	if want := "asmr1 9 games2 5 just-chatting0 0 dj-sets0 0"; strings.Join(got, " ") != want {
		t.Errorf("categories = %v, want %s", got, want)
	}
	if streaming, watching, err := s.Totals(ownListing(6)); streaming != 5 || watching != 110 || err != nil {
		t.Errorf("totals = %d, %d, %v", streaming, watching, err)
	}

	added, err := s.SaveCategory("chess-24", " Chess ")
	if err != nil || added.Category.Name != "Chess" {
		t.Fatalf("added %+v, %v", added, err)
	}
	s.setDetails("dan", Details{CategorySlug: "chess-24"})
	renamed, err := s.SaveCategory("chess-24", "Chess & Go")
	if err != nil || renamed.Category.Name != "Chess & Go" || renamed.Channels != 1 || renamed.Viewers != 90 {
		t.Errorf("renamed %+v, %v", renamed, err)
	}
	categories, _ = s.Categories()
	if len(categories) != 17 || categories[0].Category.Slug != "chess-24" {
		t.Errorf("%d categories, first %+v", len(categories), categories[0])
	}
	if err := s.DeleteCategory("chess-24"); err != nil {
		t.Fatal(err)
	}
	if category := s.channel("dan").Category; category != nil {
		t.Errorf("dan still has %+v", category)
	}
	expectError(t, "deleting it again", s.DeleteCategory("chess-24"), ErrCategoryNotFound)

	for _, slug := range []string{"", "Chess", "a_b", "-a", "a--b", "a/b", strings.Repeat("a", 61)} {
		_, err := s.SaveCategory(slug, "Name")
		expectInvalid(t, err, "slug")
	}
	for _, name := range []string{"", " ", strings.Repeat("a", 61)} {
		_, err := s.SaveCategory("ok", name)
		expectInvalid(t, err, "name")
	}
}

func TestReports(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo")
	anna := s.channel("anna")
	expectError(t, "oneself", s.Report("anna", anna, "spam", ""), ErrOwnChannel)
	expectInvalid(t, s.Report("bob", anna, "spam", strings.Repeat("x", 1001)), "details")
	atOnce(5, func(int) {
		if err := s.Report("bob", anna, "spam", " Look:\n<script> "); err != nil {
			t.Error(err)
		}
	})
	s.clock = s.clock.Add(time.Minute)
	if err := s.Report("cleo", anna, "hate", ""); err != nil {
		t.Fatal(err)
	}
	reports, _, err := s.OpenReports(0, 50)
	if err != nil || len(reports) != 2 {
		t.Fatalf("reports = %+v, %v", reports, err)
	}
	if first := reports[0]; first.Channel != "anna" || first.Reporter != "bob" || first.Reason != "spam" || first.Details != "Look:\n<script>" {
		t.Errorf("report = %+v", first)
	}

	for i, note := range []string{" Told\nthem ", "Later"} {
		if name, changed, err := s.ResolveReport(reports[0].ID, note); name != "anna" || changed != (i == 0) || err != nil {
			t.Fatalf("resolved %q: %t, %v", name, changed, err)
		}
	}
	var resolution string
	if err := s.ds.DB.QueryRow("SELECT resolution FROM channel_reports WHERE id = ?", reports[0].ID).Scan(&resolution); err != nil || resolution != "Told\nthem" {
		t.Errorf("the note is %q, %v", resolution, err)
	}
	_, _, err = s.ResolveReport("nothing", "")
	expectError(t, "an unknown report", err, ErrReportNotFound)
	_, _, err = s.ResolveReport(reports[1].ID, strings.Repeat("x", 501))
	expectInvalid(t, err, "note")
	if left, _, err := s.OpenReports(0, 50); len(left) != 1 || left[0].Reporter != "cleo" || err != nil {
		t.Errorf("left = %+v, %v", left, err)
	}
	// Something new can be reported after that.
	if err := s.Report("bob", anna, "violence", ""); err != nil {
		t.Fatal(err)
	}
	if again, _, _ := s.OpenReports(0, 50); len(again) != 2 {
		t.Errorf("open = %+v", again)
	}
	for range 4 {
		if err := s.Report("bob", anna, "spam", ""); err != nil {
			t.Fatal(err)
		}
	}
	expectError(t, "an eleventh report", s.Report("bob", anna, "spam", ""), ErrTooMany)
}

// Those about messages count as well, and so do the ones that change nothing.
func TestReportsOfMessagesHaveTheSameLimit(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo")
	alarm := new(countingAlarm)
	s.alarm = alarm
	anna, cleo := s.channel("anna"), s.channel("cleo")
	if _, err := s.ds.DB.Exec("INSERT INTO messages (id, user_id, body, eventType, channel_id, timestamp) VALUES ('m', ?, 'words', 'CHAT', ?, ?)", cleo.OwnerUserID, anna.ID, s.clock); err != nil {
		t.Fatal(err)
	}
	expectInvalid(t, s.ReportMessage("bob", anna, "m", "spam", strings.Repeat("x", 1001)), "details")
	expectError(t, "one's own message", s.ReportMessage("cleo", anna, "m", "spam", ""), ErrOwnMessage)
	for i := range 10 {
		reason := []string{"spam", "hate", "minors"}[min(i, 2)]
		if err := s.ReportMessage("bob", anna, "m", reason, ""); err != nil {
			t.Fatal(err)
		}
	}
	expectError(t, "an eleventh report", s.ReportMessage("bob", anna, "m", "spam", ""), ErrTooMany)
	expectError(t, "one about a channel", s.Report("bob", anna, "spam", ""), ErrTooMany)
	reports, _, err := s.OpenReports(0, 50)
	if err != nil || len(reports) != 2 || reports[0].Reason != "minors" || reports[1].Reason != "spam" || reports[0].Username != "cleo" || *alarm != 1 {
		t.Errorf("reports = %+v, %v, %d alarms", reports, err, *alarm)
	}
}

type countingAlarm int

func (a *countingAlarm) UrgentReport(bool) { *a++ }

func TestUrgentReportsComeFirst(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "cleo")
	alarm := new(countingAlarm)
	s.alarm = alarm
	anna, cleo := s.channel("anna"), s.channel("cleo")
	report := func(channel *models.Channel, reason string) {
		s.clock = s.clock.Add(time.Minute)
		if err := s.Report("bob", channel, reason, ""); err != nil {
			t.Fatal(err)
		}
	}
	report(anna, "spam")
	report(anna, "hate")
	s.goLive("anna", 1, 0)
	// An open report about something else must not swallow these.
	report(anna, "intimate")
	report(anna, "minors")
	report(anna, "minors")
	report(cleo, "minors")
	if *alarm != 3 {
		t.Errorf("%d alarms, not 3", *alarm)
	}

	reports, _, err := s.OpenReports(0, 50)
	if err != nil {
		t.Fatal(err)
	}
	order := ""
	for _, report := range reports {
		order += report.Channel + " " + report.Reason + ", "
	}
	if order != "anna intimate, anna minors, cleo minors, anna spam, " {
		t.Errorf("the order is %s", order)
	}
	if _, err := s.ds.DB.Exec("UPDATE accounts SET suspended_at = CURRENT_TIMESTAMP WHERE username = 'anna'"); err != nil {
		t.Fatal(err)
	}
	reports, _, _ = s.OpenReports(0, 50)
	for _, report := range reports {
		if report.Suspended != (report.Username == "anna") {
			t.Errorf("suspended = %t in the report about %s", report.Suspended, report.Username)
		}
	}
	if total, urgent, err := s.CountOpenReports(); total != 4 || urgent != 3 || err != nil {
		t.Errorf("%d reports, %d urgent, %v", total, urgent, err)
	}
	var broadcast string
	if err := s.ds.DB.QueryRow("SELECT group_concat(reason || '=' || broadcast_id) FROM (SELECT * FROM channel_reports ORDER BY created_at)").Scan(&broadcast); err != nil || broadcast != "spam=,intimate=live-anna,minors=live-anna,minors=" {
		t.Errorf("the broadcasts are %s, %v", broadcast, err)
	}
}

// withEmail makes the server ask for a confirmed address.
func (s *testChannels) withEmail() {
	settings := models.DefaultPlatformSettings()
	settings.SMTP = models.SMTPSettings{Host: "127.0.0.1", Port: 1, From: "hello@example.com", Security: models.SMTPSecurityNone}
	if err := s.configRepository.SetPlatformSettings(settings); err != nil {
		s.t.Fatal(err)
	}
}

func TestAFloodOfReportsBuriesNothing(t *testing.T) {
	s := newTestChannels(t, "anna", "bob", "flood", "gone")
	s.withEmail()
	s.reports = utils.NewRateLimiter(1000, 0, time.Hour)
	s.addMany(25)
	s.exec("UPDATE accounts SET email_verified_at = ? WHERE id IN ('bob', 'gone')", s.clock)
	report := func(who, whom, reason string) error {
		s.clock = s.clock.Add(time.Minute)
		return s.Report(who, s.channel(whom), reason, who)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for i := range channelrepository.MaxOpenReportsOfOne {
		must(report("flood", fmt.Sprintf("n%04d", i), "spam"))
	}
	expectError(t, "one too many", report("flood", "n0021", "spam"), ErrTooMany)
	// Something that can't wait is not refused because of those.
	for i := range channelrepository.MaxOpenReportsOfOne {
		must(report("flood", fmt.Sprintf("n%04d", i), "minors"))
	}
	expectError(t, "one urgent too many", report("flood", "n0021", "minors"), ErrTooMany)
	// One that is there already is fine.
	must(report("flood", "n0001", "minors"))
	must(report("bob", "anna", "spam"))
	must(report("gone", "anna", "minors"))
	// The name goes with the account, and the place in the list stays.
	s.exec("UPDATE channel_reports SET reporter_id = '' WHERE reporter_id = 'gone'")

	var order []string
	for offset := 0; ; offset += 4 {
		page, total, err := s.OpenReports(offset, 4)
		if err != nil || total != 42 {
			t.Fatalf("%d reports, %v", total, err)
		}
		if len(page) == 0 {
			break
		}
		for _, report := range page {
			order = append(order, report.Details+" "+report.Reason+" "+report.Channel)
		}
	}
	if len(order) != 42 || order[0] != "gone minors anna" || order[1] != "flood minors n0000" || order[20] != "flood minors n0019" || order[21] != "bob spam anna" || order[22] != "flood spam n0000" {
		t.Errorf("the order is %q", order)
	}

	// Handling one makes room.
	first, _, err := s.OpenReports(1, 1)
	must(err)
	_, _, err = s.ResolveReport(first[0].ID, "")
	must(err)
	must(report("flood", "n0011", "minors"))
}
