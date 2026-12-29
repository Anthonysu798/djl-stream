package platform

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/announcementrepository"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

func TestExportHasEverythingButSecrets(t *testing.T) {
	s := newChannelSite(t, "Olga", "bob", "carl", "gone")
	channel := func(username string) *models.Channel {
		t.Helper()
		found, err := s.Channels.ChannelByHandle(username)
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	olga, bob, carl, gone := channel("olga"), channel("bob"), channel("carl"), channel("gone")
	now := time.Now().UTC()
	repository := channelrepository.New(s.ds)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	follow := func(who, whom *models.Channel) {
		_, err := repository.Follow(who.AccountID, whom.ID, now)
		must(err)
	}
	follow(olga, bob)
	follow(olga, gone)
	follow(carl, olga)
	must(repository.AddModerator(olga.ID, bob.AccountID, now, 10))
	must(repository.AddModerator(bob.ID, olga.AccountID, now, 10))
	must(repository.SaveBan(channelrepository.Ban{ChannelID: olga.ID, AccountID: carl.AccountID, Reason: "own ban", CreatedBy: bob.AccountID, CreatedAt: now}, false))
	must(repository.SaveBan(channelrepository.Ban{ChannelID: bob.ID, AccountID: carl.AccountID, Reason: "ban elsewhere", CreatedBy: olga.AccountID, CreatedAt: now}, false))
	must(repository.SaveBan(channelrepository.Ban{ChannelID: carl.ID, AccountID: olga.AccountID, Reason: "what carl thinks", CreatedBy: carl.AccountID, CreatedAt: now}, false))
	// She is no moderator there anymore.
	must(repository.SaveBan(channelrepository.Ban{ChannelID: carl.ID, AccountID: bob.AccountID, Reason: "from before", CreatedBy: olga.AccountID, CreatedAt: now}, false))
	s.Levels.Followed(olga.AccountID, bob.ID)
	if _, err := s.ds.DB.Exec(`INSERT INTO account_xp_days (account_id, day, source, xp) VALUES (?, '2026-01-02', 'watch', 30)`, olga.AccountID); err != nil {
		t.Fatal(err)
	}
	must(s.Channels.Report(olga.AccountID, carl, "spam", "many links"))
	must(s.BroadcastRepository.Start(models.Broadcast{ID: "b1", ChannelID: olga.ID, Title: "First show", IPAddress: "203.0.113.5", StartedAt: now.Add(-time.Hour)}))
	must(s.BroadcastRepository.End("b1", olga.ID, now, 7))
	say := func(who *models.Channel, where, id, text string) {
		s.ChatMessageRepository.SaveUserMessage(events.UserMessageEvent{
			Event:        events.Event{ID: id, Type: events.MessageSent, Timestamp: now, ChannelID: where},
			UserEvent:    events.UserEvent{User: &models.User{ID: who.OwnerUserID}},
			MessageEvent: events.MessageEvent{Body: text},
		})
	}
	say(olga, bob.ID, "m1", "to bob")
	say(olga, models.MainChannelID, "m2", "to main")
	say(bob, olga.ID, "m3", "words of bob")
	must(s.accounts.SetEmail(olga.AccountID, "Olga@example.com", "olga@example.com", true))
	announcement, err := announcementrepository.New(s.ds).Add(announcementrepository.Draft{Subject: "New terms", Body: "b", PerHour: 1, PerDay: 1})
	must(err)
	must(announcementrepository.New(s.ds).SetOutcome(announcement.ID, olga.AccountID, announcementrepository.Failed, "answer of the mail server"))
	must(s.accounts.SetEmail(bob.AccountID, "bob@example.com", "bob@example.com", true))
	_, err = s.accounts.SetAvatar(olga.AccountID, "a.png")
	must(err)
	suspended, err := s.accounts.ByUsername("gone")
	must(err)
	must(s.accounts.Suspend(suspended, "secret reason"))
	_, err = s.Accounts.KeepRecord(olga.AccountID, models.RecordSafety, "record for the police")
	must(err)
	key, err := s.Channels.StreamKey(olga.ID)
	must(err)

	expectAnswer(t, "a guest", s.ask("", "", s.ExportAccount), http.StatusUnauthorized, codeSignedOut)
	w := s.ask("Olga", "", s.ExportAccount)
	file := w.Body.String()
	for _, secret := range []string{key, "bob@example.com", "carl@example.com", "words of bob", "secret reason", "answer of the mail server", "record for the police", "follow:", "gone", "null", olga.OwnerUserID, "oken\"", "assword\""} {
		if strings.Contains(file, secret) {
			t.Errorf("the file has %q in it: %s", secret, file)
		}
	}
	if got := w.Header().Get("Content-Disposition"); got != "attachment; filename=djl-stream-Olga-"+now.Format(time.DateOnly)+".json" {
		t.Errorf("it is sent as %q", got)
	}

	export := readAnswer[generated.AccountExport](t, w)
	if export.Account.Email != "Olga@example.com" || *export.Account.AvatarUrl != "http://stream.example:8080/media/avatars/a.png" || len(export.Sessions) != 1 || !export.Sessions[0].Current {
		t.Errorf("the account is %+v, the sessions %+v", export.Account, export.Sessions)
	}
	own := export.Channel
	if own.Address != "http://stream.example:8080/Olga" || own.FollowerCount != 1 || len(own.Moderators) != 1 || own.Moderators[0].Username != "bob" ||
		len(own.Bans) != 1 || own.Bans[0].Username != "carl" || *own.Bans[0].Reason != "own ban" ||
		len(own.Broadcasts) != 1 || own.Broadcasts[0].Title != "First show" || own.Broadcasts[0].PeakViewers != 7 ||
		own.Broadcasts[0].IpAddress == nil || *own.Broadcasts[0].IpAddress != "203.0.113.5" {
		t.Errorf("the channel is %+v", own)
	}
	channelsOf := func(links []generated.ExportedLink) (names []string) {
		for _, link := range links {
			names = append(names, link.Channel)
		}
		return names
	}
	for what, got := range map[string]struct{ got, want []string }{
		"following": {channelsOf(export.Following), []string{"bob"}},
		"moderator": {channelsOf(export.ModeratorOf), []string{"bob"}},
		"banned":    {channelsOf(export.BannedFrom), []string{"carl"}},
	} {
		if !reflect.DeepEqual(got.got, got.want) {
			t.Errorf("%s: %v, want %v", what, got.got, got.want)
		}
	}
	if len(export.BansMadeElsewhere) != 1 || export.BansMadeElsewhere[0].Channel != "bob" || export.BansMadeElsewhere[0].Username != "carl" {
		t.Errorf("the bans elsewhere are %+v", export.BansMadeElsewhere)
	}
	if reason := export.BannedFrom[0].Reason; reason == nil || *reason != "what carl thinks" {
		t.Errorf("the reason of the ban is %v", reason)
	}
	var gained []string
	for _, gain := range export.Experience {
		channel := ""
		if gain.Channel != nil {
			channel = *gain.Channel
		}
		gained = append(gained, fmt.Sprintf("%s %s %s %d", gain.Day, gain.Source, channel, gain.Xp))
	}
	if want := []string{" follow bob 10", "2026-01-02 watch  30", now.Format(time.DateOnly) + " follow  10"}; !reflect.DeepEqual(gained, want) {
		t.Errorf("the experience is %q, want %q", gained, want)
	}
	if len(export.Announcements) != 1 || export.Announcements[0].Subject != "New terms" || export.Announcements[0].State != generated.ExportedEmailStateFailed {
		t.Errorf("the emails are %+v", export.Announcements)
	}
	if len(export.Reports) != 1 || export.Reports[0].Channel != "carl" || export.Reports[0].Details != "many links" {
		t.Errorf("the reports are %+v", export.Reports)
	}
	if len(export.Messages) != 2 || export.Messages[0].Channel+export.Messages[1].Channel != "bobmain" && export.Messages[0].Channel+export.Messages[1].Channel != "mainbob" {
		t.Errorf("the messages are %+v", export.Messages)
	}
	// The file says that all times are.
	for _, message := range export.Messages {
		if _, offset := message.SentAt.Zone(); offset != 0 {
			t.Errorf("%v is not in UTC", message.SentAt)
		}
	}

	for range 2 {
		s.ask("Olga", "", s.ExportAccount)
	}
	expectAnswer(t, "too often", s.ask("Olga", "", s.ExportAccount), http.StatusTooManyRequests, codeTooMany)
	if w := s.ask("bob", "", s.ExportAccount); w.Code != http.StatusOK {
		t.Errorf("somebody else: %d", w.Code)
	}
}
