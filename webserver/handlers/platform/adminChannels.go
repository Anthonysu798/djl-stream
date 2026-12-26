package platform

import (
	"net/http"

	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// GetPlatformReports answers GET /admin/platform/reports.
func (h *Handler) GetPlatformReports(w http.ResponseWriter, r *http.Request) {
	reports, err := h.Channels.OpenReports()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	answer := make([]generated.ChannelReport, 0, len(reports))
	for _, report := range reports {
		answer = append(answer, generated.ChannelReport{
			Id:        report.ID,
			Channel:   report.Channel,
			AccountId: report.AccountID,
			Reporter:  report.Reporter,
			Reason:    report.Reason,
			Details:   report.Details,
			CreatedAt: report.CreatedAt,
		})
	}
	writeJSON(w, http.StatusOK, answer)
}

// ResolvePlatformReport answers POST /admin/platform/reports/{reportId}/resolve.
func (h *Handler) ResolvePlatformReport(w http.ResponseWriter, r *http.Request, reportId string) {
	if err := h.Channels.ResolveReport(reportId); err != nil {
		writeChannelError(w, err)
		return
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
