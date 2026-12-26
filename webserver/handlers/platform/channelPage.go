package platform

import (
	"net/http"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const (
	latestBroadcasts = 10

	// When a stream is interrupted, everybody who watches asks for the page
	// every few seconds.
	sharedPageAge  = 2 * time.Second
	maxSharedPages = 2000
)

// sharedPage is what the database says about a channel, which is the same for
// everybody. Whether it is live is not in it: that is known without asking.
type sharedPage struct {
	channel    *models.Channel
	followers  int
	profile    channelrepository.Profile
	level      int
	broadcasts []models.Broadcast
}

func newSharedPages() *utils.RecentCache[string, *sharedPage] {
	return utils.NewRecentCache[string, *sharedPage](maxSharedPages, sharedPageAge, time.Now)
}

func (h *Handler) sharedPage(handle string) (*sharedPage, error) {
	return h.pages.Get(strings.ToLower(handle), func() (*sharedPage, error) {
		channel, err := h.Channels.ChannelByHandle(handle)
		if err != nil {
			return nil, err
		}
		listing, err := h.Channels.Describe(channel)
		if err != nil {
			return nil, err
		}
		profile, err := h.Channels.Profile(channel)
		if err != nil {
			return nil, err
		}
		broadcasts, err := h.BroadcastRepository.Ended(channel.ID, latestBroadcasts)
		return &sharedPage{
			channel:    channel,
			followers:  listing.Followers,
			profile:    profile,
			level:      h.Levels.Level(channel.AccountID),
			broadcasts: broadcasts,
		}, err
	})
}

// forgetPage makes a change of a channel visible at once.
func (h *Handler) forgetPage(channel *models.Channel) {
	h.pages.Forget(strings.ToLower(channel.Handle))
}

// GetChannel answers GET /channels/{handle}.
func (h *Handler) GetChannel(w http.ResponseWriter, r *http.Request, handle string) {
	if strings.EqualFold(handle, models.MainChannelHandle) {
		writeJSON(w, http.StatusOK, h.ownChannelPage())
		return
	}
	shared, err := h.sharedPage(handle)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	page := h.channelPage(shared)
	if account, _ := h.Accounts.Authenticate(r); account != nil {
		if page.Viewer, err = h.viewerOf(shared.channel.ID, account.ID); err != nil {
			writeChannelError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, page)
}

// channelPage returns a page of its own for each request.
func (h *Handler) channelPage(shared *sharedPage) *generated.ChannelPage {
	channel := shared.channel
	listing := channels.Listing{Channel: *channel, Followers: shared.followers}
	if live, isLive := h.Broadcasts.LiveChannel(channel.ID); isLive {
		listing.Live = &live
	}
	page := &generated.ChannelPage{
		Channel:    h.toCards([]channels.Listing{listing})[0],
		BannerUrl:  mediaURL("banners", shared.profile.Banner),
		Bio:        shared.profile.Bio,
		Links:      toSocialLinks(shared.profile.Links),
		CreatedAt:  channel.CreatedAt,
		Level:      shared.level,
		Chat:       toChatRules(channel.Chat),
		Broadcasts: toBroadcasts(shared.broadcasts),
	}
	if listing.Live != nil {
		playback := playbackURL(channel.ID)
		page.PlaybackUrl = &playback
		page.Reconnecting = listing.Live.Reconnecting
	}
	return page
}

// ownChannelPage returns the page of the server's own channel.
func (h *Handler) ownChannelPage() *generated.ChannelPage {
	listing := h.ownChannel()
	chat := models.DefaultChatSettings()
	if !h.ConfigRepository.GetChatSpamProtectionEnabled() {
		chat.Protection = models.ChatProtectionOff
	}
	page := &generated.ChannelPage{
		Channel:    h.toCard(listing),
		Bio:        h.ConfigRepository.GetServerSummary(),
		Links:      toSocialLinks(h.ConfigRepository.GetSocialHandles()),
		Level:      1,
		Chat:       toChatRules(chat),
		Broadcasts: []generated.Broadcast{},
	}
	if created, err := h.ConfigRepository.GetServerInitTime(); err == nil && created != nil {
		page.CreatedAt = created.Time.UTC()
	}
	if listing.Live != nil {
		playback := playbackURL(models.MainChannelID)
		page.PlaybackUrl = &playback
		page.Reconnecting = listing.Live.Reconnecting
	}
	return page
}

func toSocialLinks(handles []models.SocialHandle) []generated.SocialLink {
	links := make([]generated.SocialLink, 0, len(handles))
	for _, handle := range handles {
		links = append(links, generated.SocialLink{Platform: handle.Platform, Url: handle.URL})
	}
	return links
}
