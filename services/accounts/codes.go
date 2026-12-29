package accounts

import (
	"crypto/hmac"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
	"unicode"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
)

const (
	codeDigits   = 6
	codeLifetime = 15 * time.Minute
	// codeAttempts is how often somebody can mistype a code.
	codeAttempts = 5
	// codeInterval is how long to wait before asking for another one.
	codeInterval = time.Minute

	// A code for a new password is too long to guess. Anybody can try one for
	// anybody's address, so there must be no number of wrong ones after which the
	// right one stops working. resetAlphabet leaves out what looks alike.
	resetAlphabet     = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	resetCodeLength   = 10
	resetCodeLifetime = time.Hour
)

// makeCode stores a new code for an account, to be sent to an address.
func (s *Service) makeCode(accountID string, purpose accountrepository.CodePurpose, to emailAddress) (string, error) {
	key := string(purpose) + " " + accountID
	if s.codes.Exhausted(key) || s.emails.Exhausted(to.key) {
		return "", ErrTooManyAttempts
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%0*d", codeDigits, number)
	now := time.Now().UTC()
	err = s.repository.SaveCode(accountrepository.Code{
		AccountID: accountID,
		Purpose:   purpose,
		Hash:      s.hashOfCode(accountID, purpose, code),
		Email:     to.address,
		CreatedAt: now,
		ExpiresAt: now.Add(codeLifetime),
	}, codeInterval)
	if err != nil {
		return "", asProblem(err)
	}
	s.codes.Allow(key)
	s.emails.Allow(to.key)
	return code, nil
}

// makeResetCode stores a new code to choose another password with. isKnown is
// whether a browser asks that was signed in to the account before.
func (s *Service) makeResetCode(account *models.Account, isKnown bool) (string, error) {
	key := account.ID
	if isKnown {
		key += " known"
	}
	// An address that nobody confirmed may be that of a stranger.
	isStranger := account.EmailVerifiedAt == nil
	if s.resetCodes.Exhausted(key) || isStranger && s.emails.Exhausted(strings.ToLower(account.Email)) {
		return "", ErrTooManyAttempts
	}
	letters := make([]byte, resetCodeLength)
	for i := range letters {
		number, err := rand.Int(rand.Reader, big.NewInt(int64(len(resetAlphabet))))
		if err != nil {
			return "", err
		}
		letters[i] = resetAlphabet[number.Int64()]
	}
	code := string(letters)
	now := time.Now().UTC()
	err := s.repository.SaveCode(accountrepository.Code{
		AccountID: account.ID,
		Purpose:   accountrepository.CodeResetPassword,
		Hash:      s.hashOfCode(account.ID, accountrepository.CodeResetPassword, code),
		Email:     account.Email,
		CreatedAt: now,
		ExpiresAt: now.Add(resetCodeLifetime),
	}, codeInterval)
	if err != nil {
		return "", asProblem(err)
	}
	s.resetCodes.Allow(key)
	if isStranger {
		s.emails.Allow(strings.ToLower(account.Email))
	}
	return code[:resetCodeLength/2] + "-" + code[resetCodeLength/2:], nil
}

// checkCode returns the code that somebody typed, if it is right. It stays valid
// until it is used.
func (s *Service) checkCode(accountID string, purpose accountrepository.CodePurpose, typed string) (*accountrepository.Code, error) {
	code, err := s.repository.Code(accountID, purpose)
	if errors.Is(err, accountrepository.ErrCodeNotFound) {
		return nil, ErrCodeInvalid
	}
	if err != nil {
		return nil, err
	}
	counted := true
	if purpose != accountrepository.CodeResetPassword {
		if counted, err = s.repository.CountCodeAttempt(code, codeAttempts); err != nil {
			return nil, err
		}
	}
	hash := s.hashOfCode(accountID, purpose, cleanCode(typed))
	if !counted || !hmac.Equal([]byte(hash), []byte(code.Hash)) {
		return nil, ErrCodeInvalid
	}
	// Only somebody who has the code is told, as the answer gives away that
	// there is one.
	if !time.Now().Before(code.ExpiresAt) {
		return nil, ErrCodeExpired
	}
	return code, nil
}

// useCode makes a code that was right worth nothing.
func (s *Service) useCode(code *accountrepository.Code) error {
	wasThere, err := s.repository.UseCode(code)
	if err != nil {
		return err
	}
	if !wasThere {
		return ErrCodeInvalid
	}
	return nil
}

// cleanCode forgives the spaces that people copy or type along with a code, the
// dash in the middle of a long one, and small letters.
func cleanCode(typed string) string {
	if len(typed) > 4*resetCodeLength {
		return ""
	}
	return strings.ToUpper(strings.Join(strings.FieldsFunc(typed, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.Is(unicode.Dash, r)
	}), ""))
}

// send sends an email while nobody waits for it. Addresses are not for the log.
func (s *Service) send(to, subject, body string) {
	s.background(func() {
		if err := s.mailer.Send(to, subject, body); err != nil {
			log.Errorln("unable to send an email:", err)
		}
	})
}

// siteName is what emails call this site.
func (s *Service) siteName() string {
	if name := shorten(cleanText(configrepository.PublicName(s.configRepository), false), 60); name != "" {
		return name
	}
	return "DJL Stream"
}

// sendVerification sends the code that proves the address of an account.
func (s *Service) sendVerification(account *models.Account, to emailAddress) error {
	code, err := s.makeCode(account.ID, accountrepository.CodeVerify, to)
	if err != nil {
		return err
	}
	site := s.siteName()
	body := fmt.Sprintf(`Hello %s,

your code is %s

Enter it on %s to confirm this email address. It works for 15 minutes.

If you did not sign up, ignore this email.
`, account.Username, code, site)
	if !s.background(func() {
		err := s.mailer.Send(to.address, "Your code for "+site, body)
		if err != nil {
			log.Errorln("unable to send an email:", err)
		}
		s.noteCodeSent(account, err == nil)
	}) {
		s.noteCodeSent(account, false)
	}
	return nil
}
