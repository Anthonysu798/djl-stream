// Package levels gives people experience, levels and a daily streak.
package levels

import (
	"errors"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/levelrepository"
)

// ErrAlreadyClaimed is returned for a second daily reward on the same UTC day.
var ErrAlreadyClaimed = levelrepository.ErrAlreadyClaimed

// Where experience comes from.
const (
	SourceWatch  = "watch"
	SourceChat   = "chat"
	SourceFollow = "follow"
	SourceStream = "stream"
	SourceDaily  = "daily"
)

// What people get, and the most they get per UTC day.
const (
	watchXP, watchLimit   = 10, 240
	chatXP, chatLimit     = 5, 100
	followXP, followLimit = 10, 50
	streamXP, streamLimit = 20, 240

	watchPeriod  = 5 * time.Minute
	chatPeriod   = time.Minute
	streamPeriod = 10 * time.Minute

	// Reports that are further apart than this don't belong together. They come
	// every 30 seconds and every minute, but browsers slow down hidden tabs.
	watchGap  = 90 * time.Second
	streamGap = 150 * time.Second

	dailyXP, streakXP = 50, 10
	maxStreakBonus    = 7
	claimedDaysShown  = 7
)

const dayFormat = "2006-01-02"

// Deps are what the service needs.
type Deps struct {
	Repository *levelrepository.Repository
}

// Service keeps levels.
type Service struct {
	repository *levelrepository.Repository
	experience *experienceCache
	watching   *stopwatch
	streaming  *stopwatch
	chatting   *stopwatch
	now        func() time.Time
}

var _ models.Activity = (*Service)(nil)

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{
		repository: deps.Repository,
		experience: newExperienceCache(),
		watching:   newStopwatch(watchPeriod, watchGap),
		streaming:  newStopwatch(streamPeriod, streamGap),
		chatting:   newStopwatch(chatPeriod, 0),
		now:        time.Now,
	}
}

// Earned is what one source gave on a day.
type Earned struct {
	Source string
	XP     int
	Limit  int
}

// Details are everything about the level of an account.
type Details struct {
	Summary       models.LevelSummary
	LongestStreak int
	Today         []Earned
	// ClaimedDays are the days of the last seven with a claimed reward.
	ClaimedDays []string
}

// Level returns the level of an account. It is cheap enough to ask for every
// chat message.
func (s *Service) Level(accountID string) int {
	if xp, known := s.experience.get(accountID); known {
		return ForXP(xp)
	}
	level, err := s.repository.Get(accountID)
	if err != nil {
		if !errors.Is(err, models.ErrAccountNotFound) {
			log.Errorln("unable to read a level:", err)
		}
		return 1
	}
	s.experience.raise(accountID, level.XP)
	return ForXP(level.XP)
}

// Summary returns how far an account is.
func (s *Service) Summary(accountID string) (models.LevelSummary, error) {
	level, err := s.repository.Get(accountID)
	if err != nil {
		return models.LevelSummary{Level: 1}, err
	}
	return summarize(level, s.now().UTC()), nil
}

// Details returns everything about the level of an account.
func (s *Service) Details(accountID string) (Details, error) {
	level, err := s.repository.Get(accountID)
	if err != nil {
		return Details{}, err
	}
	return s.details(accountID, level)
}

// Gains returns everything that is stored about what an account earned.
func (s *Service) Gains(accountID string) ([]levelrepository.Gain, error) {
	return s.repository.Gains(accountID)
}

// ClaimDaily gives the reward of today, once.
func (s *Service) ClaimDaily(accountID string) (Details, error) {
	now := s.now().UTC()
	level, err := s.repository.SaveClaim(levelrepository.Claim{
		AccountID: accountID,
		Day:       now.Format(dayFormat),
		Source:    SourceDaily,
		Reward: func(before levelrepository.Level) (streak, xp int) {
			streak = runningStreak(before, now) + 1
			return streak, dailyReward(streak)
		},
		KeepSince: firstDayShown(now),
	})
	if err != nil {
		return Details{}, err
	}
	s.experience.raise(accountID, level.XP)
	return s.details(accountID, level)
}

func (s *Service) details(accountID string, level levelrepository.Level) (Details, error) {
	now := s.now().UTC()
	earned, err := s.repository.EarnedOn(accountID, now.Format(dayFormat))
	if err != nil {
		return Details{}, err
	}
	claimed, err := s.repository.DaysWith(accountID, SourceDaily, firstDayShown(now))
	if err != nil {
		return Details{}, err
	}

	details := Details{
		Summary:       summarize(level, now),
		LongestStreak: level.LongestStreak,
		ClaimedDays:   claimed,
	}
	daily := details.Summary.NextReward
	if !details.Summary.CanClaim {
		daily = earned[SourceDaily]
	}
	for _, source := range []Earned{
		{Source: SourceWatch, Limit: watchLimit},
		{Source: SourceChat, Limit: chatLimit},
		{Source: SourceFollow, Limit: followLimit},
		{Source: SourceStream, Limit: streamLimit},
		{Source: SourceDaily, Limit: daily},
	} {
		source.XP = earned[source.Source]
		details.Today = append(details.Today, source)
	}
	return details, nil
}

// Chatted implements models.Activity.
func (s *Service) Chatted(accountID string) {
	if s.chatting.first(accountID, s.now()) {
		s.give(levelrepository.Award{AccountID: accountID, Source: SourceChat, XP: chatXP, Limit: chatLimit})
	}
}

// Watched implements models.Activity.
func (s *Service) Watched(accountID string) {
	if s.watching.full(accountID, s.now()) {
		s.give(levelrepository.Award{AccountID: accountID, Source: SourceWatch, XP: watchXP, Limit: watchLimit})
	}
}

// Followed implements models.Activity. Following the same channel again gives
// nothing.
func (s *Service) Followed(accountID, channelID string) {
	s.give(levelrepository.Award{
		AccountID: accountID,
		Source:    SourceFollow,
		XP:        followXP,
		Limit:     followLimit,
		Once:      SourceFollow + ":" + channelID,
	})
}

// Streamed implements models.Activity.
func (s *Service) Streamed(accountID string) {
	if s.streaming.full(accountID, s.now()) {
		s.give(levelrepository.Award{AccountID: accountID, Source: SourceStream, XP: streamXP, Limit: streamLimit})
	}
}

func (s *Service) give(award levelrepository.Award) {
	award.Day = s.now().UTC().Format(dayFormat)
	xp, err := s.repository.Give(award)
	if errors.Is(err, models.ErrAccountNotFound) {
		return
	}
	if err != nil {
		log.Errorf("unable to give experience for %s: %v", award.Source, err)
		return
	}
	s.experience.raise(award.AccountID, xp)
}
