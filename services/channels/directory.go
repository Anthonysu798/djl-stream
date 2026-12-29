package channels

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
)

const (
	// directoryAge is how old an answer about what is live can be. The start
	// page of every visitor asks for it.
	directoryAge = 2 * time.Second

	// MaxListed is the longest page of channels.
	MaxListed = 60

	// maxOffset is how far anybody can go into the list of all channels.
	maxOffset = 600

	maxFollowedListed = 1000
)

// Listing is a channel in a list. Live is nil for one that is not on the air.
type Listing struct {
	Channel   models.Channel
	Live      *models.LiveChannel
	Followers int
}

// CategoryListing is a category with what is live in it.
type CategoryListing struct {
	Category models.Category
	Channels int
	Viewers  int
}

// Query says which channels to list.
type Query struct {
	CategorySlug string
	Language     string
	// Newest sorts by the start of the stream, and not by viewers.
	Newest bool
	// All adds the channels that are not live, the ones that were last first.
	All    bool
	Offset int
	Limit  int
}

// directoryCache keeps what is live for a moment. It has nothing in it that
// depends on who asks.
type directoryCache struct {
	mu      sync.Mutex
	content *directory
	expires time.Time
}

type directory struct {
	// live are the channels on the air, without suspended ones and the server's
	// own, the most watched first.
	live       []Listing
	categories []models.Category
}

func (c *directoryCache) forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.content = nil
}

// currentDirectory returns what is live. Callers must not change it.
func (s *Service) currentDirectory() (*directory, error) {
	c := &s.directory
	// Whoever comes while it is being read waits for the same answer.
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.content != nil && s.now().Before(c.expires) {
		return c.content, nil
	}
	content, err := s.readDirectory()
	if err != nil {
		return nil, err
	}
	c.content, c.expires = content, s.now().Add(directoryAge)
	return content, nil
}

func (s *Service) readDirectory() (*directory, error) {
	categories, err := s.repository.Categories()
	if err != nil {
		return nil, err
	}

	live := s.live.Live()
	ids := make([]string, 0, len(live))
	for _, channel := range live {
		ids = append(ids, channel.ChannelID)
	}
	channels, err := s.repository.ByIDs(ids)
	if err != nil {
		return nil, err
	}
	channels = slices.DeleteFunc(channels, func(channel models.Channel) bool { return channel.Suspended })
	listings := toListings(channels, live)
	sortLive(listings, false)
	return &directory{live: listings, categories: categories}, nil
}

// toListings adds to channels what is live.
func toListings(channels []models.Channel, live []models.LiveChannel) []Listing {
	onAir := make(map[string]*models.LiveChannel, len(live))
	for i := range live {
		onAir[live[i].ChannelID] = &live[i]
	}
	listings := make([]Listing, 0, len(channels))
	for i := range channels {
		// Lists don't show the chat rules, which can be long.
		channels[i].Chat = models.ChatSettings{}
		listings = append(listings, Listing{Channel: channels[i], Live: onAir[channels[i].ID], Followers: channels[i].Followers})
	}
	return listings
}

