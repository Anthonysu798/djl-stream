package accounts

import (
	"errors"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/services/media"
)

// confirmWithin is how long somebody has to confirm the address after the mail
// server took the first email with a code. The privacy policy names it.
const confirmWithin = 30 * 24 * time.Hour

// confirmAltogether is for somebody who changes the address again and again before
// confirming one. Each gets confirmWithin until then.
const confirmAltogether = 90 * 24 * time.Hour

// confirmGrace makes the last day count as a whole, wherever the person is. They
// are told the day and not the hour.
const confirmGrace = 24 * time.Hour

// noteCodeSent starts the time to confirm an address once the mail server has taken
// an email with a code. While it takes none, nobody can confirm anything, so the time
// ends until it does again.
func (s *Service) noteCodeSent(account *models.Account, sent bool) {
	var err error
	if sent {
		err = s.repository.StartTimeToConfirm(account, confirmWithin, confirmAltogether)
	} else {
		err = s.repository.StopTimeToConfirm(account)
	}
	if err != nil {
		log.Errorln("unable to store whether a code was sent:", err)
	}
}

// ConfirmBy returns the day until which an account has to confirm its address, or nil
// for one that stays. That is if the server is on until then, and later otherwise.
func (s *Service) ConfirmBy(account *models.Account) *time.Time {
	if account.ConfirmBy == nil || s.EmailVerified(account) {
		return nil
	}
	siteTime, err := s.repository.SiteTime()
	if err != nil {
		log.Errorln("unable to read how long the site has been on:", err)
		return nil
	}
	day := time.Now().Add(*account.ConfirmBy - siteTime).UTC()
	return &day
}

// Unconfirmed returns the ids of up to limit accounts to delete because nobody
// confirmed their address in time. On a site without email there are none.
func (s *Service) Unconfirmed(siteTime time.Duration, limit int) ([]string, error) {
	if !s.EmailRequired() {
		return nil, nil
	}
	return s.repository.Unconfirmed(siteTime-confirmGrace, limit)
}

// RemoveUnconfirmed deletes one of them and returns it. When there is a reason to
// keep it by now, it returns nil. Closing its chats is up to the caller.
func (s *Service) RemoveUnconfirmed(id string, siteTime time.Duration) (*models.Account, error) {
	account, err := s.repository.ByID(id)
	if err == nil && s.EmailRequired() {
		account, err = s.repository.DeleteUnconfirmed(account, siteTime-confirmGrace)
	} else if err == nil {
		return nil, nil
	}
	if errors.Is(err, accountrepository.ErrAccountStays) || errors.Is(err, models.ErrAccountNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.media.Remove(media.Avatars, account.Avatar)
	s.media.Remove(media.Banners, account.Banner)
	return account, nil
}

// KeepWithoutEmail lets up to limit accounts stay for good if the site can't send
// emails, because nobody can confirm an address there. That holds even if it can
// again later. It returns how many there were.
func (s *Service) KeepWithoutEmail(limit int) (int, error) {
	if s.EmailRequired() {
		return 0, nil
	}
	return s.repository.KeepUnconfirmed(limit)
}

// RemoveRetired deletes up to limit entries that are left of accounts deleted
// before a time, and returns how many there were.
func (s *Service) RemoveRetired(before time.Time, limit int) (int, error) {
	return s.repository.DeleteRetiredUsers(before, limit)
}
