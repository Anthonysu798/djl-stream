package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/auth/credentials"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// wrongPasswordDelay slows down guessing.
	wrongPasswordDelay = time.Second

	// guessesPerAddress is how many wrong admin passwords an address has within
	// guessPeriod. After that it is not told anymore whether one is right.
	guessesPerAddress = 30
	guessPeriod       = 15 * time.Minute

	// Visitors who can't be told apart, or who may have made up their address,
	// have no limit, or one of them could lock the admin out. Their passwords are
	// looked at only a few at a time, and a wrong one holds up its place for
	// wrongPasswordDelay. Whoever finds no place within guessWait has to come back.
	guessesAtOnce = 4
	guessWait     = 10 * time.Second
)

var (
	errWrongPassword  = errors.New("this is not the admin password")
	errTooManyGuesses = errors.New("there were too many wrong admin passwords")
)

// passwordGuard limits guessing at the admin password.
type passwordGuard struct {
	wrong  *utils.RateLimiter
	places chan struct{}

	// digestKey and right recognize the password that was right before. The hash
	// takes long to check, and programs send the password with every request.
	digestKey []byte
	mu        sync.Mutex
	right     map[string][]byte
	// short is whether that password would be refused as a new one. Nobody can
	// tell from the hash.
	short bool
}

func newPasswordGuard() *passwordGuard {
	key := make([]byte, sha256.Size)
	_, _ = rand.Read(key) // It never fails.
	return &passwordGuard{
		wrong:     utils.NewRateLimiter(guessesPerAddress, 0, guessPeriod),
		places:    make(chan struct{}, guessesAtOnce),
		digestKey: key,
	}
}

// tryAdminPassword checks a password that a request brought along. It returns the
// hash that the password was checked against.
func (m *Middleware) tryAdminPassword(r *http.Request, password string) (string, error) {
	g := m.guesses
	keys := utils.RateLimitKeys(r)
	if slices.ContainsFunc(keys, g.wrong.Exhausted) {
		return "", errTooManyGuesses
	}
	if slices.Contains(keys, "") {
		timer := time.NewTimer(guessWait)
		defer timer.Stop()
		select {
		case g.places <- struct{}{}:
			defer func() { <-g.places }()
		case <-timer.C:
			return "", errTooManyGuesses
		case <-r.Context().Done():
			return "", r.Context().Err()
		}
	}

	hash := m.configRepository.GetAdminPassword()
	if g.wasRight(hash, password) {
		return hash, nil
	}
	// It counts as wrong until it turns out to be right, so that guesses sent at
	// the same moment don't get past the limit.
	for i, key := range keys {
		if !g.wrong.Allow(key) {
			g.forgive(keys[:i])
			return "", errTooManyGuesses
		}
	}
	if utils.CompareHash(hash, password) != nil {
		log.Warnf("Wrong admin password from %s", utils.GetIPAddressFromRequest(r))
		// Even if whoever sent it hangs up. Having no answer yet is an answer.
		time.Sleep(wrongPasswordDelay)
		return "", errWrongPassword
	}
	g.forgive(keys)
	g.remember(hash, password)
	return hash, nil
}

func (g *passwordGuard) forgive(keys []string) {
	for _, key := range keys {
		g.wrong.Forgive(key)
	}
}

func (g *passwordGuard) digest(password string) []byte {
	mac := hmac.New(sha256.New, g.digestKey)
	mac.Write([]byte(password))
	return mac.Sum(nil)
}

func (g *passwordGuard) wasRight(hash, password string) bool {
	digest := g.digest(password)
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.right[hash] != nil && hmac.Equal(g.right[hash], digest)
}

// remember keeps the right password for one hash, the current one.
func (g *passwordGuard) remember(hash, password string) {
	digest := g.digest(password)
	g.mu.Lock()
	defer g.mu.Unlock()
	g.right = map[string][]byte{hash: digest}
	g.short = credentials.CheckPassword(password) != nil
}

// HasShortAdminPassword reports whether the admin password is shorter than a new
// one has to be. That is known as soon as somebody has signed in with it.
func (m *Middleware) HasShortAdminPassword() bool {
	hash := m.configRepository.GetAdminPassword()
	m.guesses.mu.Lock()
	defer m.guesses.mu.Unlock()
	return m.guesses.right[hash] != nil && m.guesses.short
}
