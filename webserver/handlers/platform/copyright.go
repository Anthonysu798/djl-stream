package platform

import (
	"errors"
	"net/http"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/copyright"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const (
	noticesPerPage = 25

	codeAlreadyHandled = "already_handled"
)

// SendCopyrightNotice answers POST /copyright-notices. The answer says nothing about
// the owner of the channel.
func (h *Handler) SendCopyrightNotice(w http.ResponseWriter, r *http.Request) {
	var request generated.SendCopyrightNoticeJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	reference, err := h.Copyright.Submit(r, copyright.Form{
		Name:        request.Name,
		Address:     request.Address,
		Email:       request.Email,
		Work:        request.Work,
		WorkLink:    valueOf(request.WorkLink),
		Right:       request.Right,
		Channel:     request.Channel,
		ChannelGone: request.ChannelGone != nil && *request.ChannelGone,
		Claim:       request.Claim,
		Date:        request.Date,
		Time:        request.Time,
		TimeZone:    request.TimeZone,
		NoDemand:    request.NoDemand,
		Website:     valueOf(request.Website),
		Proof:       toSolution(request.Proof),
	})
	if err != nil {
		writeCopyrightError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, generated.CopyrightNoticeReceipt{Reference: reference})
}

// GetCopyrightNotices answers GET /admin/platform/copyright-notices.
func (h *Handler) GetCopyrightNotices(w http.ResponseWriter, _ *http.Request, params generated.GetCopyrightNoticesParams) {
	offset, limit := pageOf(params.Offset, params.Limit, noticesPerPage, maxPerPage)
	notices, total, err := h.Copyright.Notices(offset, limit)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	answer := generated.CopyrightNoticeList{Total: total, Notices: make([]generated.CopyrightNotice, 0, len(notices))}
	for i := range notices {
		answer.Notices = append(answer.Notices, toCopyrightNotice(&notices[i]))
	}
	writeJSON(w, http.StatusOK, answer)
}

// CountCopyrightNotices answers GET /admin/platform/copyright-notices/count.
func (h *Handler) CountCopyrightNotices(w http.ResponseWriter, _ *http.Request) {
	open, err := h.Copyright.CountOpen()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.OpenCopyrightNotices{Open: open})
}

// EnterCopyrightNotice answers POST /admin/platform/copyright-notices.
func (h *Handler) EnterCopyrightNotice(w http.ResponseWriter, r *http.Request) {
	var request generated.EnterCopyrightNoticeJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	details, err := h.Copyright.Enter(r, copyright.Entry{
		Name:        request.Name,
		Email:       valueOf(request.Email),
		Channel:     request.Channel,
		ChannelGone: request.ChannelGone != nil && *request.ChannelGone,
		ReceivedAt:  request.ReceivedAt,
		Text:        request.Text,
	})
	h.answerCopyrightNotice(w, r, models.ActionCopyrightEntered, details, err)
}

// MarkCopyrightNoticesAsSpam answers POST /admin/platform/copyright-notices/spam.
func (h *Handler) MarkCopyrightNoticesAsSpam(w http.ResponseWriter, r *http.Request) {
	var request generated.MarkCopyrightNoticesAsSpamJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	done, err := h.Copyright.Spam(request.Ids)
	for i := range done {
		h.noteCopyrightAction(r, models.ActionCopyrightRefused, &done[i])
	}
	if err != nil {
		writeCopyrightError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.CopyrightSpam{Count: len(done)})
}

// GetCopyrightNotice answers GET /admin/platform/copyright-notices/{noticeId}.
func (h *Handler) GetCopyrightNotice(w http.ResponseWriter, _ *http.Request, noticeId string) {
	details, err := h.Copyright.Notice(noticeId)
	if err != nil {
		writeCopyrightError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCopyrightNoticeDetails(details))
}

// ForwardCopyrightNotice answers POST /admin/platform/copyright-notices/{noticeId}/forward.
func (h *Handler) ForwardCopyrightNotice(w http.ResponseWriter, r *http.Request, noticeId string) {
	var request generated.ForwardCopyrightNoticeJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	details, err := h.Copyright.Forward(noticeId, request.ByHand)
	h.answerCopyrightNotice(w, r, models.ActionCopyrightForwarded, details, err)
}

// RefuseCopyrightNotice answers POST /admin/platform/copyright-notices/{noticeId}/refuse.
func (h *Handler) RefuseCopyrightNotice(w http.ResponseWriter, r *http.Request, noticeId string) {
	var request generated.RefuseCopyrightNoticeJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	details, err := h.Copyright.Refuse(noticeId, request.Reason, request.TellClaimant)
	h.answerCopyrightNotice(w, r, models.ActionCopyrightRefused, details, err)
}

// TellCopyrightClaimant answers POST /admin/platform/copyright-notices/{noticeId}/tell.
func (h *Handler) TellCopyrightClaimant(w http.ResponseWriter, r *http.Request, noticeId string) {
	var request generated.TellCopyrightClaimantJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	details, err := h.Copyright.Tell(noticeId, request.ByHand)
	h.answerCopyrightNotice(w, r, models.ActionCopyrightTold, details, err)
}

