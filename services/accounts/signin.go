package accounts

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/utils"
)

// SignIn signs somebody in with a username or an email address. proof is nil
// unless the answer before was ErrProofRequired.
//
// Whether the account exists shows neither in the answer nor in how long it
// takes. The limits for strangers go by what was typed and not by the account,
// as they would tell which address belongs to which username otherwise. All
// spellings of one address are the same to them.
func (s *Service) SignIn(r *http.Request, login, password string, proof *botguard.Solution) (*SignedIn, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	if len(login) > maxEmailBytes {
		login = login[:maxEmailBytes]
	}
	if email, err := parseEmail(login); err == nil {
		login = email.key
	}
	account, hash, err := s.findLogin(login)
	if err != nil {
		return nil, err
	}

	attempt := s.recognize(r, account, hash)
	if attempt == nil {
		if attempt, err = s.admit(r, login, proof); err != nil {
			return nil, err
		}
	}
	defer attempt.leave()

	matches, err := s.matches(r.Context(), attempt.slots, hash, password)
	if err != nil {
		attempt.forgive()
		return nil, err
	}
	if !matches || account == nil {
		attempt.holdUp()
		return nil, ErrWrongCredentials
	}

	if s.right.Allow(account.ID) {
		attempt.forgive()
	}
	if account.SuspendedAt != nil {
		return nil, ErrSuspended
	}
	return s.startSession(r, account, hash)
}

// findLogin returns the account that somebody signs in to and the hash of its
// password. Without an account it returns a hash that nothing matches.
func (s *Service) findLogin(login string) (*models.Account, string, error) {
	var account *models.Account
	var err error
	if strings.Contains(login, "@") {
		email, invalid := parseEmail(login)
		if invalid != nil {
			// It is looked up all the same, which finds nothing.
			email.key = login
		}
		account, err = s.repository.ByEmailKey(email.key)
	} else {
		account, err = s.repository.ByUsername(login)
	}

	id := ""
	if account != nil {
		id = account.ID
	}
	hash, hashErr := s.repository.PasswordHash(id)
	if errors.Is(err, models.ErrAccountNotFound) || errors.Is(hashErr, models.ErrAccountNotFound) {
		return nil, s.nobodysHash, nil
	}
	if err != nil {
		return nil, "", err
	}
	return account, hash, hashErr
}

// attempt is a password that somebody tries. It counts as wrong until it turns
// out to be right, so that attempts sent at the same moment don't get past the
// limits.
type attempt struct {
	service *Service
	slots   slots
	// device is set for a browser that was signed in to the account before.
	device    string
	addresses []string
	// free are the keys whose free guesses this attempt took one of.
	free []string
	// leave makes room for the next one in the lane.
	leave func()
	// isHeldUp is whether the lane stays closed for a while after a wrong
	// password.
	isHeldUp bool
}

// recognize lets a browser through that was signed in to the account before.
// Nothing that strangers do counts for it. It returns nil for any other browser,
// and for one with too many wrong passwords. Of one account it lets one through
// at a time, or somebody could take all the slots with their own password.
func (s *Service) recognize(r *http.Request, account *models.Account, hash string) *attempt {
	if account == nil {
		return nil
	}
	device := s.deviceOf(cookiesOf(r, deviceCookie), account, hash)
	if device == "" {
		return nil
	}
	leave, ok := s.enterOwnLane(account.ID)
	if !ok {
		return nil
	}
	if !s.devices.Allow(device) {
		leave()
		return nil
	}
	return &attempt{service: s, slots: s.known, device: device, leave: leave}
}

// enterOwnLane is for somebody who has been in an account before.
func (s *Service) enterOwnLane(accountID string) (leave func(), ok bool) {
	return s.lanes.enter("account "+accountID, "")
}

// admit lets the attempt of a stranger through, within the limits.
func (s *Service) admit(r *http.Request, login string, proof *botguard.Solution) (*attempt, error) {
	a := &attempt{service: s, slots: s.strangers, leave: func() {}}
	addresses := utils.RateLimitKeys(r)
	if !allowAll(s.guesses, addresses) {
		return nil, ErrTooManyAttempts
	}
	a.addresses = addresses
	if keys := freeKeys(login, addresses); allowAll(s.freeAttempts, keys) {
		a.free = keys
		return a, nil
	}

	if err := a.enterLane(login, addresses[0], proof); err != nil {
		a.forgive()
		return nil, err
	}
	return a, nil
}

// freeKeys are what the guesses without a proof are counted by.
func freeKeys(login string, addresses []string) []string {
	keys := make([]string, 0, 1+len(addresses))
	keys = append(keys, "login "+login)
	for _, address := range addresses {
		if address != "" {
			address = "address " + address
		}
		keys = append(keys, address)
	}
	return keys
}

// enterLane lets one attempt at a time through for a login and address, and only
// with a proof. One that comes too early keeps its proof.
func (a *attempt) enterLane(login, address string, proof *botguard.Solution) error {
	if proof == nil {
		return ErrProofRequired
	}
	leave, ok := a.service.lanes.enter(login, address)
	if !ok {
		return ErrTooManyAttempts
	}
	if err := a.service.checkProof(proof); err != nil {
		leave()
		return err
	}
	a.leave, a.isHeldUp = leave, true
	return nil
}

// forgive takes the attempt back, because it was not a wrong password. That is
// up to rightPasswords for right ones.
func (a *attempt) forgive() {
	if a.device != "" {
		a.service.devices.Forgive(a.device)
	}
	forgiveAll(a.service.freeAttempts, a.free)
	forgiveAll(a.service.guesses, a.addresses)
}

// holdUp keeps the lane closed after a wrong password, even if whoever sent it
// hangs up: having no answer yet is an answer. It takes no slot meanwhile.
func (a *attempt) holdUp() {
	if a.isHeldUp {
		time.Sleep(a.service.wrongDelay)
	}
}

func (s *Service) checkProof(proof *botguard.Solution) error {
	if proof == nil {
		return ErrProofRequired
	}
	if s.guard.Verify(*proof) != nil {
		return ErrProofInvalid
	}
	return nil
}
