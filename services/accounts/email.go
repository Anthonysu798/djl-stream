package accounts

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
)

// VerifyEmail takes the code that was sent to a new address, and returns the
// account as it is afterwards.
func (s *Service) VerifyEmail(account *models.Account, typed string) (*models.Account, error) {
	code, err := s.checkCode(account.ID, pendingPurpose(account), typed)
	if err != nil {
		return nil, err
	}
	if err := s.useCode(code); err != nil {
		return nil, err
	}
	email, err := parseEmail(code.Email)
	if err != nil {
		return nil, err
	}
	// Somebody else may have verified the same address in the meantime.
	if err := s.repository.SetEmail(account.ID, email.address, email.key, true); err != nil {
		return nil, asProblem(err)
	}
	return s.repository.ByID(account.ID)
}

// pendingPurpose is what a code of an account is for: its own address as long as
// that is not verified, and after that a new one.
func pendingPurpose(account *models.Account) accountrepository.CodePurpose {
	if account.EmailVerifiedAt == nil {
		return accountrepository.CodeVerify
	}
	return accountrepository.CodeChangeEmail
}

// ResendVerification sends another code to the address that is waiting for one.
func (s *Service) ResendVerification(account *models.Account) error {
	if !s.EmailRequired() {
		return ErrNoEmail
	}
	if account.EmailVerifiedAt == nil {
		email, err := parseEmail(account.Email)
		if err != nil {
			return err
		}
		return s.sendVerification(account, email)
	}

	code, err := s.repository.Code(account.ID, accountrepository.CodeChangeEmail)
	if errors.Is(err, accountrepository.ErrCodeNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	email, err := parseEmail(code.Email)
	if err != nil {
		return err
	}
	return s.sendEmailChange(account, email)
}

// ChangeEmail gives an account another address.
//
// An address that was verified stays until the new one is too, so that a typing
// mistake does not hand the account to a stranger. PendingEmail returns the new one
// until then. An address that was never verified is replaced at once.
func (s *Service) ChangeEmail(r *http.Request, account *models.Account, password, typed string) (*models.Account, error) {
	email, err := parseNewEmail(typed)
	if err != nil {
		return nil, err
	}
	if err := s.confirmPassword(r.Context(), account, password); err != nil {
		return nil, err
	}
	if email.address == account.Email {
		return account, nil
	}
	if !s.emailChanges.Allow(account.ID) {
		return nil, ErrTooManyAttempts
	}
	if err := s.maySignUp(r, email); err != nil {
		return nil, err
	}
	if owner, err := s.repository.ByEmailKey(email.key); err == nil && owner.ID != account.ID {
		return nil, ErrEmailTaken
	}

	if s.EmailRequired() && account.EmailVerifiedAt != nil {
		if err := s.sendEmailChange(account, email); err != nil {
			return nil, err
		}
		s.send(account.Email, emailChanges.to(account, facts{site: s.siteName(), newAddress: masked(email.address)}))

		return account, nil
	}

	if err := s.repository.SetEmail(account.ID, email.address, email.key, false); err != nil {
		return nil, asProblem(err)
	}
	changed, err := s.repository.ByID(account.ID)
	if err != nil {
		return nil, err
	}
	if s.EmailRequired() {
		return changed, s.sendVerification(changed, email)
	}
	return changed, nil
}

// PendingEmail returns the address that replaces the one of an account once it is
// verified, or nothing.
func (s *Service) PendingEmail(account *models.Account) string {
	if account.EmailVerifiedAt == nil || !s.EmailRequired() {
		return ""
	}
	code, err := s.repository.Code(account.ID, accountrepository.CodeChangeEmail)
	if err != nil || code.Email == account.Email || !time.Now().Before(code.ExpiresAt) {
		return ""
	}
	return code.Email
}

// sendEmailChange sends the code that proves the next address of an account.
func (s *Service) sendEmailChange(account *models.Account, to emailAddress) error {
	code, err := s.makeCode(account.ID, accountrepository.CodeChangeEmail, to)
	if err != nil {
		return err
	}
	s.send(to.address, changeEmail.to(account, facts{site: s.siteName(), code: code}))
	return nil
}

// masked shows enough of an address to recognize it.
func masked(address string) string {
	local, domain, _ := strings.Cut(address, "@")
	_, first := utf8.DecodeRuneInString(local)
	return local[:first] + "***@" + domain
}
