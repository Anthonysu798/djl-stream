package platform

import (
	"net/http"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const reportsPerPage = 25

// GetPlatformReports answers GET /admin/platform/reports.
func (h *Handler) GetPlatformReports(w http.ResponseWriter, _ *http.Request, params generated.GetPlatformReportsParams) {
	offset, limit := pageOf(params.Offset, params.Limit, reportsPerPage, maxPerPage)
	reports, total, err := h.Channels.OpenReports(offset, limit)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	answer := generated.ChannelReportList{Total: total, Reports: make([]generated.ChannelReport, 0, len(reports))}
	for _, report := range reports {
		answer.Reports = append(answer.Reports, generated.ChannelReport{
			Id:        report.ID,
			Channel:   report.Channel,
			AccountId: report.AccountID,
			Username:  report.Username,
			Suspended: report.Suspended,
			Reporter:  report.Reporter,
			Reason:    report.Reason,
			Details:   report.Details,
			CreatedAt: report.CreatedAt,
			Urgent:    report.Urgent,

			BroadcastTitle:     broadcastTitle(report),
			BroadcastStartedAt: report.BroadcastStartedAt,
			Message:            toReportedMessage(report.Message),
		})
	}
	writeJSON(w, http.StatusOK, answer)
}

// broadcastTitle is nil when the channel was not live.
func broadcastTitle(report channelrepository.Report) *string {
	if report.BroadcastStartedAt == nil {
		return nil
	}
	return &report.BroadcastTitle
}

func toReportedMessage(message *channelrepository.ReportedMessage) *generated.ReportedMessage {
	if message == nil {
		return nil
	}
	return &generated.ReportedMessage{Html: message.Body, SentAt: message.SentAt, Hidden: message.Hidden}
}

// CountPlatformReports answers GET /admin/platform/reports/count.
func (h *Handler) CountPlatformReports(w http.ResponseWriter, _ *http.Request) {
	total, urgent, err := h.Channels.CountOpenReports()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.OpenReports{Total: total, Urgent: urgent})
}

// ResolvePlatformReport answers POST /admin/platform/reports/{reportId}/resolve.
// It takes a note, or no body at all.
func (h *Handler) ResolvePlatformReport(w http.ResponseWriter, r *http.Request, reportId string) {
	var request generated.ResolvePlatformReportJSONRequestBody
	if r.ContentLength != 0 && !decode(w, r, &request) {
		return
	}
	note := valueOf(request.Note)
	username, changed, err := h.Channels.ResolveReport(reportId, note)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	if changed {
		h.noteAction(r, models.ActionReportResolved, username, note)
	}
	writeDone(w)
}

// SavePlatformCategory answers PUT /admin/platform/categories/{slug}.
func (h *Handler) SavePlatformCategory(w http.ResponseWriter, r *http.Request, slug string) {
	var category generated.SavePlatformCategoryJSONBody
	if !decode(w, r, &category) {
		return
	}
	saved, err := h.Channels.SaveCategory(slug, category.Name)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCategory(saved))
}

// DeletePlatformCategory answers DELETE /admin/platform/categories/{slug}.
func (h *Handler) DeletePlatformCategory(w http.ResponseWriter, r *http.Request, slug string) {
	if err := h.Channels.DeleteCategory(slug); err != nil {
		writeChannelError(w, err)
		return
	}
	writeDone(w)
}
