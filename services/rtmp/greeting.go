package rtmp

import (
	"net"
	"time"
)

const (
	// maxGreetings is how many connections there can be that did not say yet what
	// they want to publish, and maxGreetingsPerAddress how many from one address.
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

// greet keeps track of a connection until leave is called. A new one always gets a
// place: when all are taken, the least promising one has to go. Otherwise
// strangers who say nothing could keep every creator out.
func (s *Service) greet(nc net.Conn, address string) (g *greeting, leave func()) {
	// Visitors on a private address can be all there are, for example with Docker
	// Desktop, so they only have the limit of all together.
	if ip := net.ParseIP(hostOf(nc)); ip == nil || ip.IsLoopback() || ip.IsPrivate() {
		address = ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if address != "" && s.greetingsOf[address] >= maxGreetingsPerAddress {
		s.dismiss(s.leastPromising(address))
	} else if len(s.greetings) >= s.places() {
		s.dismiss(s.leastPromising(""))
	}

	if s.greetings == nil {
		s.greetings = make(map[*greeting]struct{})
		s.greetingsOf = make(map[string]int)
	}
	g = &greeting{conn: nc, address: address, steppedAt: time.Now()}
	g.slow = time.AfterFunc(stepLimit, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, isHere := s.greetings[g]; isHere && time.Since(g.steppedAt) >= stepLimit {
			s.dismiss(g)
		}
	})
	s.greetings[g] = struct{}{}
	s.greetingsOf[address]++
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
	if _, isHere := s.greetings[g]; !isHere || step <= g.step {
		return
	}
	g.step, g.steppedAt = step, time.Now()
	g.slow.Reset(stepLimit)
}

// leastPromising returns the connection that somebody new takes the place of. From
// one address, or from all with an empty one, it is of the address with the most
// connections. Of those it is the one that did not get further for longest, and
// rather one that said nothing at all. A creator has one connection and takes each
// step as soon as the answer is there, so a crowd from many addresses pushes out
// itself. The lock has to be held.
func (s *Service) leastPromising(address string) *greeting {
	now := time.Now()
	var worst *greeting
	for g := range s.greetings {
		if address != "" && g.address != address {
			continue
		}
		if worst == nil || s.isWorse(g, worst, now) {
			worst = g
		}
	}
	return worst
}

func (s *Service) isWorse(a, b *greeting, now time.Time) bool {
	if here, there := s.greetingsOf[a.address], s.greetingsOf[b.address]; here != there {
		return here > there
	}
	if here, there := a.promise(now), b.promise(now); here != there {
		return here < there
	}
	return a.steppedAt.Before(b.steppedAt)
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

// forget takes a connection off the list, if it still is on it. The lock has to be
// held.
func (s *Service) forget(g *greeting) {
	if _, isHere := s.greetings[g]; !isHere {
		return
	}
	g.slow.Stop()
	delete(s.greetings, g)
	if s.greetingsOf[g.address]--; s.greetingsOf[g.address] == 0 {
		delete(s.greetingsOf, g.address)
	}
}
