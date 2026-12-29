package accounts

import (
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/utils"
)

// SignUp is what somebody fills in to get an account.
type SignUp struct {
	Username    string
	Email       string
	Password    string
	Language    string
	AcceptTerms bool
	// Website is a field that people don't see. Programs fill it in.
	Website string
	Proof   botguard.Solution
}

// SignUp creates an account and signs in the browser that sent the request.
func (s *Service) SignUp(r *http.Request, form SignUp) (*SignedIn, error) {
	email, err := s.checkSignUp(form)
	if err != nil {
		return nil, err
	}
	addresses := utils.RateLimitKeys(r)
	if isAnyExhausted(s.signups, addresses) {
		return nil, ErrTooManyAttempts
	}
	if err := s.checkProof(&form.Proof); err != nil {
		return nil, err
	}
	// Only now, so that finding out who is kept out or has an account costs a
	// proof each time.
	if err := s.maySignUp(r, email); err != nil {
		return nil, err
	}
	if _, err := s.repository.ByEmailKey(email.key); err == nil {
		return nil, ErrEmailTaken
	}

	hash, err := s.hash(r.Context(), s.newcomers, form.Password)
	if err != nil {
		return nil, err
	}
	if !allowAll(s.signups, addresses) {
		return nil, ErrTooManyAttempts
	}
	var confirmBy *time.Time
	if s.EmailRequired() {
		until := time.Now().Add(confirmWithin)
		confirmBy = &until
	}
	account, err := s.repository.Create(accountrepository.NewAccount{
		Username:     form.Username,
		Email:        email.address,
		EmailKey:     email.key,
		PasswordHash: hash,
		Language:     form.Language,
		ConfirmBy:    confirmBy,
	})
	if err != nil {
		forgiveAll(s.signups, addresses)
		return nil, asProblem(err)
	}

	if s.EmailRequired() {
		if err := s.sendVerification(account, email); err != nil {
			// They can ask for another one.
			log.Warnln("unable to send a code after a sign-up:", err)
		}
	}
	return s.startSession(r, account, hash)
}

// checkSignUp checks everything that costs nothing to check, so that somebody
// with a mistake in the form does not have to solve another challenge.
func (s *Service) checkSignUp(form SignUp) (emailAddress, error) {
	if !s.configRepository.GetPlatformSettings().SignupsOpen {
		return emailAddress{}, ErrSignupsClosed
	}
	if form.Website != "" {
		return emailAddress{}, ErrInvalid
	}
	if err := s.CheckUsername(form.Username); err != nil {
		return emailAddress{}, err
	}
	email, err := parseNewEmail(form.Email)
	if err != nil {
		return emailAddress{}, err
	}
	if err := checkPassword(form.Password, form.Username, email.address); err != nil {
		return emailAddress{}, err
	}
	if !form.AcceptTerms {
		return emailAddress{}, ErrTermsRequired
	}
	return email, checkLanguage(form.Language)
}
