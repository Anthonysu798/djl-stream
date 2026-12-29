package platform

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const channelsPerPage = 24

// GetPlatformInfo answers GET /platform.
func (h *Handler) GetPlatformInfo(w http.ResponseWriter, r *http.Request) {
	streaming, watching, err := h.Channels.Totals(h.listedOwnChannel())
	if err != nil {
		writeInternalError(w, err)
		return
	}
	settings := h.ConfigRepository.GetPlatformSettings()
	writeJSON(w, http.StatusOK, generated.PlatformInfo{
		Name:         configrepository.PublicName(h.ConfigRepository),
		SignupsOpen:  settings.SignupsOpen,
		Operator:     toOperator(settings.Operator),
		EmailEnabled: h.Mailer.Enabled(),
		Streaming:    streaming,
		Watching:     watching,
		Notice:       h.noticeNow(),
	})
}

// GetChannels answers GET /channels.
func (h *Handler) GetChannels(w http.ResponseWriter, r *http.Request, params generated.GetChannelsParams) {
	if !h.Channels.AllowList(utils.RateLimitKeys(r)) {
		writeChannelError(w, channels.ErrTooMany)
		return
	}
	query := channels.Query{}
	if params.Sort != nil {
		if !params.Sort.Valid() {
			writeError(w, http.StatusBadRequest, codeInvalid, "Channels are sorted by viewers or recent.", "sort")
			return
		}
		query.Newest = *params.Sort == generated.Recent
	}
	if params.State != nil {
		if !params.State.Valid() {
			writeError(w, http.StatusBadRequest, codeInvalid, "The state is live or all.", "state")
			return
		}
		query.All = *params.State == generated.GetChannelsParamsStateAll
	}
	if params.Category != nil {
		query.CategorySlug = *params.Category
	}
	if params.Language != nil {
		query.Language = *params.Language
	}
	query.Offset, query.Limit = pageOf(params.Offset, params.Limit, channelsPerPage, channels.MaxListed)

	listings, total, err := h.Channels.List(query, h.listedOwnChannel())
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.ChannelList{Channels: h.toCards(listings), Total: total})
}

// SearchPlatform answers GET /search.
func (h *Handler) SearchPlatform(w http.ResponseWriter, r *http.Request, params generated.SearchPlatformParams) {
	if !h.Channels.AllowSearch(utils.RateLimitKeys(r)) {
		writeChannelError(w, channels.ErrTooMany)
		return
	}
	found, categories, err := h.Channels.Search(params.Q, h.listedOwnChannel())
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.PlatformSearchResults{Channels: h.toCards(found), Categories: toCategories(categories)})
}

// GetCategories answers GET /categories.
func (h *Handler) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.Channels.Categories()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCategories(categories))
}

// viewerOf returns what the signed-in person is to a channel.
func (h *Handler) viewerOf(channelID, accountID string) (generated.ChannelViewer, error) {
	relation, err := h.Channels.Relation(channelID, accountID)
	if err != nil {
		return generated.ChannelViewer{}, err
	}
	return generated.ChannelViewer{
		IsOwner:     relation.Role == models.ChatRoleOwner,
		IsModerator: relation.Role == models.ChatRoleModerator,
		IsFollowing: relation.FollowedAt != nil,
		FollowedAt:  relation.FollowedAt,
		IsBanned:    relation.Banned,
		BannedUntil: relation.BannedUntil,
	}, nil
}

// ReportChannel answers POST /channels/{handle}/report. Unlike elsewhere, this can
// be the server's own channel.
func (h *Handler) ReportChannel(w http.ResponseWriter, r *http.Request, handle string) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	channel, err := h.reportedChannel(handle)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	var report generated.ReportChannelJSONBody
	if !decode(w, r, &report) {
		return
	}
	if !report.Reason.Valid() {
		writeError(w, http.StatusBadRequest, codeInvalid, "This is not one of the reasons.", "reason")
		return
	}
	reason, details := string(report.Reason), valueOf(report.Details)
	if report.MessageId != nil {
		err = h.Channels.ReportMessage(account.ID, channel, *report.MessageId, reason, details)
	} else {
		err = h.Channels.Report(account.ID, channel, reason, details)
	}
	if errors.Is(err, channels.ErrOwnChannel) {
		// The code for one's own channel is about following it.
		err = channels.ErrNotAllowed
	}
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeDone(w)
}

func (h *Handler) reportedChannel(handle string) (*models.Channel, error) {
	if strings.EqualFold(handle, models.MainChannelHandle) {
		own := h.ownChannel()
		return &own.Channel, nil
	}
	return h.Channels.ChannelByHandle(handle)
}
