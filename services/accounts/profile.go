package accounts

import (
	"context"
	"errors"
	"net/http"
	"unicode/utf8"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/media"
)

// UpdateProfile replaces what everybody can read about an account.
func (s *Service) UpdateProfile(account *models.Account, bio string, links []models.SocialHandle) (*models.Account, error) {
	bio = cleanText(bio, true)
	if utf8.RuneCountInString(bio) > maxBioRunes {
		return nil, ErrBioInvalid
	}
	links, err := cleanLinks(links)
	if err != nil {
		return nil, err
	}
	if err := s.repository.SetProfile(account.ID, bio, links); err != nil {
		return nil, err
	}
	return s.repository.ByID(account.ID)
}

// UpdatePreferences changes the language and the theme. What is nil stays.
func (s *Service) UpdatePreferences(account *models.Account, language, theme *string) (*models.Account, error) {
	if language != nil {
		if err := checkLanguage(*language); err != nil {
			return nil, err
		}
	}
	if theme != nil && *theme != "" && *theme != "dark" && *theme != "light" {
		return nil, ErrThemeInvalid
	}
	if err := s.repository.SetPreferences(account.ID, language, theme); err != nil {
		return nil, err
	}
	return s.repository.ByID(account.ID)
}

// SetPicture replaces the avatar or the banner with the picture in a data URL.
// An empty one removes it.
func (s *Service) SetPicture(ctx context.Context, account *models.Account, kind media.Kind, dataURL string) (*models.Account, error) {
	file := ""
	if dataURL != "" {
		if !s.pictures.Allow(account.ID) {
			return nil, ErrTooManyAttempts
		}
		var err error
		switch file, err = s.media.Save(ctx, kind, dataURL); {
		case errors.Is(err, media.ErrTooLarge):
			return nil, ErrPictureTooLarge
		case errors.Is(err, media.ErrNotValid), errors.Is(err, media.ErrTooWide):
			return nil, ErrPictureInvalid
		case err != nil:
			return nil, err
		}
	}

	store := s.repository.SetAvatar
	if kind == media.Banners {
		store = s.repository.SetBanner
	}
	before, err := store(account.ID, file)
	if err != nil {
		s.media.Remove(kind, file)
		return nil, err
	}
	s.media.Remove(kind, before)
	changed, err := s.repository.ByID(account.ID)
	if err == nil && changed.SuspendedAt != nil {
		// That happened while the picture was on its way.
		s.media.Hide(kind, file)
	}
	return changed, err
}

// ClearProfile takes down the texts, links and pictures of an account and its
// channel, on behalf of the operator. It returns the account from before, so that
// the chats can be told.
func (s *Service) ClearProfile(accountID string) (*models.Account, error) {
	before, err := s.repository.ClearProfile(accountID)
	if err != nil {
		return nil, err
	}
	s.media.Remove(media.Avatars, before.Avatar)
	s.media.Remove(media.Banners, before.Banner)
	return before, nil
}

// MayExport returns ErrTooManyAttempts when somebody asks for a copy of their data
// too often.
func (s *Service) MayExport(account *models.Account) error {
	if !s.exports.Allow(account.ID) {
		return ErrTooManyAttempts
	}
	return nil
}

// Delete removes an account and everything that belongs to it, once its owner
// has confirmed that with the password. Ending the stream and the chat is up to
// the caller.
func (s *Service) Delete(r *http.Request, account *models.Account, password string) error {
	if err := s.confirmPassword(r.Context(), account, password); err != nil {
		return err
	}
	return s.Remove(account)
}

// Remove is Delete on behalf of the operator, who needs no password of the
// account.
func (s *Service) Remove(account *models.Account) error {
	last, err := s.repository.Delete(account)
	if err != nil {
		return err
	}
	s.media.Remove(media.Avatars, last.Avatar)
	s.media.Remove(media.Banners, last.Banner)
	return nil
}
