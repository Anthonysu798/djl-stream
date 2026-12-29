// Package channels keeps what a channel is: its details, chat rules, followers,
// moderators and bans.
package channels

import (
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/levels"
	"github.com/Anthonysu798/djl-stream/utils"
)

// Errors that say why something was refused.
var (
	// ErrNotAllowed is for somebody without the role that it takes.
	ErrNotAllowed = errors.New("this takes another role in the channel")
	ErrOwnChannel = errors.New("this does not work with one's own channel")
	ErrTooMany    = errors.New("too many attempts")

	ErrTooManyModerators = channelrepository.ErrTooManyModerators
	ErrCategoryNotFound  = channelrepository.ErrCategoryNotFound
	ErrReportNotFound    = channelrepository.ErrReportNotFound
	ErrMessageNotFound   = channelrepository.ErrMessageNotFound
	ErrOwnMessage        = channelrepository.ErrOwnMessage
)

// InvalidError is returned for a value that can't be saved.
type InvalidError struct {
	// Field is its name in the API.
	Field   string
	Message string
}

func (e *InvalidError) Error() string { return e.Message }

// How often people can do what others notice or what costs something.
const (
	followsPerHour   = 60
	reportsPerHour   = 10
	keyResetsPerHour = 5

	// These are for visitors, by the keys of utils.RateLimitKeys. All of them
	// share the second number when their addresses may be made up.
	searchesPerPeriod, sharedSearchesPerPeriod = 30, 600
	searchPeriod                               = 10 * time.Second
	listsPerPeriod, sharedListsPerPeriod       = 300, 12000
	listPeriod                                 = time.Minute
)

// Deps are what the service needs.
type Deps struct {
	Repository       *channelrepository.Repository
	Accounts         *accounts.Service
	Levels           *levels.Service
	ConfigRepository configrepository.ConfigRepository
	// Alarm hears about urgent reports. Without one nobody does.
	Alarm Alarm
}

// Alarm tells the operator that something can't wait.
type Alarm interface {
	// confirmed is about the address of the reporter.
	UrgentReport(confirmed bool)
}

// Service knows the channels.
type Service struct {
	repository       *channelrepository.Repository
	accounts         *accounts.Service
	levels           *levels.Service
	configRepository configrepository.ConfigRepository
	live             models.LiveChannels
	alarm            Alarm

	directory directoryCache
	// offline has lists of channels that are not live, known the channels that
	// a search found, and searchable what searches look through.
	offline    *utils.RecentCache[channelrepository.Filter, *offlineList]
	known      *utils.RecentCache[string, []match]
	searchable *utils.RecentCache[struct{}, []channelrepository.Searchable]

	follows   *utils.RateLimiter
	reports   *utils.RateLimiter
	keyResets *utils.RateLimiter
	searches  *utils.RateLimiter
	lists     *utils.RateLimiter
	now       func() time.Time
}

var (
	_ models.ChannelDirectory = (*Service)(nil)
	_ models.ChatRooms        = (*Service)(nil)
)

// New returns a Service. Call SetLive before using it.
func New(deps Deps) *Service {
	s := &Service{
		repository:       deps.Repository,
		accounts:         deps.Accounts,
		levels:           deps.Levels,
		configRepository: deps.ConfigRepository,
		alarm:            deps.Alarm,
		follows:          utils.NewRateLimiter(followsPerHour, 0, time.Hour),
		reports:          utils.NewRateLimiter(reportsPerHour, 0, time.Hour),
		keyResets:        utils.NewRateLimiter(keyResetsPerHour, 0, time.Hour),
		searches:         utils.NewRateLimiter(searchesPerPeriod, sharedSearchesPerPeriod, searchPeriod),
		lists:            utils.NewRateLimiter(listsPerPeriod, sharedListsPerPeriod, listPeriod),
		now:              time.Now,
	}
	clock := func() time.Time { return s.now() }
	s.offline = utils.NewRecentCache[channelrepository.Filter, *offlineList](maxOfflineLists, offlineAge, clock)
	s.known = utils.NewRecentCache[string, []match](maxKnownSearches, searchAge, clock)
	s.searchable = utils.NewRecentCache[struct{}, []channelrepository.Searchable](1, searchableAge, clock)
	return s
}

