package platform

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

func (s *channelSite) accountOf(username string) *models.Account {
	s.t.Helper()
	account, err := s.Accounts.AccountByUsername(username)
	if err != nil {
		s.t.Fatal(err)
	}
	return account
}

// did returns what the operator did, the first thing first.
func (s *channelSite) did() string {
	s.t.Helper()
	list := readAnswer[generated.AdminActionList](s.t, s.ask("", "", func(w http.ResponseWriter, r *http.Request) {
		s.GetAdminActions(w, r, generated.GetAdminActionsParams{})
	}))
	lines := make([]string, 0, len(list.Actions))
	for i := len(list.Actions) - 1; i >= 0; i-- {
		action := list.Actions[i]
		lines = append(lines, strings.TrimSpace(action.Action+" "+action.Target+" "+action.Note))
		if action.IpAddress != "192.0.2.1" {
			s.t.Errorf("%s was done from %q", action.Action, action.IpAddress)
		}
	}
	return strings.Join(lines, "\n")
}

func (s *channelSite) records() []generated.AccountRecord {
	s.t.Helper()
	return readAnswer[generated.AccountRecordList](s.t, s.ask("", "", func(w http.ResponseWriter, r *http.Request) {
		s.GetAccountRecords(w, r, generated.GetAccountRecordsParams{})
	})).Records
}

func TestRecordsOfTheOperator(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	anna := s.accountOf("anna")

	expectAnswer(t, "a wrong kind", s.ask("", `{"kind": "gossip", "note": ""}`, onChannel(anna.ID, s.KeepAccountRecord)), http.StatusBadRequest, "invalid")
	expectAnswer(t, "nobody", s.ask("", `{"kind": "other", "note": ""}`, onChannel("nobody", s.KeepAccountRecord)), http.StatusNotFound, "not_found")
	made := readAnswer[generated.AccountRecord](t, s.ask("", `{"kind": "copyright", "note": "claim 12"}`, onChannel(anna.ID, s.KeepAccountRecord)))
	if made.Username != "anna" || made.AccountId == nil || made.Cause != "requested" || made.KeepUntil.Before(time.Now().AddDate(0, 5, 0)) {
		t.Errorf("record = %+v", made)
	}

	until := time.Now().AddDate(1, 0, 0).UTC().Truncate(time.Second)
	body := func(at time.Time) string { return fmt.Sprintf(`{"keepUntil": %q}`, at.Format(time.RFC3339)) }
	if later := readAnswer[generated.AccountRecord](t, s.ask("", body(until), onChannel(made.Id, s.ExtendAccountRecord))); !later.KeepUntil.Equal(until) {
		t.Errorf("kept until %v", later.KeepUntil)
	}
	expectAnswer(t, "too long", s.ask("", body(time.Now().AddDate(3, 0, 0)), onChannel(made.Id, s.ExtendAccountRecord)), http.StatusBadRequest, "invalid")
	expectAnswer(t, "an unknown record", s.ask("", body(until), onChannel("nothing", s.ExtendAccountRecord)), http.StatusNotFound, "not_found")

	w := s.ask("", "", onChannel(made.Id, s.DownloadAccountRecord))
	var file struct {
		Record  generated.AccountRecord
		Content struct {
			Account struct{ Email string }
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &file); err != nil || file.Record.Note != "claim 12" || file.Content.Account.Email != "anna@example.com" {
		t.Errorf("the file has %+v, %v", file, err)
	}
	if name := w.Header().Get("Content-Disposition"); !strings.HasPrefix(name, `attachment; filename="record-anna-2`) || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("headers = %v", w.Header())
	}

	expectAnswer(t, "delete", s.ask("", "", onChannel(made.Id, s.DeleteAccountRecord)), http.StatusNoContent, "")
	expectAnswer(t, "delete again", s.ask("", "", onChannel(made.Id, s.DeleteAccountRecord)), http.StatusNotFound, "not_found")
	if left := s.records(); len(left) != 0 {
		t.Errorf("left = %+v", left)
	}
	want := "record_made anna claim 12\nrecord_extended anna " + until.Format(time.RFC3339) + "\nrecord_downloaded anna\nrecord_deleted anna"
	if did := s.did(); did != want {
		t.Errorf("the operator did:\n%s", did)
	}
}

