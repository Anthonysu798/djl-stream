package platform

import (
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const normalStatsDays = 30

// GetCreatorChannel answers GET /creator/channel.
func (h *Handler) GetCreatorChannel(w http.ResponseWriter, r *http.Request) {
	if channel := h.requireOwnChannel(w, r); channel != nil {
		writeJSON(w, http.StatusOK, toCreatorChannel(channel))
	}
}

// UpdateCreatorChannel answers PUT /creator/channel.
func (h *Handler) UpdateCreatorChannel(w http.ResponseWriter, r *http.Request) {
	channel := h.requireOwnChannel(w, r)
	if channel == nil {
		return
	}
	var details generated.CreatorChannel
	if !decode(w, r, &details) {
		return
	}
	changed, err := h.Channels.SetDetails(channel.ID, channels.Details{
		Title:         details.Title,
		CategorySlug:  details.CategorySlug,
		Language:      details.Language,
		Tags:          details.Tags,
		Mature:        details.Mature,
		SearchEngines: details.SearchEngines,
	})
	if err != nil {
		writeChannelError(w, err)
		return
	}
	h.forgetPage(changed)
	writeJSON(w, http.StatusOK, toCreatorChannel(changed))
}

func toCreatorChannel(channel *models.Channel) generated.CreatorChannel {
	answer := generated.CreatorChannel{
		Title:         channel.Title,
		Language:      channel.Language,
		Tags:          channel.Tags,
		Mature:        channel.Mature,
		SearchEngines: &channel.SearchEngines,
	}
	if channel.Category != nil {
		answer.CategorySlug = channel.Category.Slug
	}
	return answer
}

// GetCreatorStreamKey answers GET /creator/streamkey.
func (h *Handler) GetCreatorStreamKey(w http.ResponseWriter, r *http.Request) {
	h.answerWithStreamKey(w, r, h.Channels.StreamKey)
}

// ResetCreatorStreamKey answers POST /creator/streamkey.
func (h *Handler) ResetCreatorStreamKey(w http.ResponseWriter, r *http.Request) {
	h.answerWithStreamKey(w, r, h.Channels.ResetStreamKey)
}

func (h *Handler) answerWithStreamKey(w http.ResponseWriter, r *http.Request, get func(channelID string) (string, error)) {
	channel := h.requireOwnChannel(w, r)
	if channel == nil {
		return
	}
	if !channel.EmailVerified {
		writeError(w, http.StatusForbidden, codeEmailUnverified, "Confirm your email address before you stream.", "")
		return
	}
	key, err := get(channel.ID)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.StreamKeyDetails{ServerUrl: h.streamServerURL(r), StreamKey: key})
}

// streamServerURL returns the address that broadcasting software connects to.
func (h *Handler) streamServerURL(r *http.Request) string {
	if address := h.ConfigRepository.GetPlatformSettings().StreamServerURL; address != "" {
		return address
	}
	host := (&url.URL{Host: r.Host}).Hostname()
	return "rtmp://" + net.JoinHostPort(host, strconv.Itoa(h.ConfigRepository.GetRTMPPortNumber())) + "/live"
}

// GetCreatorStats answers GET /creator/stats.
func (h *Handler) GetCreatorStats(w http.ResponseWriter, r *http.Request, params generated.GetCreatorStatsParams) {
	channel := h.requireOwnChannel(w, r)
	if channel == nil {
		return
	}
	days := normalStatsDays
	if params.Days != nil {
		days = *params.Days
	}
	if days != 7 && days != 30 && days != 90 {
		writeError(w, http.StatusBadRequest, codeInvalid, "Statistics are for 7, 30 or 90 days.", "days")
		return
	}

	stats := newChannelStats(time.Now(), days)
	newFollowers, err := h.Channels.NewFollowers(channel.ID, stats.start)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	broadcasts, err := h.BroadcastRepository.Since(channel.ID, stats.start.Add(-longestBroadcast))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	listing, err := h.Channels.Describe(channel)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	answer := stats.summarize(broadcasts, newFollowers)
	answer.FollowerCount = listing.Followers
	writeJSON(w, http.StatusOK, answer)
}

// GetCreatorFollowers answers GET /creator/followers.
func (h *Handler) GetCreatorFollowers(w http.ResponseWriter, r *http.Request, params generated.GetCreatorFollowersParams) {
	channel := h.requireOwnChannel(w, r)
	if channel == nil {
		return
	}
	offset, limit := pageOf(params.Offset, params.Limit, peoplePerPage, maxPeoplePerPage)
	people, total, err := h.Channels.Followers(channel.ID, offset, limit)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPeople(people, total))
}
