package accounts

import (
	"context"
	"errors"
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/utils"
)

// resetAnswerTime is how long a refused code takes, whether or not there is an
// account that it could belong to.
const resetAnswerTime = 400 * time.Millisecond

// ChangePassword replaces the password of somebody who is signed in. Every
// browser is signed out, and the one that sent the request gets a new session.
func (s *Service) ChangePassword(r *http.Request, account *models.Account, current, password string) (*SignedIn, error) {
	if err := checkPassword(password, account.Username, account.Email); err != nil {
		return nil, err
	}
	if err := s.confirmPassword(r.Context(), account, current); err != nil {
		if errors.Is(err, ErrWrongPassword) {
			return nil, &Problem{Code: ErrWrongPassword.Code, Field: "current", Message: ErrWrongPassword.Message}
		}
		return nil, err
	}
	return s.replacePassword(r, account, password, false)
}

// replacePassword stores a new password, starts over with sessions and tells the
// owner of the account.
func (s *Service) replacePassword(r *http.Request, account *models.Account, password string, emailProven bool) (*SignedIn, error) {
	hash, err := s.hash(r.Context(), s.known, password)
	if err != nil {
		return nil, err
	}
	if err := s.repository.SetPassword(account, hash, emailProven); err != nil {
		return nil, err
	}
	if account, err = s.repository.ByID(account.ID); err != nil {
		return nil, err
	}
	if s.mailer.Enabled() && account.EmailVerifiedAt != nil {
		s.send(account.Email, passwordChanged.to(account, facts{site: s.siteName()}))
	}
	return s.startSession(r, account, hash)
}

// ForgotPassword sends a code to choose a new password. It never says whether
// there is an account, and finds that out only after the answer.
func (s *Service) ForgotPassword(r *http.Request, typed string, proof botguard.Solution) error {
	if !s.mailer.Enabled() {
		return ErrNoEmail
	}
	email, err := parseEmail(typed)
	if err != nil {
		return err
	}
	if !allowAll(s.resets, utils.RateLimitKeys(r)) {
		return ErrTooManyAttempts
	}
	if err := s.checkProof(&proof); err != nil {
		return err
	}
	devices := cookiesOf(r, deviceCookie)
	s.background(func() { s.sendReset(email, devices) })
	return nil
}

// sendReset sends a code to an address, if there is an account with it. devices
// are the device cookies of the browser that asked.
func (s *Service) sendReset(to emailAddress, devices []string) {
	account, err := s.repository.ByEmailKey(to.key)
	if errors.Is(err, models.ErrAccountNotFound) {
		return
	}
	if err != nil {
		log.Errorln("unable to look up an account:", err)
		return
	}
	if account.SuspendedAt != nil {
		return
	}
	hash, err := s.repository.PasswordHash(account.ID)
	if err != nil {
		log.Errorln("unable to look up a password:", err)
		return
	}
	code, err := s.makeResetCode(account, s.deviceOf(devices, account, hash) != "")
	if errors.Is(err, ErrTooManyAttempts) {
		// The code before is on its way.
		return
	}
	if err != nil {
		log.Errorln("unable to make a code:", err)
		return
	}

	text := resetPassword.to(account, facts{site: s.siteName(), code: code})
	err = s.mailer.Send(account.Email, text.Subject, text.Body)
	if err != nil {
		log.Errorln("unable to send an email:", err)
	}
}

// ResetPassword replaces the password of somebody who got a code by email, and
// signs in the browser that sent the request.
func (s *Service) ResetPassword(r *http.Request, typedEmail, typedCode, password string) (*SignedIn, error) {
	email, err := parseEmail(typedEmail)
	if err != nil {
		return nil, err
	}
	if err := checkPassword(password, "", email.address); err != nil {
		return nil, err
	}
	addresses := utils.RateLimitKeys(r)
	if !allowAll(s.codeGuesses, addresses) {
		return nil, ErrTooManyAttempts
	}

	began := time.Now()
	account, code, err := s.checkReset(email, typedCode)
	if err != nil {
		waitUntil(r.Context(), began.Add(resetAnswerTime))
		return nil, err
	}
	forgiveAll(s.codeGuesses, addresses)
	if account.SuspendedAt != nil {
		return nil, ErrSuspended
	}
	// The code is still good for another password.
	if err := checkPassword(password, account.Username, account.Email); err != nil {
		return nil, err
	}
	if err := s.useCode(code); err != nil {
		return nil, err
	}
	return s.replacePassword(r, account, password, true)
}

func (s *Service) checkReset(email emailAddress, typedCode string) (*models.Account, *accountrepository.Code, error) {
	account, err := s.repository.ByEmailKey(email.key)
	if errors.Is(err, models.ErrAccountNotFound) {
		return nil, nil, ErrCodeInvalid
	}
	if err != nil {
		return nil, nil, err
	}
	code, err := s.checkCode(account.ID, accountrepository.CodeResetPassword, typedCode)
	return account, code, err
}

func waitUntil(ctx context.Context, moment time.Time) {
	select {
	case <-time.After(time.Until(moment)):
	case <-ctx.Done():
	}
}
