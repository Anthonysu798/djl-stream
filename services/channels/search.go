package channels

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
)

const (
	maxFoundChannels    = 20
	maxFoundCategories  = 8
	minSearchCharacters = 2
	maxSearchCharacters = 50

	// maxSearchable is how many channels a search looks through for a text in
	// the middle of a handle and for tags, the ones that were live last. The
	// others are found by the start of their handle, which takes an index.
	maxSearchable = 5000
	// searchableAge is how long a new tag can take to be found.
	searchableAge = 10 * time.Second

	maxKnownSearches = 200
	searchAge        = 5 * time.Second
)

// How well something matches a search, the best first.
const (
	rankExact = iota
	rankPrefix
	rankContains
)

// match is a channel that a search found.
type match struct {
	Listing
	rank int
}

// Search finds channels by handle, tag and, while they are live, by title, and
// categories by name. Those that start with the text come first. It finds
// nothing for a text that is too short or too long.
func (s *Service) Search(text string, own *Listing) ([]Listing, []CategoryListing, error) {
	text = strings.ToLower(cleanLine(text))
	if !isLongerThan(text, minSearchCharacters-1) || isLongerThan(text, maxSearchCharacters) {
		return nil, nil, nil
	}
	current, err := s.currentDirectory()
	if err != nil {
		return nil, nil, err
	}
	offline, err := s.known.Get(text, func() ([]match, error) { return s.searchOffline(text, current) })
	if err != nil {
		return nil, nil, err
	}

	// The live ones are sorted already, and so are the others after them.
	found := make([]match, 0, len(offline))
	for _, listing := range current.with(own) {
		if rank, ok := matchChannel(&listing.Channel, text); ok {
			found = append(found, match{listing, rank})
		}
	}
	for _, other := range offline {
		if !current.isLive(other.Channel.ID) {
			found = append(found, other)
		}
	}
	slices.SortStableFunc(found, func(a, b match) int { return cmp.Compare(a.rank, b.rank) })
	channels := make([]Listing, 0, maxFoundChannels)
	for _, listing := range found[:min(len(found), maxFoundChannels)] {
		channels = append(channels, listing.Listing)
	}
	return channels, current.searchCategories(text), nil
}

// searchOffline finds the best matches among the channels that are not live. It
// costs the database the same for every text and any number of channels.
func (s *Service) searchOffline(text string, current *directory) ([]match, error) {
	recent, err := s.searchable.Get(struct{}{}, func() ([]channelrepository.Searchable, error) {
		return s.repository.Searchable(maxSearchable)
	})
	if err != nil {
		return nil, err
	}
	byHandle, err := s.repository.ByHandlePrefix(text, maxFoundChannels+len(current.live))
	if err != nil {
		return nil, err
	}

	ranks := map[string]int{}
	var ids []string
	for _, channels := range [][]channelrepository.Searchable{recent, byHandle} {
		for i := range channels {
			id := channels[i].ID
			rank, ok := matchSearchable(&channels[i], text)
			if _, known := ranks[id]; ok && !known && !current.isLive(id) {
				ranks[id] = rank
				ids = append(ids, id)
			}
		}
	}
	slices.SortStableFunc(ids, func(a, b string) int { return cmp.Compare(ranks[a], ranks[b]) })

	listings, err := s.listInOrder(ids[:min(len(ids), maxFoundChannels)])
	matches := make([]match, 0, len(listings))
	for _, listing := range listings {
		if listing.isThere() {
			matches = append(matches, match{listing, ranks[listing.Channel.ID]})
		}
	}
	return matches, err
}

func matchSearchable(channel *channelrepository.Searchable, text string) (rank int, ok bool) {
	switch {
	case channel.Handle == text:
		return rankExact, true
	case strings.HasPrefix(channel.Handle, text), strings.Contains(channel.Tags, "\n"+text):
		return rankPrefix, true
	default:
		return rankContains, strings.Contains(channel.Handle, text) || strings.Contains(channel.Tags, text)
	}
}

func (d *directory) searchCategories(text string) []CategoryListing {
	found := []CategoryListing{}
	for _, rank := range []int{rankExact, rankPrefix, rankContains} {
		for _, listing := range d.listCategories() {
			if match, ok := matchText(listing.Category.Name, text); ok && match == rank {
				found = append(found, listing)
			}
		}
	}
	return found[:min(len(found), maxFoundCategories)]
}

// matchChannel compares a live channel with a text in lower case, and its title
// too.
func matchChannel(channel *models.Channel, text string) (rank int, ok bool) {
	rank, ok = matchText(channel.Handle, text)
	for _, other := range append([]string{channel.Title}, channel.Tags...) {
		if match, matches := matchText(other, text); matches {
			// Only the handle belongs to one channel alone.
			match = max(match, rankPrefix)
			if !ok || match < rank {
				rank, ok = match, true
			}
		}
	}
	return rank, ok
}

func matchText(candidate, text string) (rank int, ok bool) {
	candidate = strings.ToLower(candidate)
	switch {
	case candidate == text:
		return rankExact, true
	case strings.HasPrefix(candidate, text):
		return rankPrefix, true
	default:
		return rankContains, strings.Contains(candidate, text)
	}
}
