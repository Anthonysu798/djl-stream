// Package botguard makes automated sign-ups expensive. It hands out
// proof-of-work challenges that a browser solves in a moment, and accepts each
// solution once.
package botguard

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// maxNumber is how far a browser may have to count. A phone needs about a
	// second for it.
	maxNumber = 100_000

	// lifetime is how long somebody can take to fill in the form.
	lifetime = 10 * time.Minute
	// minimumAge is less than anybody needs to fill in the form, but holds up a
	// program that solves one challenge after another.
	minimumAge = 1500 * time.Millisecond

	// maxUsed bounds the memory that used solutions take.
	maxUsed = 50_000

	secretBytes = 32
	saltBytes   = 16

	// maxSaltLength is more than a salt of our own has.
	maxSaltLength = 100
)

// ErrProofInvalid is returned for a solution that is wrong, too old, too fast
// or used before.
var ErrProofInvalid = errors.New("the proof of work is not valid")

// Challenge asks for the number whose SHA-256 together with Salt is Challenge.
type Challenge struct {
	Salt      string
	Challenge string
	MaxNumber int
	Signature string
}

// Solution is a solved Challenge.
type Solution struct {
	Salt      string
	Challenge string
	Number    int
	Signature string
}

// Service makes and checks challenges.
type Service struct {
	secret []byte
	now    func() time.Time

	mu sync.Mutex
	// used holds the challenges that were solved, and when they expire.
	used map[string]time.Time
	// notBefore refuses challenges that were made before it. It moves on when
	// used is full and forgotten.
	notBefore time.Time
}

// New returns a Service with a secret of its own. Challenges from before a
// restart are not valid anymore.
func New() (*Service, error) {
	secret := make([]byte, secretBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	return &Service{secret: secret, now: time.Now, used: map[string]time.Time{}}, nil
}

// NewChallenge returns a challenge.
func (s *Service) NewChallenge() (Challenge, error) {
	random := make([]byte, saltBytes)
	if _, err := rand.Read(random); err != nil {
		return Challenge{}, err
	}
	number, err := rand.Int(rand.Reader, big.NewInt(maxNumber+1))
	if err != nil {
		return Challenge{}, err
	}

	made := s.now()
	// It ends in something that is not a digit. Otherwise a digit could move
	// from the number to the time without a change of the hash.
	salt := fmt.Sprintf("%s.%d.%d.", hex.EncodeToString(random), made.UnixMilli(), made.Add(lifetime).UnixMilli())
	challenge := hash(salt, int(number.Int64()))
	return Challenge{
		Salt:      salt,
		Challenge: challenge,
		MaxNumber: maxNumber,
		Signature: s.sign(salt, challenge),
	}, nil
}

// Verify accepts a solution once.
func (s *Service) Verify(solution Solution) error {
	if len(solution.Salt) > maxSaltLength || solution.Number < 0 || solution.Number > maxNumber {
		return ErrProofInvalid
	}
	if !hmac.Equal([]byte(solution.Signature), []byte(s.sign(solution.Salt, solution.Challenge))) {
		return ErrProofInvalid
	}
	// The salt is one of ours from here on.
	made, expires, ok := readSalt(solution.Salt)
	now := s.now()
	if !ok || !now.Before(expires) || now.Sub(made) < minimumAge {
		return ErrProofInvalid
	}
	if hash(solution.Salt, solution.Number) != solution.Challenge {
		return ErrProofInvalid
	}
	return s.use(solution.Challenge, made, expires, now)
}

// use remembers that a challenge was solved, or refuses it when it was before.
func (s *Service) use(challenge string, made, expires, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, isUsed := s.used[challenge]; isUsed || made.Before(s.notBefore) {
		return ErrProofInvalid
	}
	if len(s.used) >= maxUsed {
		s.makeRoom(now)
	}
	s.used[challenge] = expires
	return nil
}

// makeRoom forgets the solutions that have expired. When there are none, it
// forgets all of them, and none of the challenges handed out so far counts
// anymore. mu is held.
func (s *Service) makeRoom(now time.Time) {
	for challenge, expires := range s.used {
		if !now.Before(expires) {
			delete(s.used, challenge)
		}
	}
	if len(s.used) >= maxUsed {
		s.used = map[string]time.Time{}
		// Salts have whole milliseconds.
		s.notBefore = now.Truncate(time.Millisecond)
	}
}

func (s *Service) sign(salt, challenge string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(salt + "\n" + challenge))
	return hex.EncodeToString(mac.Sum(nil))
}

func hash(salt string, number int) string {
	sum := sha256.Sum256([]byte(salt + strconv.Itoa(number)))
	return hex.EncodeToString(sum[:])
}

func readSalt(salt string) (made, expires time.Time, ok bool) {
	parts := strings.Split(salt, ".")
	if len(parts) != 4 {
		return time.Time{}, time.Time{}, false
	}
	madeMillis, madeErr := strconv.ParseInt(parts[1], 10, 64)
	expiresMillis, expiresErr := strconv.ParseInt(parts[2], 10, 64)
	return time.UnixMilli(madeMillis), time.UnixMilli(expiresMillis), madeErr == nil && expiresErr == nil
}
