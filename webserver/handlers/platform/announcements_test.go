package platform

import (
	"net/http"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

func TestSiteNotice(t *testing.T) {
	s := newChannelSite(t)
	shown := func() *generated.SiteNotice {
		t.Helper()
		return readAnswer[generated.PlatformInfo](t, s.ask("", "", s.GetPlatformInfo)).Notice
	}
	if shown() != nil {
		t.Error("a new site has a notice")
	}
	for field, body := range map[string]string{
		"two lines":       `{"text": "a\nb", "linkUrl": ""}`,
		"a script":        `{"text": "a", "linkUrl": "javascript:alert(1)"}`,
		"another site":    `{"text": "a", "linkUrl": "//example.com"}`,
		"one in disguise": `{"text": "a", "linkUrl": "/\\example.com"}`,
		"no encryption":   `{"text": "a", "linkUrl": "http://example.com"}`,
		"yesterday":       `{"text": "a", "linkUrl": "", "until": "2020-01-01T00:00:00Z"}`,
	} {
		expectAnswer(t, field, s.ask("", body, s.UpdateSiteNotice), http.StatusBadRequest, codeInvalid)
	}
	if shown() != nil {
		t.Error("a refused notice is shown")
	}

	readAnswer[generated.SiteNoticeSettings](t, s.ask("", `{"text": " New terms ", "linkUrl": "/legal/terms/"}`, s.UpdateSiteNotice))
	first := shown()
	if first == nil || first.Text != "New terms" || *first.LinkUrl != "/legal/terms/" || first.Id == "" {
		t.Fatalf("visitors see %+v", first)
	}
	until := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	readAnswer[generated.SiteNoticeSettings](t, s.ask("", `{"text": "New terms", "linkUrl": "/legal/terms/", "until": "`+until+`"}`, s.UpdateSiteNotice))
	if same := shown(); same.Id != first.Id {
		t.Error("another end makes everybody see the notice again")
	}
	readAnswer[generated.SiteNoticeSettings](t, s.ask("", `{"text": "Other terms", "linkUrl": ""}`, s.UpdateSiteNotice))
	if other := shown(); other.Id == first.Id || other.LinkUrl != nil {
		t.Errorf("then visitors see %+v", other)
	}
	readAnswer[generated.SiteNoticeSettings](t, s.ask("", `{"text": "", "linkUrl": ""}`, s.UpdateSiteNotice))
	if shown() != nil {
		t.Error("an empty notice is shown")
	}
	past := time.Now().Add(-time.Second)
	if (models.SiteNotice{Text: "a", Until: &past}).Shows(time.Now()) {
		t.Error("a notice is shown after its end")
	}
}

func TestAnnouncementsNeedAMailServer(t *testing.T) {
	s := newChannelSite(t, "anna")
	list := readAnswer[generated.AnnouncementList](t, s.ask("", "", s.GetAnnouncements))
	if list.EmailEnabled || list.Audience.Unconfirmed != 1 || list.Announcements == nil {
		t.Errorf("the list is %+v", list)
	}
	draft := `{"subject": "a", "body": "b", "includeSuspended": false, "perHour": 60, "perDay": 50, "to": "a@example.org"}`
	expectAnswer(t, "without a mail server", s.ask("", draft, s.StartAnnouncement), http.StatusBadRequest, codeForbidden)
	expectAnswer(t, "a test without a mail server", s.ask("", draft, s.TestAnnouncement), http.StatusBadRequest, codeForbidden)
	expectAnswer(t, "without a text", s.ask("", `{"subject": "a", "body": "", "perHour": 60, "perDay": 50}`, s.StartAnnouncement), http.StatusBadRequest, codeInvalid)

	settings := s.ConfigRepository.GetPlatformSettings()
	settings.SMTP = models.SMTPSettings{Host: "127.0.0.1", Port: 1, From: "a@example.com", Security: models.SMTPSecurityNone}
	if err := s.ConfigRepository.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	expectAnswer(t, "a test that fails", s.ask("", draft, s.TestAnnouncement), http.StatusBadRequest, "email_failed")
	if w := s.ask("", draft, s.StartAnnouncement); w.Code != http.StatusCreated {
		t.Fatalf("starting: %d %s", w.Code, w.Body)
	}
	expectAnswer(t, "a second one", s.ask("", draft, s.StartAnnouncement), http.StatusConflict, codeInvalid)
	id := readAnswer[generated.AnnouncementList](t, s.ask("", "", s.GetAnnouncements)).Announcements[0].Id
	stopped := readAnswer[generated.Announcement](t, s.ask("", "", onChannel(id, s.StopAnnouncement)))
	if stopped.State != generated.AnnouncementStateStopped {
		t.Errorf("after stopping it is %s", stopped.State)
	}
	expectAnswer(t, "an unknown one", s.ask("", "", onChannel("nothing", s.StopAnnouncement)), http.StatusNotFound, codeNotFound)
}
