package channels

import (
	"slices"
	"sync"
	"time"

	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
)

// The list of all channels. Anybody can ask for it with any filter, and the
// database has one connection for everybody, so what an answer can cost must
// not depend on the question or on the number of channels.

const (
	// maxOfflineListed is how much of a list is kept. The sitemap has that many.
	maxOfflineListed = 1000
	maxOfflineLists  = 50
	offlineAge       = 5 * time.Second
	// offlinePart is how many channels are read at once, whatever page was
	// asked for. Otherwise each offset would be another question.
	offlinePart = 60
)

// offlineList has the channels that match a filter and are not live.
type offlineList struct {
	ids []string

	mu sync.Mutex
	// parts are the listings of offlinePart ids each, once somebody saw them.
	parts map[int][]Listing
}

// offlineList returns the start of the list for a filter.
func (s *Service) offlineList(filter channelrepository.Filter, current *directory) (*offlineList, error) {
	return s.offline.Get(filter, func() (*offlineList, error) {
		ids, err := s.repository.Listed(filter, maxOfflineListed+len(current.live))
		if err != nil {
			return nil, err
		}
		ids = slices.DeleteFunc(ids, current.isLive)
		return &offlineList{ids: ids[:min(len(ids), maxOfflineListed)], parts: map[int][]Listing{}}, nil
	})
}

// offlinePage returns part of a list, without the channels that went live or
// were deleted since it was made.
func (s *Service) offlinePage(list *offlineList, current *directory, offset, limit int) ([]Listing, error) {
	end := min(offset+limit, len(list.ids))
	page := make([]Listing, 0, max(0, end-offset))
	for offset < end {
		part, err := s.offlinePart(list, offset/offlinePart)
		if err != nil {
			return nil, err
		}
		first := offset % offlinePart
		last := min(first+end-offset, len(part))
		for _, listing := range part[first:last] {
			if listing.isThere() && !current.isLive(listing.Channel.ID) {
				page = append(page, listing)
			}
		}
		offset += last - first
	}
	return page, nil
}

func (s *Service) offlinePart(list *offlineList, number int) ([]Listing, error) {
	list.mu.Lock()
	defer list.mu.Unlock()
	if part, known := list.parts[number]; known {
		return part, nil
	}
	start := number * offlinePart
	part, err := s.listInOrder(list.ids[start:min(start+offlinePart, len(list.ids))])
	if err == nil {
		list.parts[number] = part
	}
	return part, err
}

// listInOrder returns a listing for each id. Where there is no such channel
// anymore, or none for visitors, isThere is false.
func (s *Service) listInOrder(ids []string) ([]Listing, error) {
	channels, err := s.repository.ByIDs(ids)
	if err != nil {
		return nil, err
	}
	places := make(map[string]int, len(ids))
	for i, id := range ids {
		places[id] = i
	}
	listings := make([]Listing, len(ids))
	for _, listing := range toListings(channels, nil) {
		if !listing.Channel.Suspended {
			listings[places[listing.Channel.ID]] = listing
		}
	}
	return listings, nil
}

func (l *Listing) isThere() bool {
	return l.Channel.ID != ""
}
