package fediverse

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/utils"
)

// OTPRegistration represents a single OTP request.
type OTPRegistration struct {
	Timestamp       time.Time
	UserID          string
	UserDisplayName string
	Code            string
	Account         string
	FailedAttempts  int
}

// accountCode is the code that was last sent to an account. Everyone who asks
// for that account in the meantime shares it, so a stranger can neither fill
// the account's inbox nor keep its owner from getting a code: the one the
// stranger caused is in the owner's inbox and works for them.
type accountCode struct {
	code    string
	sent    time.Time
	expires time.Time
	// failures counts the wrong codes entered for the account, whoever
	// entered them.
	failures int
	// unused counts the codes in a row that nobody signed in with.
	unused int
}

const (
	registrationTimeout = time.Minute * 10
	maxOTPAttempts      = 5

	// A code is thrown away after maxCodeFailures wrong guesses, and the next
	// request gets another. A guess hits one of 2^40 codes, so this can be so
	// high that a stranger needs thousands of requests, from hundreds of
	// addresses, to waste one code or to cause one more message.
	maxCodeFailures = 5000

	// minCodeAge is how long after a message to an account the next one can
	// follow, even when its code was thrown away.
	minCodeAge = time.Minute

	// An account gets a new code every registrationTimeout. After quickCodes
	// that nobody used, a code lasts for slowCodeTimeout instead.
	quickCodes      = 3
	slowCodeTimeout = time.Hour

	// The requests and accounts that are remembered. The oldest one makes room
	// for a new one, so that nobody can use them up and keep others out.
	maxPendingRequests = 10000
	maxAccounts        = 10000

	// One address can ask for requestsPerAddress codes per requestPeriod, which
	// leaves room for a school. sharedRequests is for all visitors together
	// when the server can't tell them apart, see utils.RateLimitKey. The
	// limits above are what protects an account.
	requestsPerAddress = 30
	sharedRequests     = 600
	requestPeriod      = time.Hour

	// codeAlphabet leaves out 0, 1, I and O, which are easy to mix up. Its
	// length has to divide 256 for every character to be equally likely.
	codeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	codeLength   = 8
)

// The server part is a host name with an optional port and nothing else.
// Anything more would let one account be written in many ways, each with
// limits of its own.
var accountFormat = regexp.MustCompile(`^@?[^@\s/?#]+@[\p{L}\p{N}._-]+(:[1-9]\d{0,4})?$`)

var (
	errInvalidAccount = errors.New("the account has to look like name@server")
	errAddressLimit   = errors.New("too many codes were requested from your address, please try again later")
	errJustSent       = errors.New("this account was sent a code a moment ago, please try again in a minute")
)

// Service bundles the per-instance state for the Fediverse OTP flow.
// Construct once in main() with New() and call Start() to launch the
// expired-request pruner; inject into the handlers that need to register
// and validate OTPs.
type Service struct {
	// Key by access token to limit one OTP request for a person
	// to be active at a time.
	pendingAuthRequests map[string]OTPRegistration
	accounts            map[string]accountCode
	addresses           *utils.RateLimiter
	now                 func() time.Time
	lock                sync.Mutex
}

// New constructs a Service.
func New() *Service {
	return &Service{
		pendingAuthRequests: make(map[string]OTPRegistration),
		accounts:            make(map[string]accountCode),
		addresses:           utils.NewRateLimiter(requestsPerAddress, sharedRequests, requestPeriod),
		now:                 time.Now,
	}
}

// Start launches the background goroutine that prunes expired OTP
// requests. Safe to call exactly once after New().
func (s *Service) Start() {
	go s.runExpiredRequestPruner()
}

// runExpiredRequestPruner clears out any pending requests that have been
// pending for greater than the specified timeout value.
func (s *Service) runExpiredRequestPruner() {
	pruneExpiredRequestsTimer := time.NewTicker(registrationTimeout)

	for range pruneExpiredRequestsTimer.C {
		s.lock.Lock()
		log.Debugln("Pruning expired OTP requests.")
		s.prune()
		s.lock.Unlock()
	}
}

// prune must be called with the lock held.
func (s *Service) prune() {
	now := s.now()
	for token, request := range s.pendingAuthRequests {
		if now.Sub(request.Timestamp) >= registrationTimeout {
			delete(s.pendingAuthRequests, token)
		}
	}
	for key, account := range s.accounts {
		// An expired code still counts as unused for a while.
		if now.Sub(account.expires) >= slowCodeTimeout {
			delete(s.accounts, key)
		}
	}
}

// currentCode returns the code of an account that can still be used.
func (s *Service) currentCode(account string) (accountCode, bool) {
	current, ok := s.accounts[accountKey(account)]
	return current, ok && s.now().Before(current.expires)
}

