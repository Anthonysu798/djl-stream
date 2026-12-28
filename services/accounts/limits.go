package accounts

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/utils"
)

// Limits go by the keys of utils.RateLimitKeys. The one that all visitors share
// is among them when an address may be made up, which it no longer is once the
// operator names the proxy. What they have together until then is called shared
// below.
const (
	// signupsPerHour is how many accounts one address can create. A school or
	// a mobile network has many addresses, and few people sign up at once.
	signupsPerHour       = 5
	sharedSignupsPerHour = 100
	// signupsEnv replaces signupsPerHour, for automated tests of the product. It
	// raises sharedSignupsPerHour in proportion.
	signupsEnv = "DJL_STREAM_SIGNUPS_PER_HOUR"

	// guessPeriod is how long a wrong password counts.
	guessPeriod = 15 * time.Minute
	// freeGuesses are the wrong passwords for a login or from an address before
	// each attempt takes a proof of work. After sharedFreeGuesses, everybody
	// needs one.
	freeGuesses       = 3
	sharedFreeGuesses = 200
	// guessesPerAddress is when an address has to wait. There is no shared limit
	// that refuses people, or a stranger could lock everyone out.
	guessesPerAddress = 30
	// guessesPerDevice is for a browser that was signed in to the account
	// before. After that it counts as any other.
	guessesPerDevice = 10
	// confirmations are the wrong passwords from somebody who is signed in.
	confirmations = 10
	// rightPasswords are how many right ones for an account don't count for the
	// limits above. Checking one takes as long as checking a wrong one, so without
	// an end somebody could keep the server busy with their own password.
	rightPasswords = 20

	// codeGuessesPerAddress is for the codes of a new password. Nobody can guess
	// one, so this only keeps the server from being busy with them.
	codeGuessesPerAddress = 30

	// wrongPasswordDelay is how long the next guess at a login from an address has
	// to wait after a wrong one, once they take a proof.
	wrongPasswordDelay = time.Second
	// lanesPerLogin bounds guessing from many addresses. With only one lane, a
	// single stranger could keep the owner of an account out of a new browser.
	// This many take a lot of computing power to keep busy, a proof a second each.
	lanesPerLogin = 8

	// These bound the processing power that passwords can take. The kinds don't
	// get into each other's way, so that no number of strangers with wrong
	// passwords keeps people from signing up, or from signing in where they have
	// done so before.
	strangersAtOnce = 2
	newcomersAtOnce = 2
	knownAtOnce     = 2
	hashWait        = 10 * time.Second

	// codesPerDay is for one account and purpose. With codeAttempts it bounds
	// how likely somebody is to guess one.
	codesPerDay = 6
	// resetCodes are the codes for a new password that one account gets within
	// resetCodePeriod. Strangers can use them up, so the period is short, and a
	// browser that was signed in before has as many for itself.
	resetCodes      = 3
	resetCodePeriod = 2 * time.Hour
	// emailsPerDay keeps this server from flooding somebody's mailbox.
	emailsPerDay = 20
	// resetsPerHour is how often an address can ask for a new password.
	resetsPerHour       = 10
	sharedResetsPerHour = 60
	// emailChangesPerHour is for one account.
	emailChangesPerHour = 5
	picturesPerPeriod   = 20
	// exportsPerHour is for the copy of one's own data, which reads a lot.
	exportsPerHour = 3
	// questionsPerMinute is for what the sign-up form asks while somebody types.
	questionsPerMinute       = 90
	sharedQuestionsPerMinute = 3000
)

// limiters are the limits of the service.
type limiters struct {
	signups       *utils.RateLimiter
	freeAttempts  *utils.RateLimiter
	guesses       *utils.RateLimiter
	devices       *utils.RateLimiter
	confirmations *utils.RateLimiter
	right         *utils.RateLimiter
	codeGuesses   *utils.RateLimiter
	codes         *utils.RateLimiter
	resetCodes    *utils.RateLimiter
	resets        *utils.RateLimiter
	emailChanges  *utils.RateLimiter
	emails        *utils.RateLimiter
	pictures      *utils.RateLimiter
	exports       *utils.RateLimiter
	questions     *utils.RateLimiter
}

