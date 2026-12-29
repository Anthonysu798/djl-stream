package platform

import (
	"errors"
	"net/http"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// Codes of errors that only channels answer with.
const (
	codeOwnChannel        = "own_channel"
	codeEmailUnverified   = "email_unverified"
	codeTooManyModerators = "too_many_moderators"
	codeMessageGone       = "message_gone"
)

// writeChannelError answers a request that the channels service refused.
func writeChannelError(w http.ResponseWriter, err error) {
	var invalid *channels.InvalidError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, codeInvalid, invalid.Message, invalid.Field)
	case errors.Is(err, channels.ErrOwnChannel):
		writeError(w, http.StatusBadRequest, codeOwnChannel, "This is your own channel.", "")
	case errors.Is(err, channels.ErrTooManyModerators):
		writeError(w, http.StatusBadRequest, codeTooManyModerators, "The channel can't have more moderators.", "")
	case errors.Is(err, channels.ErrNotAllowed), errors.Is(err, channels.ErrOwnMessage):
		writeError(w, http.StatusForbidden, codeForbidden, "You are not allowed to do this.", "")
	case errors.Is(err, channels.ErrTooMany):
		writeError(w, http.StatusTooManyRequests, codeTooMany, "Too many attempts. Try again later.", "")
	case errors.Is(err, channels.ErrMessageNotFound):
		writeError(w, http.StatusNotFound, codeMessageGone, "This message can't be reported anymore. It or the account of its author is gone.", "")
	case errors.Is(err, models.ErrChannelNotFound), errors.Is(err, models.ErrAccountNotFound),
		errors.Is(err, channels.ErrCategoryNotFound), errors.Is(err, channels.ErrReportNotFound):
		writeError(w, http.StatusNotFound, codeNotFound, "This does not exist.", "")
	default:
		writeInternalError(w, err)
	}
}

// accountAndChannel returns who sent the request and the channel at an address,
// or answers it and returns false. The server's own channel has no account, so
// it is not found here.
func (h *Handler) accountAndChannel(w http.ResponseWriter, r *http.Request, handle string) (*models.Account, *models.Channel, bool) {
	account := h.requireAccount(w, r)
	if account == nil {
		return nil, nil, false
	}
	channel, err := h.Channels.ChannelByHandle(handle)
	if err != nil {
		writeChannelError(w, err)
		return nil, nil, false
	}
	return account, channel, true
}

// ownChannel returns the server's own channel.
func (h *Handler) ownChannel() channels.Listing {
	settings := h.ConfigRepository
	return ownListing(h.Stream.GetStatus(), models.Channel{
		ID:     models.MainChannelID,
		Handle: models.MainChannelHandle,
		Title:  settings.GetStreamTitle(),
		Tags:   settings.GetServerMetadataTags(),
		Mature: settings.GetNSFW(),
	}, settings.GetHideViewerCount())
}

func ownListing(status models.Status, channel models.Channel, hideViewers bool) channels.Listing {
	if status.LastDisconnectTime != nil && status.LastDisconnectTime.Valid {
		channel.LastLiveAt = &status.LastDisconnectTime.Time
	}
	listing := channels.Listing{Channel: channel}
	if !status.Online {
		return listing
	}
	listing.Live = &models.LiveChannel{ChannelID: channel.ID, Viewers: status.ViewerCount, Reconnecting: status.Reconnecting, HasThumbnail: true}
	if hideViewers {
		listing.Live.Viewers = 0
	}
	if status.LastConnectTime != nil {
		listing.Live.StartedAt = status.LastConnectTime.Time
	}
	return listing
}

// listedOwnChannel returns the server's own channel, or nil while lists leave
// it out.
func (h *Handler) listedOwnChannel() *channels.Listing {
	if h.ConfigRepository.IsStreamPrivate() {
		return nil
	}
	if own := h.ownChannel(); own.Live != nil {
		return &own
	}
	return nil
}

func (h *Handler) toCards(listings []channels.Listing) []generated.ChannelCard {
	categories, err := h.Channels.Categories()
	if err != nil {
		// The channels are still right, only without what else is live.
		log.Errorln("unable to count what is live in the categories:", err)
	}
	counts := make(map[string]generated.Category, len(categories))
	for _, category := range categories {
		counts[category.Category.ID] = toCategory(category)
	}

	cards := make([]generated.ChannelCard, 0, len(listings))
	for _, listing := range listings {
		card := h.toCard(listing)
		if category := listing.Channel.Category; category != nil {
			if counted, exists := counts[category.ID]; exists {
				card.Category = &counted
			}
		}
		cards = append(cards, card)
	}
	return cards
}

