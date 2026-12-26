package botguard

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"
)

func newService(t *testing.T) (*Service, *time.Time) {
	t.Helper()
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s.now = func() time.Time { return now }
	return s, &now
}

// solve does what a browser does.
func solve(t *testing.T, challenge Challenge) Solution {
	t.Helper()
	for number := 0; number <= challenge.MaxNumber; number++ {
		if hash(challenge.Salt, number) == challenge.Challenge {
			return Solution{Salt: challenge.Salt, Challenge: challenge.Challenge, Number: number, Signature: challenge.Signature}
		}
	}
	t.Fatal("the challenge has no solution")
	return Solution{}
}

func newSolution(t *testing.T, s *Service) Solution {
	t.Helper()
	challenge, err := s.NewChallenge()
	if err != nil {
		t.Fatal(err)
	}
	return solve(t, challenge)
}

func TestSolutionWorksOnce(t *testing.T) {
	s, now := newService(t)
	solution := newSolution(t, s)
	*now = now.Add(2 * time.Second)

	if err := s.Verify(solution); err != nil {
		t.Fatalf("a right solution was refused: %v", err)
	}
	if err := s.Verify(solution); !errors.Is(err, ErrProofInvalid) {
		t.Fatalf("a solution worked twice: %v", err)
	}
}

func TestSolutionHasToComeInTime(t *testing.T) {
	s, now := newService(t)
	made := *now
	solution := newSolution(t, s)

	for _, age := range []time.Duration{0, time.Second, lifetime, time.Hour} {
		*now = made.Add(age)
		if err := s.Verify(solution); !errors.Is(err, ErrProofInvalid) {
			t.Errorf("accepted a solution after %v: %v", age, err)
		}
	}
	*now = made.Add(lifetime - time.Second)
	if err := s.Verify(solution); err != nil {
		t.Errorf("refused a solution just before its end: %v", err)
	}
}

func TestChangedSolutionsAreRefused(t *testing.T) {
	s, now := newService(t)
	solution := newSolution(t, s)
	*now = now.Add(2 * time.Second)

	other, _ := newService(t)
	foreign := newSolution(t, other)

	// The salt promises a later end, by digits taken from the number.
	digits := strconv.Itoa(solution.Number)
	spliced := solution
	spliced.Salt = solution.Salt + digits[:1]
	spliced.Number, _ = strconv.Atoi("0" + digits[1:])

	changed := func(change func(*Solution)) Solution {
		result := solution
		change(&result)
		return result
	}
	for name, bad := range map[string]Solution{
		"nothing":                  {},
		"another number":           changed(func(s *Solution) { s.Number = (s.Number + 1) % maxNumber }),
		"a negative number":        changed(func(s *Solution) { s.Number = -1 }),
		"a number that is too big": changed(func(s *Solution) { s.Number = maxNumber + 1 }),
		"another salt":             changed(func(s *Solution) { s.Salt = strings.Replace(s.Salt, ".", ".9", 2) }),
		"no signature":             changed(func(s *Solution) { s.Signature = "" }),
		"a challenge of its own": changed(func(s *Solution) {
			s.Challenge = hash(s.Salt, 1)
			s.Number = 1
		}),
		"digits moved to the salt": spliced,
		"another server's":         foreign,
		"an endless salt":          changed(func(s *Solution) { s.Salt = strings.Repeat("a", 1<<20) }),
	} {
		if err := s.Verify(bad); !errors.Is(err, ErrProofInvalid) {
			t.Errorf("accepted %s: %v", name, err)
		}
	}
	if err := s.Verify(solution); err != nil {
		t.Errorf("wrong attempts used up the right solution: %v", err)
	}
}

func TestMemoryOfUsedSolutionsIsBounded(t *testing.T) {
	s, now := newService(t)
	solution := newSolution(t, s)
	waiting := newSolution(t, s)
	*now = now.Add(2 * time.Second)
	if err := s.Verify(solution); err != nil {
		t.Fatal(err)
	}
	for i := len(s.used); i < maxUsed; i++ {
		s.used[strconv.Itoa(i)] = now.Add(time.Minute)
	}

	// There is no room, so everything up to now is void, the used one included.
	if err := s.Verify(waiting); err != nil {
		t.Fatal(err)
	}
	if len(s.used) > 1 {
		t.Fatalf("%d solutions are remembered", len(s.used))
	}
	if err := s.Verify(solution); !errors.Is(err, ErrProofInvalid) {
		t.Fatalf("a used solution worked again after the memory was full: %v", err)
	}

	next := newSolution(t, s)
	*now = now.Add(2 * time.Second)
	if err := s.Verify(next); err != nil {
		t.Fatalf("a new challenge does not work: %v", err)
	}
}

func TestExpiredSolutionsMakeRoom(t *testing.T) {
	s, now := newService(t)
	for i := range maxUsed {
		s.used[strconv.Itoa(i)] = now.Add(time.Second)
	}
	solution := newSolution(t, s)
	*now = now.Add(2 * time.Second)
	if err := s.Verify(solution); err != nil {
		t.Fatal(err)
	}
	if len(s.used) != 1 || !s.notBefore.IsZero() {
		t.Fatalf("%d solutions are remembered, notBefore %v", len(s.used), s.notBefore)
	}
}