func newLimiters() limiters {
	signups, sharedSignups := signupLimits()
	return limiters{
		signups:       utils.NewRateLimiter(signups, sharedSignups, time.Hour),
		freeAttempts:  utils.NewRateLimiter(freeGuesses, sharedFreeGuesses, guessPeriod),
		guesses:       utils.NewRateLimiter(guessesPerAddress, 0, guessPeriod),
		devices:       utils.NewRateLimiter(guessesPerDevice, 0, guessPeriod),
		confirmations: utils.NewRateLimiter(confirmations, 0, guessPeriod),
		right:         utils.NewRateLimiter(rightPasswords, 0, guessPeriod),
		codeGuesses:   utils.NewRateLimiter(codeGuessesPerAddress, 0, guessPeriod),
		codes:         utils.NewRateLimiter(codesPerDay, 0, 24*time.Hour),
		resetCodes:    utils.NewRateLimiter(resetCodes, 0, resetCodePeriod),
		resets:        utils.NewRateLimiter(resetsPerHour, sharedResetsPerHour, time.Hour),
		emailChanges:  utils.NewRateLimiter(emailChangesPerHour, 0, time.Hour),
		emails:        utils.NewRateLimiter(emailsPerDay, 0, 24*time.Hour),
		pictures:      utils.NewRateLimiter(picturesPerPeriod, 0, guessPeriod),
		exports:       utils.NewRateLimiter(exportsPerHour, 0, time.Hour),
		questions:     utils.NewRateLimiter(questionsPerMinute, sharedQuestionsPerMinute, time.Minute),
	}
}

func signupLimits() (perAddress, shared int) {
	value := os.Getenv(signupsEnv)
	if value == "" {
		return signupsPerHour, sharedSignupsPerHour
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 1 {
		log.Warnf("%s has to be a number above 0, so %d is used.", signupsEnv, signupsPerHour)
		return signupsPerHour, sharedSignupsPerHour
	}
	return limit, max(sharedSignupsPerHour, limit*(sharedSignupsPerHour/signupsPerHour))
}

// MayAsk limits how often an address asks for a challenge or a username.
func (s *Service) MayAsk(r *http.Request) bool {
	return allowAll(s.questions, utils.RateLimitKeys(r))
}

// allowAll records an event for every key and reports whether that is within the
// limit of each. If not, it records nothing.
func allowAll(limiter *utils.RateLimiter, keys []string) bool {
	for i, key := range keys {
		if !limiter.Allow(key) {
			forgiveAll(limiter, keys[:i])
			return false
		}
	}
	return true
}

func forgiveAll(limiter *utils.RateLimiter, keys []string) {
	for _, key := range keys {
		limiter.Forgive(key)
	}
}

func isAnyExhausted(limiter *utils.RateLimiter, keys []string) bool {
	for _, key := range keys {
		if limiter.Exhausted(key) {
			return true
		}
	}
	return false
}

// slots are how many passwords of a kind can be hashed at once.
type slots chan struct{}

// enter waits for a slot and returns how to leave it.
func (places slots) enter(ctx context.Context) (leave func(), err error) {
	timer := time.NewTimer(hashWait)
	defer timer.Stop()
	select {
	case places <- struct{}{}:
		return func() { <-places }, nil
	case <-timer.C:
		return nil, ErrTooManyAttempts
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// lanes let one attempt at a time through for each login and address.
type lanes struct {
	mu   sync.Mutex
	busy map[string]map[string]struct{}
}

// enter returns how to leave the lane of an address, or false while there is no
// room. Nobody waits: a queue is something that a stranger can fill.
func (l *lanes) enter(login, address string) (leave func(), ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, isBusy := l.busy[login][address]; isBusy || len(l.busy[login]) >= lanesPerLogin {
		return nil, false
	}
	if l.busy[login] == nil {
		l.busy[login] = make(map[string]struct{})
	}
	l.busy[login][address] = struct{}{}
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.busy[login], address)
		if len(l.busy[login]) == 0 {
			delete(l.busy, login)
		}
	}, true
}
