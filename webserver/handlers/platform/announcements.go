package platform

import (
	"crypto/rand"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/announcementrepository"
	"github.com/Anthonysu798/djl-stream/services/announcements"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const maxNoticeRunes = 300

// GetAnnouncements answers GET /admin/platform/announcements.
func (h *Handler) GetAnnouncements(w http.ResponseWriter, r *http.Request) {
	audience, err := h.Announcements.Audience()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	latest, err := h.Announcements.Latest()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.AnnouncementList{
		Audience:      generated.AnnouncementAudience{Active: audience.Active, Suspended: audience.Suspended, Unconfirmed: audience.Unconfirmed},
		EmailEnabled:  h.Mailer.Enabled(),
		Announcements: convert(latest, toAnnouncement),
	})
}

// StartAnnouncement answers POST /admin/platform/announcements.
func (h *Handler) StartAnnouncement(w http.ResponseWriter, r *http.Request) {
	var request generated.StartAnnouncementJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	announcement, err := h.Announcements.Begin(announcementrepository.Draft{
		Subject: request.Subject, Body: request.Body, IncludeSuspended: request.IncludeSuspended, PerHour: request.PerHour, PerDay: request.PerDay,
	})
	h.answerAnnouncement(w, r, http.StatusCreated, models.ActionAnnouncementStarted, announcement, err)
}

// TestAnnouncement answers POST /admin/platform/announcements/test.
func (h *Handler) TestAnnouncement(w http.ResponseWriter, r *http.Request) {
	var request generated.TestAnnouncementJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	err := h.Announcements.Test(strings.TrimSpace(request.To), request.Subject, request.Body)
	var problem *announcements.Problem
	switch {
	case err == nil:
		writeDone(w)
	case errors.As(err, &problem), errors.Is(err, mailer.ErrNotConfigured), errors.Is(err, mailer.ErrAddress):
		writeAnnouncementError(w, err)
	default:
		writeEmailFailed(w, err)
	}
}

// StopAnnouncement answers POST /admin/platform/announcements/{announcementId}/stop.
func (h *Handler) StopAnnouncement(w http.ResponseWriter, r *http.Request, announcementId string) {
	announcement, err := h.Announcements.Halt(announcementId)
	h.answerAnnouncement(w, r, http.StatusOK, models.ActionAnnouncementStopped, announcement, err)
}

// ResumeAnnouncement answers POST /admin/platform/announcements/{announcementId}/resume.
func (h *Handler) ResumeAnnouncement(w http.ResponseWriter, r *http.Request, announcementId string) {
	var request generated.ResumeAnnouncementJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	announcement, err := h.Announcements.Resume(announcementId, request.PerHour, request.PerDay)
	h.answerAnnouncement(w, r, http.StatusOK, models.ActionAnnouncementResumed, announcement, err)
}

// answerAnnouncement answers what changed an announcement, and writes that down.
func (h *Handler) answerAnnouncement(w http.ResponseWriter, r *http.Request, status int, action models.AdminActionKind, announcement *announcementrepository.Announcement, err error) {
	if err != nil {
		writeAnnouncementError(w, err)
		return
	}
	h.noteAction(r, action, "", announcement.Subject)
	writeJSON(w, status, toAnnouncement(*announcement))
}

func writeAnnouncementError(w http.ResponseWriter, err error) {
	var problem *announcements.Problem
	switch {
	case errors.As(err, &problem):
		writeError(w, http.StatusBadRequest, codeInvalid, problem.Message, problem.Field)
	case errors.Is(err, announcementrepository.ErrNotFound):
		writeError(w, http.StatusNotFound, codeNotFound, "There is no such announcement.", "")
	case errors.Is(err, announcementrepository.ErrBusy):
		writeError(w, http.StatusConflict, codeInvalid, "Another announcement is being sent. Wait for it, or stop it first.", "")
	case errors.Is(err, announcementrepository.ErrOver):
		writeError(w, http.StatusConflict, codeInvalid, "The list of people was deleted. Write a new announcement.", "")
	case errors.Is(err, mailer.ErrNotConfigured):
		writeError(w, http.StatusBadRequest, codeForbidden, "Enter an SMTP server and a sender first.", "")
	case errors.Is(err, mailer.ErrAddress):
		writeError(w, http.StatusBadRequest, "email_invalid", "This is not an email address.", "to")
	default:
		writeInternalError(w, err)
	}
}

