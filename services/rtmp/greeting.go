package rtmp

import (
	"net"
	"time"
)

const (
	// maxGreetings is how many connections there can be that did not say yet what
	// they want to publish, and maxGreetingsPerAddress how many from one address.
	// Those whose address says nothing have as many places for themselves.
	// Software takes less than a second for that. Creators can share an address,
	// and connect again at once when a stream breaks off.
	maxGreetings           = 1000
	maxGreetingsPerAddress = 8

	// stepLimit is how long a connection has for each step of a greeting. It is
	// enough for a slow line that loses packets. The library ends a greeting after
	// 15 seconds, however far it got.
	stepLimit = 5 * time.Second
	// stepUsual is what a step takes at most when nobody holds it up.
	stepUsual = time.Second
	// firstWord is how long software takes at most to say something after it
	// connected. It waits for no answer before that.
	firstWord = 300 * time.Millisecond
)

// The steps of a greeting. Each one needs an answer to the one before, so whoever
// only opens connections stays at the first.
const (
	stepConnected = iota
	stepFirstHalf
	stepHandshake
	stepCommand
)

// greeting is a connection that did not say yet what it wants to publish.
type greeting struct {
	conn net.Conn
	// address is what counts as one for the limit, or empty for all visitors whose
	// address says nothing.
	address string
	step    int
	// steppedAt is when it got that far, and slow ends it if it stays there.
	steppedAt time.Time
	slow      *time.Timer
}

type greetings map[*greeting]struct{}

// greet keeps track of a connection until leave is called. A new one always gets a
// place: when all are taken, the least promising one has to go. Otherwise
// strangers who say nothing could keep every creator out.
func (s *Service) greet(nc net.Conn, address string) (g *greeting, leave func()) {
	// Visitors on a private address can be all there are, for example with Docker
	// Desktop, so they only have the limit of all together. They don't share places
	// with the others, or either kind could push out the other.
	if ip := net.ParseIP(hostOf(nc)); ip == nil || ip.IsLoopback() || ip.IsPrivate() {
		address = ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if address != "" && len(s.greetings[address]) >= maxGreetingsPerAddress {
		s.dismiss(leastPromising(s.greetings[address]))
	} else if s.countGreetings(address == "") >= s.places() {
		s.dismiss(leastPromising(s.largest(address == "")...))
	}

	if s.greetings == nil {
		s.greetings = make(map[string]greetings)
	}
	if s.greetings[address] == nil {
		s.greetings[address] = make(greetings)
	}
	g = &greeting{conn: nc, address: address, steppedAt: time.Now()}
	g.slow = time.AfterFunc(stepLimit, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.isGreeting(g) && time.Since(g.steppedAt) >= stepLimit {
			s.dismiss(g)
		}
	})
	s.greetings[address][g] = struct{}{}
	return g, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.forget(g)
	}
}

// places is how many greetings there can be at once.
func (s *Service) places() int {
	if s.maxGreetings > 0 {
		return s.maxGreetings
	}
	return maxGreetings
}

// advance notes how far a connection got.
func (s *Service) advance(g *greeting, step int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.isGreeting(g) || step <= g.step {
		return
	}
	g.step, g.steppedAt = step, time.Now()
	g.slow.Reset(stepLimit)
}

// countGreetings returns how many connections there are of those whose address says
// nothing, or of all others. The lock has to be held.
func (s *Service) countGreetings(isShared bool) int {
	if isShared {
		return len(s.greetings[""])
	}
	count := 0
	for address, all := range s.greetings {
		if address != "" {
			count += len(all)
		}
	}
	return count
}

// largest returns the connections of the address that has the most, or of all
// addresses that have as many. The lock has to be held.
func (s *Service) largest(isShared bool) []greetings {
	if isShared {
		return []greetings{s.greetings[""]}
	}
	var most []greetings
	for address, all := range s.greetings {
		switch {
		case address == "" || len(most) > 0 && len(all) < len(most[0]):
		case len(most) > 0 && len(all) == len(most[0]):
			most = append(most, all)
		default:
			most = []greetings{all}
		}
	}
	return most
}

// leastPromising returns the connection that somebody new takes the place of: the
// one that did not get further for longest, and rather one that said nothing at
// all. A creator has one connection and takes each step as soon as the answer is
// there, so a crowd from many addresses pushes out itself.
func leastPromising(candidates ...greetings) *greeting {
	now := time.Now()
	var worst *greeting
	for _, all := range candidates {
		for g := range all {
			if worst == nil || g.isWorse(worst, now) {
				worst = g
			}
		}
	}
	return worst
}

func (g *greeting) isWorse(other *greeting, now time.Time) bool {
	if here, there := g.promise(now), other.promise(now); here != there {
		return here < there
	}
	return g.steppedAt.Before(other.steppedAt)
}

// promise is lowest for a connection that does not get any further, and next for
// one that still has not said anything.
func (g *greeting) promise(now time.Time) int {
	switch idle := now.Sub(g.steppedAt); {
	case idle > stepUsual:
		return 0
	case g.step == stepConnected && idle > firstWord:
		return 1
	}
	return 2
}

// dismiss ends a connection. The lock has to be held.
func (s *Service) dismiss(g *greeting) {
	s.forget(g)
	_ = g.conn.Close()
}

func (s *Service) isGreeting(g *greeting) bool {
	_, isHere := s.greetings[g.address][g]
	return isHere
}

// forget takes a connection off the list, if it still is on it. The lock has to be
// held.
func (s *Service) forget(g *greeting) {
	if !s.isGreeting(g) {
		return
	}
	g.slow.Stop()
	delete(s.greetings[g.address], g)
	if len(s.greetings[g.address]) == 0 {
		delete(s.greetings, g.address)
	}
}