func (h *Handler) toCard(listing channels.Listing) generated.ChannelCard {
	channel := listing.Channel
	card := generated.ChannelCard{
		Id:            channel.ID,
		Handle:        channel.Handle,
		Name:          channel.Handle,
		AvatarUrl:     mediaURL("avatars", channel.Avatar),
		Title:         channel.Title,
		Language:      channel.Language,
		Tags:          channel.Tags,
		Mature:        channel.Mature,
		LastLiveAt:    channel.LastLiveAt,
		FollowerCount: listing.Followers,
	}
	if card.Tags == nil {
		card.Tags = []string{}
	}
	if channel.Category != nil {
		card.Category = &generated.Category{Slug: channel.Category.Slug, Name: channel.Category.Name}
	}
	if card.LastLiveAt != nil {
		last := card.LastLiveAt.UTC()
		card.LastLiveAt = &last
	}
	if channel.ID == models.MainChannelID {
		logo := "/logo"
		card.Name, card.AvatarUrl = configrepository.PublicName(h.ConfigRepository), &logo
	}
	if listing.Live != nil {
		card.IsLive = true
		card.Viewers = listing.Live.Viewers
		if !listing.Live.StartedAt.IsZero() {
			started := listing.Live.StartedAt.UTC()
			card.StartedAt = &started
		}
		if listing.Live.HasThumbnail {
			thumbnail := thumbnailURL(channel.ID)
			card.ThumbnailUrl = &thumbnail
		}
	}
	return card
}

func thumbnailURL(channelID string) string {
	if channelID == models.MainChannelID {
		return "/thumbnail.jpg"
	}
	return "/media/channels/" + channelID + "/thumbnail.jpg"
}

func playbackURL(channelID string) string {
	if channelID == models.MainChannelID {
		return "/hls/stream.m3u8"
	}
	return "/hls/channels/" + channelID + "/stream.m3u8"
}

func toCategory(listing channels.CategoryListing) generated.Category {
	return generated.Category{
		Slug:     listing.Category.Slug,
		Name:     listing.Category.Name,
		Channels: listing.Channels,
		Viewers:  listing.Viewers,
	}
}

func toCategories(listings []channels.CategoryListing) []generated.Category {
	categories := make([]generated.Category, 0, len(listings))
	for _, listing := range listings {
		categories = append(categories, toCategory(listing))
	}
	return categories
}

func toBroadcasts(broadcasts []models.Broadcast) []generated.Broadcast {
	answer := make([]generated.Broadcast, 0, len(broadcasts))
	for _, broadcast := range broadcasts {
		item := generated.Broadcast{
			Id:             broadcast.ID,
			Title:          broadcast.Title,
			StartedAt:      broadcast.StartedAt,
			EndedAt:        broadcast.EndedAt,
			PeakViewers:    broadcast.PeakViewers,
			AverageViewers: broadcast.AverageViewers,
		}
		if broadcast.Category != nil {
			item.Category = &generated.Category{Slug: broadcast.Category.Slug, Name: broadcast.Category.Name}
		}
		answer = append(answer, item)
	}
	return answer
}

func toPeople(people []channels.Person, total int) generated.ChannelPeople {
	answer := generated.ChannelPeople{Total: total, People: make([]generated.ChannelPerson, 0, len(people))}
	for _, person := range people {
		item := generated.ChannelPerson{
			Username:  person.Username,
			AvatarUrl: mediaURL("avatars", person.Avatar),
			Level:     person.Level,
			Since:     person.Since,
			Until:     person.Until,
		}
		if person.Reason != "" {
			item.Reason = &person.Reason
		}
		answer.People = append(answer.People, item)
	}
	return answer
}

func toChatRules(settings models.ChatSettings) generated.ChatRules {
	return generated.ChatRules{
		Protection:           generated.ChatRulesProtection(settings.Protection),
		SlowModeSeconds:      settings.SlowModeSeconds,
		FollowersOnlyMinutes: settings.FollowersOnlyMinutes,
		MinAccountAgeMinutes: settings.MinAccountAgeMinutes,
		MinLevel:             settings.MinLevel,
		AllowLinks:           settings.AllowLinks,
		Rules:                settings.Rules,
	}
}

func toChatSettings(settings models.ChatSettings) generated.ChatSettings {
	answer := generated.ChatSettings{Rules: toChatRules(settings), BlockedWords: settings.BlockedWords}
	if answer.BlockedWords == nil {
		answer.BlockedWords = []string{}
	}
	return answer
}

func fromChatSettings(settings generated.ChatSettings) models.ChatSettings {
	return models.ChatSettings{
		Protection:           models.ChatProtection(settings.Rules.Protection),
		SlowModeSeconds:      settings.Rules.SlowModeSeconds,
		FollowersOnlyMinutes: settings.Rules.FollowersOnlyMinutes,
		MinAccountAgeMinutes: settings.Rules.MinAccountAgeMinutes,
		MinLevel:             settings.Rules.MinLevel,
		AllowLinks:           settings.Rules.AllowLinks,
		BlockedWords:         settings.BlockedWords,
		Rules:                settings.Rules.Rules,
	}
}

// pageOf returns the part of a list that was asked for.
func pageOf(offset, limit *int, normal, highest int) (from, count int) {
	from, count = 0, normal
	if offset != nil {
		from = max(0, *offset)
	}
	if limit != nil && *limit > 0 {
		count = min(*limit, highest)
	}
	return from, count
}
