package channels

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
)

const (
	maxTitleLength = 140
	maxTags        = 5
	maxTagLength   = 25

	maxSlowModeSeconds      = 600
	maxFollowersOnlyMinutes = 90 * 24 * 60
	maxAccountAgeMinutes    = 365 * 24 * 60
	maxMinLevel             = 100
	maxBlockedWords         = 500
	maxBlockedWordLength    = 50
	maxRulesLength          = 500
)

// Details are what the owner of a channel says about it.
type Details struct {
	Title        string
	CategorySlug string
	Language     string
	Tags         []string
	Mature       bool
	// SearchEngines is whether search engines may show the channel, or nil to
	// leave it as it is.
	SearchEngines *bool
}

// SetDetails checks and saves the details of a channel, and returns the channel
// with them.
func (s *Service) SetDetails(channelID string, details Details) (*models.Channel, error) {
	title := cleanLine(details.Title)
	if isLongerThan(title, maxTitleLength) {
		return nil, &InvalidError{Field: "title", Message: fmt.Sprintf("The title can have up to %d characters.", maxTitleLength)}
	}
	language, ok := normalizeLanguage(details.Language)
	if !ok {
		return nil, &InvalidError{Field: "language", Message: "This is not a language."}
	}
	tags, err := checkTags(details.Tags)
	if err != nil {
		return nil, err
	}

	categoryID := ""
	if details.CategorySlug != "" {
		category, err := s.repository.CategoryBySlug(details.CategorySlug)
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, &InvalidError{Field: "categorySlug", Message: "There is no such category."}
		}
		if err != nil {
			return nil, err
		}
		categoryID = category.ID
	}

	if err := s.repository.SetDetails(channelID, channelrepository.Details{
		Title:         title,
		CategoryID:    categoryID,
		Language:      language,
		Tags:          tags,
		Mature:        details.Mature,
		SearchEngines: details.SearchEngines,
	}); err != nil {
		return nil, err
	}
	if _, isLive := s.live.LiveChannel(channelID); isLive {
		s.directory.forget()
	}
	return s.ChannelByID(channelID)
}

func checkTags(tags []string) ([]string, error) {
	cleaned, ok := cleanList(tags, maxTagLength)
	if !ok {
		return nil, &InvalidError{Field: "tags", Message: fmt.Sprintf("A tag has 1 to %d characters.", maxTagLength)}
	}
	if len(cleaned) > maxTags {
		return nil, &InvalidError{Field: "tags", Message: fmt.Sprintf("A channel can have up to %d tags.", maxTags)}
	}
	return cleaned, nil
}

// cleanList cleans every text of a list and leaves out what is there twice. It
// is false when one is empty or longer than maxLength.
func cleanList(texts []string, maxLength int) (list []string, ok bool) {
	list = make([]string, 0, len(texts))
	seen := make(map[string]bool, len(texts))
	for _, text := range texts {
		text = cleanLine(text)
		if text == "" || isLongerThan(text, maxLength) {
			return nil, false
		}
		if key := strings.ToLower(text); !seen[key] {
			seen[key] = true
			list = append(list, text)
		}
	}
	return list, true
}

// SetChatSettings checks and saves the chat rules of a channel for its owner or
// a moderator, and returns them as they are now.
func (s *Service) SetChatSettings(channelID, actorID string, settings models.ChatSettings) (models.ChatSettings, error) {
	if _, err := s.requireModerator(channelID, actorID); err != nil {
		return settings, err
	}
	if err := checkLimits(settings); err != nil {
		return settings, err
	}

	settings.Rules = cleanText(settings.Rules)
	if isLongerThan(settings.Rules, maxRulesLength) {
		return settings, &InvalidError{Field: "rules", Message: fmt.Sprintf("The rules can have up to %d characters.", maxRulesLength)}
	}
	if len(settings.BlockedWords) > maxBlockedWords {
		return settings, &InvalidError{Field: "blockedWords", Message: fmt.Sprintf("A channel can block up to %d words.", maxBlockedWords)}
	}
	words, ok := cleanList(settings.BlockedWords, maxBlockedWordLength)
	if !ok {
		return settings, &InvalidError{Field: "blockedWords", Message: fmt.Sprintf("A blocked word has 1 to %d characters.", maxBlockedWordLength)}
	}
	settings.BlockedWords = words
	return settings, s.repository.SetChatSettings(channelID, settings)
}

func checkLimits(settings models.ChatSettings) error {
	switch settings.Protection {
	case models.ChatProtectionOff, models.ChatProtectionLow, models.ChatProtectionMedium, models.ChatProtectionHigh:
	default:
		return &InvalidError{Field: "protection", Message: "The protection is off, low, medium or high."}
	}
	for _, limit := range []struct {
		field           string
		value, min, max int
	}{
		{"slowModeSeconds", settings.SlowModeSeconds, 0, maxSlowModeSeconds},
		{"followersOnlyMinutes", settings.FollowersOnlyMinutes, models.FollowersOnlyOff, maxFollowersOnlyMinutes},
		{"minAccountAgeMinutes", settings.MinAccountAgeMinutes, 0, maxAccountAgeMinutes},
		{"minLevel", settings.MinLevel, 0, maxMinLevel},
	} {
		if limit.value < limit.min || limit.value > limit.max {
			return &InvalidError{Field: limit.field, Message: fmt.Sprintf("This has to be between %d and %d.", limit.min, limit.max)}
		}
	}
	return nil
}

// ChatSettings returns the chat rules of a channel for its owner or a
// moderator, who also see the blocked words.
func (s *Service) ChatSettings(channel *models.Channel, actorID string) (models.ChatSettings, error) {
	_, err := s.requireModerator(channel.ID, actorID)
	return channel.Chat, err
}

// StreamKey returns the stream key of a channel.
func (s *Service) StreamKey(channelID string) (string, error) {
	return s.repository.StreamKey(channelID)
}

// ResetStreamKey replaces the stream key of a channel and ends a stream that
// used the old one.
func (s *Service) ResetStreamKey(channelID string) (string, error) {
	if !s.keyResets.Allow(channelID) {
		return "", ErrTooMany
	}
	key := models.NewChannelStreamKey()
	if err := s.repository.SetStreamKey(channelID, key, models.HashChannelStreamKey(key)); err != nil {
		return "", err
	}
	s.live.End(channelID)
	s.directory.forget()
	return key, nil
}