// Remove is what deleting one's own account comes to, once the password was right.
func TestSomebodyWhoIsReportedDeletesTheirAccount(t *testing.T) {
	for _, reported := range []bool{true, false} {
		s := newChannelSite(t, "anna", "bob")
		if reported {
			expectAnswer(t, "a report", s.ask("bob", `{"reason": "minors", "details": "Look"}`, onChannel("anna", s.ReportChannel)), http.StatusNoContent, "")
		}
		if err := s.Accounts.Remove(s.accountOf("anna")); err != nil {
			t.Fatal(err)
		}
		records := s.records()
		if reported && (len(records) != 1 || records[0].Cause != "deleted" || records[0].AccountId != nil) {
			t.Errorf("records = %+v", records)
		}
		if !reported && len(records) != 0 {
			t.Errorf("an ordinary deletion left %+v", records)
		}
		if did := s.did(); did != "" {
			t.Errorf("the operator did %q", did)
		}
	}
}

func TestWhatTheOperatorDoesToAnAccount(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	anna := s.accountOf("anna")
	expectAnswer(t, "a report", s.ask("bob", `{"reason": "spam"}`, onChannel("anna", s.ReportChannel)), http.StatusNoContent, "")
	expectAnswer(t, "an urgent report", s.ask("bob", `{"reason": "intimate"}`, onChannel("anna", s.ReportChannel)), http.StatusNoContent, "")
	if count := readAnswer[generated.OpenReports](t, s.ask("", "", s.CountPlatformReports)); count.Total != 2 || count.Urgent != 1 {
		t.Errorf("count = %+v", count)
	}
	reports := readAnswer[[]generated.ChannelReport](t, s.ask("", "", s.GetPlatformReports))
	if !reports[0].Urgent || reports[0].Reason != "intimate" || reports[1].Urgent || reports[0].BroadcastTitle != nil {
		t.Errorf("reports = %+v", reports)
	}

	expectAnswer(t, "ending no stream", s.ask("", "", onChannel(anna.ID, s.EndPlatformStream)), http.StatusConflict, "not_live")
	expectAnswer(t, "ending that of nobody", s.ask("", "", onChannel("nobody", s.EndPlatformStream)), http.StatusNotFound, "not_found")

	if _, err := s.Accounts.UpdateProfile(anna, "a rude text", []models.SocialHandle{{Platform: "web", URL: "https://rude.example"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ds.DB.Exec("UPDATE channels SET title = 'a rude title', tags = '[\"rude\"]' WHERE account_id = ?", anna.ID); err != nil {
		t.Fatal(err)
	}
	page := func() string { return s.ask("", "", onChannel("anna", s.GetChannel)).Body.String() }
	if !strings.Contains(page(), "a rude title") || !strings.Contains(page(), "a rude text") {
		t.Fatalf("the page is %s", page())
	}
	expectAnswer(t, "clear", s.ask("", "", onChannel(anna.ID, s.ClearPlatformProfile)), http.StatusNoContent, "")
	if strings.Contains(page(), "rude") {
		t.Errorf("the page still is %s", page())
	}

	expectAnswer(t, "a note that is too long", s.ask("", `{"note": "`+strings.Repeat("x", 501)+`"}`, onChannel(reports[0].Id, s.ResolvePlatformReport)), http.StatusBadRequest, "invalid")
	for range 2 {
		expectAnswer(t, "handled", s.ask("", `{"note": "Took it down"}`, onChannel(reports[0].Id, s.ResolvePlatformReport)), http.StatusNoContent, "")
	}
	expectAnswer(t, "suspend", s.ask("", `{"reason": "rude"}`, onChannel(anna.ID, s.SuspendAccount)), http.StatusNoContent, "")
	expectAnswer(t, "restore", s.ask("", "", onChannel(anna.ID, s.RestoreAccount)), http.StatusNoContent, "")
	expectAnswer(t, "restore nobody", s.ask("", "", onChannel("nobody", s.RestoreAccount)), http.StatusNotFound, "not_found")
	expectAnswer(t, "delete", s.ask("", "", onChannel(anna.ID, s.DeletePlatformAccount)), http.StatusNoContent, "")

	want := "profile_cleared anna\nreport_resolved anna Took it down\naccount_suspended anna rude\naccount_restored anna\naccount_deleted anna"
	if did := s.did(); did != want {
		t.Errorf("the operator did:\n%s", did)
	}
	// One of the suspension, and one of the deletion with a report still open.
	if records := s.records(); len(records) != 2 {
		t.Errorf("records = %+v", records)
	}
}

func TestOneAccountOfTheList(t *testing.T) {
	s := newChannelSite(t, "mara", "mara_fan")
	list := func(id string) generated.AdminAccountList {
		return readAnswer[generated.AdminAccountList](t, s.ask("", "", func(w http.ResponseWriter, r *http.Request) {
			s.GetPlatformAccounts(w, r, generated.GetPlatformAccountsParams{Id: &id})
		}))
	}
	if found := list(s.accountOf("mara").ID); found.Total != 1 || len(found.Accounts) != 1 || found.Accounts[0].Username != "mara" {
		t.Errorf("found %+v", found)
	}
	if found := list("nobody"); found.Total != 0 || len(found.Accounts) != 0 {
		t.Errorf("found %+v", found)
	}
}

func TestReportOfSomebodyWhoIsGone(t *testing.T) {
	s := newChannelSite(t, "anna", "bob")
	expectAnswer(t, "a report", s.ask("bob", `{"reason": "minors"}`, onChannel("anna", s.ReportChannel)), http.StatusNoContent, "")
	if err := s.Accounts.Remove(s.accountOf("bob")); err != nil {
		t.Fatal(err)
	}
	reports := readAnswer[[]generated.ChannelReport](t, s.ask("", "", s.GetPlatformReports))
	if len(reports) != 1 || reports[0].Reporter != "" || reports[0].Channel != "anna" {
		t.Fatalf("reports = %+v", reports)
	}
	expectAnswer(t, "handled", s.ask("", "", onChannel(reports[0].Id, s.ResolvePlatformReport)), http.StatusNoContent, "")
}

func TestOperatorEndsAStream(t *testing.T) {
	s := newChannelSite(t, "anna")
	s.connectToEverything("anna")
	anna := s.accountOf("anna")
	eventually(t, "the stream has ended", func() bool {
		return s.ask("", "", onChannel(anna.ID, s.EndPlatformStream)).Code == http.StatusNoContent
	})
	if did := s.did(); did != "stream_ended anna" {
		t.Errorf("the operator did %q", did)
	}
}

func TestBlockedSources(t *testing.T) {
	s := newChannelSite(t, "anna")
	for body, code := range map[string]string{`{"value": "example"}`: "invalid", `{"value": "0.0.0.0/0"}`: "invalid"} {
		expectAnswer(t, body, s.ask("", body, s.BlockSource), http.StatusBadRequest, code)
	}
	source := readAnswer[generated.BlockedSource](t, s.ask("", `{"value": "203.0.113.9/24", "note": "Comes back"}`, s.BlockSource))
	if source.Value != "203.0.113.0/24" || source.Kind != "address" || source.Note != "Comes back" {
		t.Errorf("source = %+v", source)
	}
	expectAnswer(t, "twice", s.ask("", `{"value": "203.0.113.0/24"}`, s.BlockSource), http.StatusConflict, "already_blocked")
	if list := readAnswer[[]generated.BlockedSource](t, s.ask("", "", s.GetBlockedSources)); len(list) != 1 {
		t.Errorf("list = %+v", list)
	}
	expectAnswer(t, "unblock", s.ask("", "", onChannel(source.Id, s.UnblockSource)), http.StatusNoContent, "")
	expectAnswer(t, "unblock again", s.ask("", "", onChannel(source.Id, s.UnblockSource)), http.StatusNotFound, "not_found")
	if did := s.did(); did != "source_blocked 203.0.113.0/24 Comes back\nsource_unblocked 203.0.113.0/24" {
		t.Errorf("the operator did %q", did)
	}
	// What people are told has a status of its own.
	if got := statusOf(accounts.ErrBlocked); got != http.StatusForbidden {
		t.Errorf("a blocked sign-up is answered with %d", got)
	}
}

func TestChangedSettingsAreNamedWithoutTheirValues(t *testing.T) {
	h := newSettingsHandler(t)
	const secret = "smtp secret"
	send(h.UpdatePlatformSettings, settingsBody(`{"smtpPassword": "`+secret+`"}`))
	send(h.UpdatePlatformSettings, settingsBody(`{}`))
	send(h.UpdatePlatformSettings, settingsBody(`{"signupsOpen": true, "operator": {"name": "Ada Ltd", "address": "", "contact": "", "law": "", "privacyPerson": "Ada", "privacyContact": ""}}`))
	w := httptest.NewRecorder()
	h.GetAdminActions(w, httptest.NewRequest(http.MethodGet, "/", nil), generated.GetAdminActionsParams{})
	list := readAnswer[generated.AdminActionList](t, w)
	if list.Total != 2 || list.Actions[0].Action != "settings_changed" || list.Actions[0].Note != "signupsOpen, operator.name, operator.privacyPerson" || !strings.Contains(list.Actions[1].Note, "smtpPassword") {
		t.Errorf("actions = %+v", list)
	}
	for _, value := range []string{secret, "Ada", "smtp.example.com", "mailbox"} {
		if strings.Contains(w.Body.String(), value) {
			t.Errorf("the log has the value %q", value)
		}
	}
}