// RegisterFediverseOTP starts the OTP flow for a user. It reports whether the
// returned code has to be sent to the account, which is not the case when the
// account has a valid code already. addressKey identifies where the request
// came from, see utils.RateLimitKey.
func (s *Service) RegisterFediverseOTP(accessToken, userID, userDisplayName, account, addressKey string) (OTPRegistration, bool, error) {
	account = strings.ToLower(strings.TrimSpace(account))
	if !accountFormat.MatchString(account) {
		return OTPRegistration{}, false, errInvalidAccount
	}

	s.lock.Lock()
	defer s.lock.Unlock()

	current, valid := s.currentCode(account)
	existing, exists := s.pendingAuthRequests[accessToken]
	if valid && exists && existing.Account == account && s.now().Sub(existing.Timestamp) < registrationTimeout {
		return existing, false, nil
	}
	if !valid && s.now().Sub(current.sent) < minCodeAge {
		return OTPRegistration{}, false, errJustSent
	}
	if !s.addresses.Allow(addressKey) {
		return OTPRegistration{}, false, errAddressLimit
	}

	if !valid {
		var err error
		if current, err = s.newCode(account); err != nil {
			return OTPRegistration{}, false, err
		}
	}

	r := OTPRegistration{
		Code:            current.code,
		UserID:          userID,
		UserDisplayName: userDisplayName,
		Account:         account,
		Timestamp:       s.now(),
	}
	if !exists && len(s.pendingAuthRequests) >= maxPendingRequests {
		dropOldest(s.pendingAuthRequests, func(r OTPRegistration) time.Time { return r.Timestamp })
	}
	s.pendingAuthRequests[accessToken] = r

	return r, !valid, nil
}

// newCode gives an account its next code. It must be called with the lock held.
func (s *Service) newCode(account string) (accountCode, error) {
	key := accountKey(account)
	previous, known := s.accounts[key]
	if !known && len(s.accounts) >= maxAccounts {
		dropOldest(s.accounts, func(a accountCode) time.Time { return a.expires })
	}

	code, err := createCode()
	if err != nil {
		return accountCode{}, err
	}
	next := accountCode{code: code, sent: s.now(), unused: previous.unused + 1}
	next.expires = s.now().Add(registrationTimeout)
	if next.unused > quickCodes {
		next.expires = s.now().Add(slowCodeTimeout)
	}
	s.accounts[key] = next
	return next, nil
}

// dropOldest removes the entry with the earliest time.
func dropOldest[V any](entries map[string]V, timeOf func(V) time.Time) {
	var oldest string
	var since time.Time
	for key, entry := range entries {
		if at := timeOf(entry); since.IsZero() || at.Before(since) {
			oldest, since = key, at
		}
	}
	delete(entries, oldest)
}

// CancelFediverseOTP forgets a code that could not be sent, so that the next
// request tries again.
func (s *Service) CancelFediverseOTP(registration OTPRegistration) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if key := accountKey(registration.Account); s.accounts[key].code == registration.Code {
		delete(s.accounts, key)
	}
}

// ValidateFediverseOTP will verify an OTP code for an auth request.
func (s *Service) ValidateFediverseOTP(accessToken, code string) (bool, *OTPRegistration) {
	s.lock.Lock()
	defer s.lock.Unlock()

	request, ok := s.pendingAuthRequests[accessToken]
	if !ok {
		return false, nil
	}
	current, valid := s.currentCode(request.Account)
	if !valid || s.now().Sub(request.Timestamp) >= registrationTimeout {
		delete(s.pendingAuthRequests, accessToken)
		return false, nil
	}
	if subtle.ConstantTimeCompare([]byte(current.code), []byte(normalizeCode(code))) != 1 {
		current.failures++
		if current.failures >= maxCodeFailures {
			current.expires = s.now()
		}
		s.accounts[accountKey(request.Account)] = current

		request.FailedAttempts++
		if request.FailedAttempts >= maxOTPAttempts {
			delete(s.pendingAuthRequests, accessToken)
		} else {
			s.pendingAuthRequests[accessToken] = request
		}
		return false, nil
	}

	// A code works once.
	delete(s.accounts, accountKey(request.Account))
	delete(s.pendingAuthRequests, accessToken)
	return true, &request
}

// accountKey is the same for every way to write one account.
func accountKey(account string) string {
	name, server, _ := strings.Cut(strings.TrimPrefix(account, "@"), "@")
	return name + "@" + strings.TrimSuffix(strings.TrimSuffix(server, ":443"), ".")
}

// normalizeCode accepts a code typed in lower case, or with spaces or dashes.
func normalizeCode(code string) string {
	return strings.NewReplacer(" ", "", "-", "").Replace(strings.ToUpper(code))
}

// FormatCode splits a code into two halves, which are easier to copy by hand.
func FormatCode(code string) string {
	return code[:len(code)/2] + "-" + code[len(code)/2:]
}

func createCode() (string, error) {
	b := make([]byte, codeLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(b), nil
}