func toAnnouncement(announcement announcementrepository.Announcement) generated.Announcement {
	return generated.Announcement{
		Id:               announcement.ID,
		Subject:          announcement.Subject,
		Body:             announcement.Body,
		IncludeSuspended: announcement.IncludeSuspended,
		PerHour:          announcement.PerHour,
		PerDay:           announcement.PerDay,
		State:            generated.AnnouncementState(announcement.State),
		Problem:          announcement.Problem,
		CreatedAt:        announcement.CreatedAt,
		EndedAt:          announcement.EndedAt,
		PausedUntil:      announcement.PausedUntil,
		IsOver:           announcement.Over,
		Waiting:          announcement.Waiting,
		Sent:             announcement.Sent,
		Failed:           announcement.Failed,
		Unsure:           announcement.Unsure,
		Failures: convert(announcement.Failures, func(failure announcementrepository.Failure) generated.AnnouncementFailure {
			return generated.AnnouncementFailure{Username: failure.Username, Reason: failure.Reason, Unsure: failure.Unsure}
		}),
	}
}

// GetSiteNotice answers GET /admin/platform/notice.
func (h *Handler) GetSiteNotice(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toNoticeSettings(h.ConfigRepository.GetSiteNotice()))
}

// UpdateSiteNotice answers PUT /admin/platform/notice.
func (h *Handler) UpdateSiteNotice(w http.ResponseWriter, r *http.Request) {
	var request generated.UpdateSiteNoticeJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	notice := models.SiteNotice{Text: strings.TrimSpace(request.Text), LinkURL: strings.TrimSpace(request.LinkUrl), Until: request.Until}
	if utf8.RuneCountInString(notice.Text) > maxNoticeRunes || strings.ContainsFunc(notice.Text, isControl) {
		writeError(w, http.StatusBadRequest, codeInvalid, "Enter one line with at most 300 characters.", "text")
		return
	}
	if notice.LinkURL != "" && !isNoticeLink(notice.LinkURL) {
		writeError(w, http.StatusBadRequest, codeInvalid, "Enter an address that begins with https:// or a path such as /legal/terms/.", "linkUrl")
		return
	}
	if notice.Until != nil && notice.Text != "" && !time.Now().Before(*notice.Until) {
		writeError(w, http.StatusBadRequest, codeInvalid, "Choose a day that is not over.", "until")
		return
	}

	// Who closed the notice sees it again only when it says something else.
	before := h.ConfigRepository.GetSiteNotice()
	if notice.ID = before.ID; notice.Text != before.Text || notice.LinkURL != before.LinkURL {
		notice.ID = rand.Text()
	}
	if err := h.ConfigRepository.SetSiteNotice(notice); err != nil {
		writeInternalError(w, err)
		return
	}
	h.noteAction(r, models.ActionNoticeChanged, "", notice.Text)
	writeJSON(w, http.StatusOK, toNoticeSettings(notice))
}

// isNoticeLink refuses paths that a browser takes for another site.
func isNoticeLink(address string) bool {
	link, err := url.Parse(address)
	if err != nil || len(address) > maxSettingLength || strings.ContainsFunc(address, isControl) || strings.Contains(address, `\`) {
		return false
	}
	if link.Scheme == "https" {
		return link.Host != ""
	}
	return link.Scheme == "" && link.Host == "" && strings.HasPrefix(address, "/") && !strings.HasPrefix(address, "//")
}

func toNoticeSettings(notice models.SiteNotice) generated.SiteNoticeSettings {
	return generated.SiteNoticeSettings{Text: notice.Text, LinkUrl: notice.LinkURL, Until: notice.Until}
}

// noticeNow returns what visitors get to see, or nil.
func (h *Handler) noticeNow() *generated.SiteNotice {
	notice := h.ConfigRepository.GetSiteNotice()
	if !notice.Shows(time.Now()) {
		return nil
	}
	shown := &generated.SiteNotice{Id: notice.ID, Text: notice.Text}
	if notice.LinkURL != "" {
		shown.LinkUrl = &notice.LinkURL
	}
	return shown
}