// sortLive puts live channels first. The order of the others stays.
func sortLive(listings []Listing, newest bool) {
	slices.SortStableFunc(listings, func(a, b Listing) int {
		if a.Live == nil || b.Live == nil {
			return cmp.Compare(boolToInt(a.Live == nil), boolToInt(b.Live == nil))
		}
		viewers := cmp.Compare(b.Live.Viewers, a.Live.Viewers)
		start := b.Live.StartedAt.Compare(a.Live.StartedAt)
		if newest {
			viewers, start = start, viewers
		}
		return cmp.Or(viewers, start, strings.Compare(a.Channel.ID, b.Channel.ID))
	})
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// Describe returns one channel the way lists have it.
func (s *Service) Describe(channel *models.Channel) (Listing, error) {
	followers, err := s.repository.FollowerCount(channel.ID)
	listing := Listing{Channel: *channel, Followers: followers}
	if live, on := s.live.LiveChannel(channel.ID); on {
		listing.Live = &live
	}
	return listing, err
}

// IsLiveForSearchEngines reports whether a channel is live and search engines may
// show it.
func (s *Service) IsLiveForSearchEngines(channelID string) bool {
	current, err := s.currentDirectory()
	return err == nil && slices.ContainsFunc(current.live, func(listing Listing) bool {
		return listing.Channel.ID == channelID && listing.Channel.SearchEngines
	})
}

// ForSearchEngines returns the channels that search engines may show and that are
// live or were since then. Those with a stream from before that come first.
func (s *Service) ForSearchEngines(since time.Time, limit int) ([]channelrepository.LastLive, error) {
	recent, err := s.repository.ForSearchEngines(since, limit)
	if err != nil {
		return nil, err
	}
	current, err := s.currentDirectory()
	if err != nil {
		return nil, err
	}
	var long []channelrepository.LastLive
	for _, listing := range current.live {
		// The time in the database is the start until the stream ends.
		if listing.Channel.SearchEngines && listing.Live.StartedAt.Before(since) {
			long = append(long, channelrepository.LastLive{Handle: listing.Channel.Handle, LastLiveAt: listing.Live.StartedAt})
		}
	}
	all := slices.Concat(long, recent)
	return all[:min(len(all), limit)], nil
}

// List returns a page of the channels that match and how many can be reached.
// own is the server's own channel while it is to be listed, and nil otherwise.
func (s *Service) List(query Query, own *Listing) ([]Listing, int, error) {
	language, ok := normalizeLanguage(query.Language)
	if !ok {
		return nil, 0, &InvalidError{Field: "language", Message: "This is not a language."}
	}
	current, err := s.currentDirectory()
	if err != nil {
		return nil, 0, err
	}
	filter := channelrepository.Filter{Language: language}
	if query.CategorySlug != "" {
		category := current.category(query.CategorySlug)
		if category == nil {
			return nil, 0, nil
		}
		filter.CategoryID = category.ID
	}

	live := make([]Listing, 0, len(current.live)+1)
	for _, listing := range current.with(own) {
		if filter.Matches(&listing.Channel) {
			live = append(live, listing)
		}
	}
	sortLive(live, query.Newest)
	start := min(query.Offset, len(live))
	page := live[start:min(start+query.Limit, len(live))]
	if !query.All {
		return page, len(live), nil
	}

	offline, err := s.offlineList(filter, current)
	if err != nil {
		return nil, 0, err
	}
	total := min(len(live)+len(offline.ids), maxOffset+query.Limit)
	if query.Offset > maxOffset {
		return nil, total, nil
	}
	rest, err := s.offlinePage(offline, current, max(0, query.Offset-len(live)), query.Limit-len(page))
	return append(slices.Clip(page), rest...), total, err
}

func (d *directory) category(slug string) *models.Category {
	for i := range d.categories {
		if d.categories[i].Slug == slug {
			return &d.categories[i]
		}
	}
	return nil
}

func (d *directory) isLive(channelID string) bool {
	return slices.ContainsFunc(d.live, func(listing Listing) bool { return listing.Channel.ID == channelID })
}

// with returns the live channels and the server's own.
func (d *directory) with(own *Listing) []Listing {
	if own == nil {
		return d.live
	}
	return append(slices.Clip(d.live), *own)
}

// Totals returns how many channels are live and how many people watch them.
func (s *Service) Totals(own *Listing) (streaming, watching int, err error) {
	current, err := s.currentDirectory()
	if err != nil {
		return 0, 0, err
	}
	for _, listing := range current.with(own) {
		streaming++
		watching += listing.Live.Viewers
	}
	return streaming, watching, nil
}

// Followed returns the channels that an account follows, live ones first, and
// how many there are.
func (s *Service) Followed(accountID string) ([]Listing, int, error) {
	channels, total, err := s.repository.Followed(accountID, maxFollowedListed)
	if err != nil {
		return nil, 0, err
	}
	listings := toListings(channels, s.live.Live())
	sortLive(listings, false)
	return listings, total, nil
}

// Categories returns all categories, the most watched first.
func (s *Service) Categories() ([]CategoryListing, error) {
	current, err := s.currentDirectory()
	if err != nil {
		return nil, err
	}
	return current.listCategories(), nil
}

func (d *directory) listCategories() []CategoryListing {
	listings := make([]CategoryListing, 0, len(d.categories))
	index := make(map[string]int, len(d.categories))
	for i, category := range d.categories {
		index[category.ID] = i
		listings = append(listings, CategoryListing{Category: category})
	}
	for i := range d.live {
		category := d.live[i].Channel.Category
		if category == nil {
			continue
		}
		if position, exists := index[category.ID]; exists {
			listings[position].Channels++
			listings[position].Viewers += d.live[i].Live.Viewers
		}
	}
	// Equal ones stay in the order the operator wants.
	slices.SortStableFunc(listings, func(a, b CategoryListing) int { return cmp.Compare(b.Viewers, a.Viewers) })
	return listings
}

// Category returns one category with what is live in it.
func (s *Service) Category(slug string) (CategoryListing, error) {
	categories, err := s.Categories()
	if err != nil {
		return CategoryListing{}, err
	}
	for _, listing := range categories {
		if listing.Category.Slug == slug {
			return listing, nil
		}
	}
	return CategoryListing{}, ErrCategoryNotFound
}
