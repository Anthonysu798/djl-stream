package platform

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// noticeList returns what the operator sees.
func (s *channelSite) noticeList() generated.CopyrightNoticeList {
	s.t.Helper()
	return readAnswer[generated.CopyrightNoticeList](s.t, s.ask("", "", func(w http.ResponseWriter, r *http.Request) {
		s.GetCopyrightNotices(w, r, generated.GetCopyrightNoticesParams{})
	}))
}

func TestCopyrightNoticeForm(t *testing.T) {
	s := newChannelSite(t, "mara")
	complete := `{"name": "Rita", "address": "1 Main Street", "email": "rita@example.org", "work": "A song", "right": "Mine", "channel": "mara",
		"claim": "Played", "date": "2026-01-01", "time": "10:00", "timeZone": "UTC", "noDemand": true, "proof": {"salt": "", "challenge": "", "number": 0, "signature": ""}}`
	send := s.SendCopyrightNotice
	expectAnswer(t, "without a proof", s.ask("", complete, send), http.StatusForbidden, "proof_invalid")
	// Which channels there are takes a proof to find out.
	expectAnswer(t, "an unknown channel without a proof", s.ask("", strings.Replace(complete, "mara", "nobody", 1), send), http.StatusForbidden, "proof_invalid")
	expectAnswer(t, "without a name", s.ask("", strings.Replace(complete, "Rita", "", 1), send), http.StatusBadRequest, "required")
	expectAnswer(t, "with a demand", s.ask("", strings.Replace(complete, "true", "false", 1), send), http.StatusBadRequest, "notice_demand")
	if list := s.noticeList(); list.Total != 0 || list.Notices == nil {
		t.Errorf("the list is %+v", list)
	}
}

func TestCopyrightNoticesOfTheOperator(t *testing.T) {
	s := newChannelSite(t, "mara")
	enter := func(name string) generated.CopyrightNoticeDetails {
		t.Helper()
		body := `{"name": "` + name + `", "email": "rita@example.org", "channel": "mara", "receivedAt": "` + time.Now().UTC().Format(time.RFC3339) + `", "text": "Stop"}`
		return readAnswer[generated.CopyrightNoticeDetails](t, s.ask("", body, s.EnterCopyrightNotice))
	}
	first := enter("First")
	second := enter("Second")
	if first.Owner == nil || first.Owner.Username != "mara" || first.Owner.AccountId == nil || first.EmailEnabled || first.IsNewerAccount {
		t.Errorf("the notice is %+v", first)
	}
	ask := func(id, body string, handle func(http.ResponseWriter, *http.Request, string)) generated.CopyrightNoticeDetails {
		t.Helper()
		return readAnswer[generated.CopyrightNoticeDetails](t, s.ask("", body, onChannel(id, handle)))
	}
	expectAnswer(t, "forwarding without a mail server", s.ask("", `{"byHand": false}`, onChannel(first.Notice.Id, s.ForwardCopyrightNotice)), http.StatusBadRequest, "email_failed")
	if done := ask(first.Notice.Id, `{"byHand": true}`, s.ForwardCopyrightNotice); done.Notice.State != "forwarded" || !done.Notice.Untold || done.ClaimantLetter == nil {
		t.Errorf("forwarded: %+v", done)
	}
	ask(second.Notice.Id, `{"reason": "No work", "tellClaimant": false}`, s.RefuseCopyrightNotice)
	third := enter("Third")

	order := []string{}
	for _, notice := range s.noticeList().Notices {
		order = append(order, notice.Claimant)
	}
	if want := []string{"Third", "First", "Second"}; !slices.Equal(order, want) {
		t.Errorf("the list is %q, want %q", order, want)
	}
	if open := readAnswer[generated.OpenCopyrightNotices](t, s.ask("", "", s.CountCopyrightNotices)); open.Open != 2 {
		t.Errorf("%d open", open.Open)
	}
	ask(first.Notice.Id, `{"byHand": true}`, s.TellCopyrightClaimant)
	ask(first.Notice.Id, "", s.KeepCopyrightNoticeForCourt)
	expectAnswer(t, "court again", s.ask("", "", onChannel(first.Notice.Id, s.KeepCopyrightNoticeForCourt)), http.StatusConflict, codeAlreadyHandled)
	expectAnswer(t, "an unknown one", s.ask("", "", onChannel("nothing", s.GetCopyrightNotice)), http.StatusNotFound, codeNotFound)

	fourth := enter("Fourth")
	spam := `{"ids": ["` + third.Notice.Id + `", "` + first.Notice.Id + `", "nothing", "` + fourth.Notice.Id + `"]}`
	if done := readAnswer[generated.CopyrightSpam](t, s.ask("", spam, s.MarkCopyrightNoticesAsSpam)); done.Count != 2 {
		t.Errorf("%d are spam", done.Count)
	}
	fifth := enter("Fifth")
	ask(fifth.Notice.Id, "", s.KeepCopyrightNoticeForCourt)
	expectAnswer(t, "a court case as spam", s.ask("", `{"ids": ["`+fifth.Notice.Id+`"]}`, s.MarkCopyrightNoticesAsSpam), http.StatusBadRequest, codeInvalid)
	many := `{"ids": ["a"` + strings.Repeat(`, "a"`, 100) + `]}`
	expectAnswer(t, "too many at once", s.ask("", many, s.MarkCopyrightNoticesAsSpam), http.StatusBadRequest, codeInvalid)

	want := []string{
		"copyright_court " + fifth.Notice.Reference, "copyright_entered " + fifth.Notice.Reference,
		"copyright_refused " + fourth.Notice.Reference + ": Spam", "copyright_refused " + third.Notice.Reference + ": Spam",
		"copyright_entered " + fourth.Notice.Reference,
		"copyright_court " + first.Notice.Reference, "copyright_told " + first.Notice.Reference, "copyright_entered " + third.Notice.Reference,
		"copyright_refused " + second.Notice.Reference + ": No work", "copyright_forwarded " + first.Notice.Reference,
		"copyright_entered " + second.Notice.Reference, "copyright_entered " + first.Notice.Reference,
	}
	if got := s.history(); !slices.Equal(got, want) {
		t.Errorf("the history is %q, want %q", got, want)
	}
}

func TestForwardedCopyrightNoticeIsInTheHistory(t *testing.T) {
	s := newChannelSite(t, "mara")
	body := `{"name": "Rita", "channel": "mara", "receivedAt": "` + time.Now().UTC().Format(time.RFC3339) + `", "text": "Stop"}`
	notice := readAnswer[generated.CopyrightNoticeDetails](t, s.ask("", body, s.EnterCopyrightNotice)).Notice
	// The notice can't be read again after it was forwarded.
	if _, err := s.ds.DB.Exec(`CREATE TRIGGER broken AFTER UPDATE OF state ON copyright_notices BEGIN UPDATE copyright_notices SET tell_claimant = 'maybe'; END`); err != nil {
		t.Fatal(err)
	}
	expectAnswer(t, "what comes after it", s.ask("", `{"byHand": true}`, onChannel(notice.Id, s.ForwardCopyrightNotice)), http.StatusInternalServerError, "unfinished")
	if got := s.history(); got[0] != "copyright_forwarded "+notice.Reference {
		t.Errorf("the history is %q", got)
	}
}
