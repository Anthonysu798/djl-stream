package safety

import (
	"net/netip"
	"regexp"
	"strings"

	log "github.com/sirupsen/logrus"
	"golang.org/x/net/idna"

	"github.com/Anthonysu798/djl-stream/models"
)

const (
	// maxBlocked keeps the check fast, as it reads all of them.
	maxBlocked = 5000

	maxBlockNoteLength = 200

	// A customer has at least this much of IPv6 and gets a new address in it every
	// day, so a single address says nothing.
	customerBits6 = 64

	// The largest ranges that can be blocked.
	minBits4 = 8
	minBits6 = 16
)

// domainForm does not end in a number. What does is an address with a mistake.
var domainForm = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+([a-z]{2,63}|xn--[a-z0-9-]{1,59})$`)

// Block keeps an email domain, an address or a range from signing up and going
// live. A single IPv6 address stands for the network of that customer.
func (s *Service) Block(value, note string) (*models.BlockedSource, error) {
	kind, value, err := parseSource(value)
	if err != nil {
		return nil, err
	}
	if blocked, err := parseRange(value); err == nil && s.hasProxy != nil && s.hasProxy(blocked) {
		return nil, ErrSourceIsProxy
	}
	return s.repository.Block(models.BlockedSource{
		Kind:      kind,
		Value:     value,
		Note:      cleanNote(note, maxBlockNoteLength),
		CreatedAt: s.now(),
	}, maxBlocked)
}

// Unblock lets a source in again, and returns what it was.
func (s *Service) Unblock(id string) (string, error) {
	return s.repository.Unblock(id)
}

// Blocked returns everything that is blocked, the latest first.
func (s *Service) Blocked() ([]models.BlockedSource, error) {
	return s.repository.Blocked()
}

// MaySignUp implements models.Gate.
func (s *Service) MaySignUp(email, ipAddress string) (bool, error) {
	if blocked, err := s.isAddressBlocked(ipAddress); blocked || err != nil {
		return false, err
	}
	blocked, err := s.isDomainBlocked(email)
	return !blocked && err == nil, err
}

// MayGoLive implements models.Gate.
func (s *Service) MayGoLive(accountID, ipAddress string) (bool, error) {
	account, err := s.accounts.ByID(accountID)
	if err != nil {
		return false, err
	}
	return s.MaySignUp(account.Email, ipAddress)
}

func (s *Service) isDomainBlocked(email string) (bool, error) {
	domains, err := s.repository.BlockedValues(models.BlockedDomain)
	if err != nil {
		return false, err
	}
	own := "." + strings.ToLower(email[strings.LastIndex(email, "@")+1:])
	for _, domain := range domains {
		// Whoever has a domain also has all names within it.
		if strings.HasSuffix(own, "."+domain) {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) isAddressBlocked(ipAddress string) (bool, error) {
	address, err := netip.ParseAddr(ipAddress)
	if err != nil {
		// Nothing is known about where this comes from.
		return false, nil //nolint:nilerr
	}
	address = address.Unmap().WithZone("")
	ranges, err := s.repository.BlockedValues(models.BlockedAddress)
	if err != nil {
		return false, err
	}
	for _, value := range ranges {
		blocked, err := parseRange(value)
		if err != nil {
			log.Errorf("the blocked range %q can't be read: %v", value, err)
			continue
		}
		if blocked.Contains(address) {
			return true, nil
		}
	}
	return false, nil
}

// parseSource tells what somebody typed, and returns it in the form that is
// stored.
func parseSource(typed string) (models.BlockedKind, string, error) {
	typed = strings.ToLower(strings.TrimSpace(typed))
	if blocked, err := parseRange(typed); err == nil {
		smallest := minBits4
		if blocked.Addr().Is6() {
			smallest = minBits6
		}
		if blocked.Bits() < smallest {
			return "", "", ErrSourceTooLarge
		}
		if blocked.Addr().Is4() && blocked.IsSingleIP() {
			return models.BlockedAddress, blocked.Addr().String(), nil
		}
		return models.BlockedAddress, blocked.String(), nil
	}

	// People paste whole addresses, or write *.example.com.
	domain := strings.TrimPrefix(typed[strings.LastIndex(typed, "@")+1:], "*.")
	domain, err := idna.Lookup.ToASCII(domain)
	if err != nil || len(domain) > 253 || !domainForm.MatchString(domain) {
		return "", "", ErrSource
	}
	return models.BlockedDomain, domain, nil
}

// parseRange reads an address or a range.
func parseRange(text string) (netip.Prefix, error) {
	if strings.Contains(text, "/") {
		blocked, err := netip.ParsePrefix(text)
		if err != nil {
			return netip.Prefix{}, err
		}
		if blocked.Addr().Is4In6() && blocked.Bits() >= 96 {
			blocked = netip.PrefixFrom(blocked.Addr().Unmap(), blocked.Bits()-96)
		}
		return blocked.Masked(), nil
	}
	address, err := netip.ParseAddr(text)
	if err != nil {
		return netip.Prefix{}, err
	}
	address = address.Unmap().WithZone("")
	if address.Is4() {
		return address.Prefix(address.BitLen())
	}
	return address.Prefix(customerBits6)
}