// KeepCopyrightNoticeForCourt answers POST /admin/platform/copyright-notices/{noticeId}/court.
func (h *Handler) KeepCopyrightNoticeForCourt(w http.ResponseWriter, r *http.Request, noticeId string) {
	details, err := h.Copyright.Court(noticeId)
	h.answerCopyrightNotice(w, r, models.ActionCopyrightCourt, details, err)
}

// answerCopyrightNotice answers with a notice after the operator did something with
// it, and writes that down, also when only something after it failed.
func (h *Handler) answerCopyrightNotice(w http.ResponseWriter, r *http.Request, action models.AdminActionKind, details *copyright.Details, err error) {
	var unfinished *copyright.UnfinishedError
	if errors.As(err, &unfinished) {
		h.noteCopyrightAction(r, action, &unfinished.Notice)
	}
	if err != nil {
		writeCopyrightError(w, err)
		return
	}
	h.noteCopyrightAction(r, action, &details.CopyrightNotice)
	writeJSON(w, http.StatusOK, toCopyrightNoticeDetails(details))
}

// noteCopyrightAction leaves out the name of the claimant.
func (h *Handler) noteCopyrightAction(r *http.Request, action models.AdminActionKind, notice *models.CopyrightNotice) {
	note := notice.Reference
	if action == models.ActionCopyrightRefused {
		note += ": " + notice.Reason
	}
	h.noteAction(r, action, notice.Channel, note)
}

func toCopyrightNotice(notice *models.CopyrightNotice) generated.CopyrightNotice {
	return generated.CopyrightNotice{
		Id:            notice.ID,
		Reference:     notice.Reference,
		Source:        generated.CopyrightNoticeSource(notice.Source),
		ReceivedAt:    notice.ReceivedAt,
		Claimant:      notice.Claimant,
		ClaimantEmail: notice.ClaimantEmail,
		Channel:       notice.Channel,
		State:         generated.CopyrightNoticeState(notice.State),
		HandledAt:     notice.HandledAt,
		Untold:        notice.Untold(),
		ToldAt:        notice.ToldAt,
		CourtAt:       notice.CourtAt,
		KeepUntil:     notice.KeepUntil,
	}
}

func toCopyrightNoticeDetails(details *copyright.Details) generated.CopyrightNoticeDetails {
	answer := generated.CopyrightNoticeDetails{
		Notice:         toCopyrightNotice(&details.CopyrightNotice),
		Text:           details.Content,
		Reason:         details.Reason,
		OwnerLetter:    toCopyrightLetter(details.OwnerLetter),
		ClaimantLetter: toCopyrightLetter(details.ClaimantLetter),
		EmailEnabled:   details.CanSendEmail,
	}
	if owner := details.Owner; owner != nil {
		answer.Owner = &generated.CopyrightNoticeOwner{SignedUpAt: owner.SignedUpAt, Username: owner.Username}
		if owner.AccountID != "" {
			answer.Owner.AccountId = &owner.AccountID
		}
		answer.IsNewerAccount = details.HappenedAt != nil && owner.SignedUpAt.After(*details.HappenedAt)
	}
	if details.MailProblem != "" {
		answer.MailProblem = &details.MailProblem
	}
	return answer
}

func toCopyrightLetter(letter *copyright.Letter) *generated.CopyrightLetter {
	if letter == nil {
		return nil
	}
	return &generated.CopyrightLetter{To: letter.To, Subject: letter.Subject, Body: letter.Body}
}

func writeCopyrightError(w http.ResponseWriter, err error) {
	var mail *copyright.MailError
	var unfinished *copyright.UnfinishedError
	switch {
	case errors.As(err, &unfinished):
		log.Errorln("something about a copyright notice was only done in part:", err)
		writeError(w, http.StatusInternalServerError, "unfinished", unfinished.Left, "")
	case errors.Is(err, copyright.ErrTooManyAtOnce):
		writeError(w, http.StatusBadRequest, codeInvalid, "Choose 100 notices at most.", "ids")
	case errors.As(err, &mail):
		writeEmailFailed(w, mail)
	case errors.Is(err, copyright.ErrNotFound):
		writeError(w, http.StatusNotFound, codeNotFound, "There is no such notice.", "")
	case errors.Is(err, copyright.ErrHandled), errors.Is(err, copyright.ErrNothingToTell):
		writeError(w, http.StatusConflict, codeAlreadyHandled, "This was done already.", "")
	case errors.Is(err, copyright.ErrInCourt):
		writeError(w, http.StatusBadRequest, codeInvalid, "A notice about a court case can't be spam, because the court can ask for it. Nothing was thrown out.", "")
	case errors.Is(err, copyright.ErrCourtTooLate):
		writeError(w, http.StatusBadRequest, codeInvalid, "The 6 months from the day the notice came are over. The law only wants it kept for a year when the sender tells you about the court case within them.", "")
	case errors.Is(err, copyright.ErrNoOwner):
		writeError(w, http.StatusConflict, "no_owner", "Nobody is known who had this channel.", "")
	default:
		writeAccountError(w, err)
	}
}