// ProfileCleared forgets what lists still have of the texts of a channel.
func (s *Service) ProfileCleared() {
	s.categoriesChanged()
	s.searchable.Clear()
}

// AllowSearch reports whether a visitor may search now. keys are those of
// utils.RateLimitKeys.
func (s *Service) AllowSearch(keys []string) bool {
	return allowAll(s.searches, keys)
}

// AllowList reports whether a visitor may ask for a list of channels now.
func (s *Service) AllowList(keys []string) bool {
	return allowAll(s.lists, keys)
}

// allowAll records an event for every key and reports whether that is within the
// limit of each. If not, it records nothing.
func allowAll(limiter *utils.RateLimiter, keys []string) bool {
	for i, key := range keys {
		if !limiter.Allow(key) {
			for _, earlier := range keys[:i] {
				limiter.Forgive(earlier)
			}
			return false
		}
	}
	return true
}

// SetLive resolves the cycle with the service that runs the broadcasts, which
// looks up channels here.
func (s *Service) SetLive(live models.LiveChannels) {
	s.live = live
}

// ChannelByStreamKey implements models.ChannelDirectory. It finds suspended
// channels too, so that the creator can be told why the stream was refused.
func (s *Service) ChannelByStreamKey(streamKey string) (*models.Channel, error) {
	return s.complete(s.repository.ByStreamKeyHash(models.HashChannelStreamKey(streamKey)))
}

// ChannelByID implements models.ChannelDirectory. It finds suspended channels
// too.
func (s *Service) ChannelByID(channelID string) (*models.Channel, error) {
	return s.complete(s.repository.ByID(channelID))
}

// ChannelByAccountID finds the channel of an account, suspended or not.
func (s *Service) ChannelByAccountID(accountID string) (*models.Channel, error) {
	return s.complete(s.repository.ByAccountID(accountID))
}

// ChannelByHandle finds the channel at an address, which does not mind upper
// and lower case. A suspended channel is not there for visitors.
func (s *Service) ChannelByHandle(handle string) (*models.Channel, error) {
	channel, err := s.complete(s.repository.ByHandle(handle))
	if err == nil && channel.Suspended {
		return nil, models.ErrChannelNotFound
	}
	return channel, err
}

func (s *Service) complete(channel *models.Channel, err error) (*models.Channel, error) {
	if err != nil {
		return nil, err
	}
	channel.EmailVerified = channel.EmailVerified || !s.accounts.EmailRequired()
	return channel, nil
}

// ChatRoom implements models.ChatRooms. Nobody gets into the chat of a
// suspended channel.
func (s *Service) ChatRoom(channelID string) (*models.ChatRoom, error) {
	channel, err := s.repository.ByID(channelID)
	if err != nil {
		return nil, err
	}
	if channel.Suspended {
		return nil, models.ErrChannelNotFound
	}
	return &models.ChatRoom{
		ChannelID:   channel.ID,
		Handle:      channel.Handle,
		OwnerUserID: channel.OwnerUserID,
		Settings:    channel.Chat,
	}, nil
}

// ChatMember implements models.ChatRooms.
func (s *Service) ChatMember(channelID, userID string) (*models.ChatMember, error) {
	member, err := s.repository.MemberByUserID(channelID, userID)
	if err != nil {
		return nil, err
	}
	banned, until := s.activeBan(member)
	return &models.ChatMember{
		AccountID:        member.AccountID,
		Username:         member.Username,
		Role:             roleOf(member),
		Level:            levels.ForXP(member.XP),
		AccountCreatedAt: member.CreatedAt,
		FollowedAt:       member.FollowedAt,
		MayChat:          member.EmailVerified || !s.accounts.EmailRequired(),
		Suspended:        member.Suspended,
		Banned:           banned,
		BannedUntil:      until,
	}, nil
}

func roleOf(member *channelrepository.Member) models.ChatRole {
	switch {
	case member.Owner:
		return models.ChatRoleOwner
	case member.Moderator:
		return models.ChatRoleModerator
	default:
		return ""
	}
}

// activeBan leaves out a ban that has ended.
func (s *Service) activeBan(member *channelrepository.Member) (banned bool, until *time.Time) {
	if !member.Banned || (member.BannedUntil != nil && !member.BannedUntil.After(s.now())) {
		return false, nil
	}
	return true, member.BannedUntil
}
