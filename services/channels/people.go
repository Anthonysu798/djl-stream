package channels

import (
	"errors"
	"fmt"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
	"github.com/Anthonysu798/djl-stream/services/levels"
)

const (
	maxModerators      = 50
	maxBanMinutes      = 365 * 24 * 60
	maxBanReasonLength = 200
)

// Person is a follower, a moderator or somebody who is banned.
type Person struct {
	Username string
	Avatar   string
	Level    int
	Since    time.Time
	// Until and Reason are for bans.
	Until  *time.Time
	Reason string
}

// Relation is what somebody is to a channel.
type Relation struct {
	Role       models.ChatRole
	FollowedAt *time.Time
	Banned     bool
	// BannedUntil is nil for a ban without an end.
	BannedUntil *time.Time
}

// Relation returns what an account is to a channel.
func (s *Service) Relation(channelID, accountID string) (Relation, error) {
	member, err := s.repository.Member(channelID, accountID)
	if err != nil {
		return Relation{}, err
	}
	banned, until := s.activeBan(member)
	return Relation{Role: roleOf(member), FollowedAt: member.FollowedAt, Banned: banned, BannedUntil: until}, nil
}

// Profile returns what the owner of a channel says about themselves.
func (s *Service) Profile(channel *models.Channel) (channelrepository.Profile, error) {
	return s.repository.Profile(channel.AccountID)
}

// Follow makes an account follow a channel. It is fine if it does already.
func (s *Service) Follow(accountID string, channel *models.Channel) error {
	if channel.AccountID == accountID {
		return ErrOwnChannel
	}
	if !s.follows.Allow(accountID) {
		return ErrTooMany
	}
	added, err := s.repository.Follow(accountID, channel.ID, s.now())
	if added {
		s.levels.Followed(accountID, channel.ID)
	}
	return err
}

// Unfollow is fine if the account does not follow the channel.
func (s *Service) Unfollow(accountID string, channel *models.Channel) error {
	if !s.follows.Allow(accountID) {
		return ErrTooMany
	}
	_, err := s.repository.Unfollow(accountID, channel.ID)
	return err
}

// Followers returns some followers of a channel, the newest first, and how many
// there are.
func (s *Service) Followers(channelID string, offset, limit int) ([]Person, int, error) {
	total, err := s.repository.FollowerCount(channelID)
	if err != nil {
		return nil, 0, err
	}
	people, err := s.repository.Followers(channelID, offset, limit)
	return toPeople(people), total, err
}

// NewFollowers returns how many of the followers of a channel came on which UTC
// day since start. Days without any are left out.
func (s *Service) NewFollowers(channelID string, start time.Time) (map[string]int, error) {
	return s.repository.NewFollowers(channelID, start)
}

// Ban keeps somebody from chatting in a channel, for good or for some minutes.
// It returns the chat user of that person.
func (s *Service) Ban(channelID, actorID, username string, minutes *int, reason string) (string, error) {
	actor, err := s.requireModerator(channelID, actorID)
	if err != nil {
		return "", err
	}
	reason = cleanLine(reason)
	if isLongerThan(reason, maxBanReasonLength) {
		return "", &InvalidError{Field: "reason", Message: fmt.Sprintf("The reason can have up to %d characters.", maxBanReasonLength)}
	}
	now := s.now()
	var until *time.Time
	if minutes != nil {
		if *minutes < 1 || *minutes > maxBanMinutes {
			return "", &InvalidError{Field: "minutes", Message: fmt.Sprintf("This has to be between 1 and %d.", maxBanMinutes)}
		}
		end := now.Add(time.Duration(*minutes) * time.Minute)
		until = &end
	}

	target, err := s.repository.MemberByUsername(channelID, username)
	if err != nil {
		return "", err
	}
	if target.Owner || target.AccountID == actorID {
		return "", ErrNotAllowed
	}
	err = s.repository.SaveBan(channelrepository.Ban{
		ChannelID: channelID,
		AccountID: target.AccountID,
		Reason:    reason,
		CreatedBy: actorID,
		CreatedAt: now,
		ExpiresAt: until,
	}, actor.Owner)
	if errors.Is(err, channelrepository.ErrIsModerator) {
		return "", ErrNotAllowed
	}
	return target.UserID, err
}

// Unban lets somebody chat again, and returns the chat user of that person. It
// is fine if they could already.
func (s *Service) Unban(channelID, actorID, username string) (string, error) {
	if _, err := s.requireModerator(channelID, actorID); err != nil {
		return "", err
	}
	target, err := s.repository.MemberByUsername(channelID, username)
	if err != nil {
		return "", err
	}
	_, err = s.repository.RemoveBan(channelID, target.AccountID)
	return target.UserID, err
}

// Bans returns some of the bans of a channel that have not ended, the newest
// first, and how many there are.
func (s *Service) Bans(channelID, actorID string, offset, limit int) ([]Person, int, error) {
	if _, err := s.requireModerator(channelID, actorID); err != nil {
		return nil, 0, err
	}
	people, total, err := s.repository.Bans(channelID, s.now(), offset, limit)
	return toPeople(people), total, err
}

// AddModerator gives somebody the role, which only the owner can. It returns
// the chat user of that person.
func (s *Service) AddModerator(channelID, actorID, username string) (string, error) {
	target, err := s.moderatorFor(channelID, actorID, username)
	if err != nil {
		return "", err
	}
	if target.Suspended {
		return "", models.ErrAccountNotFound
	}
	return target.UserID, s.repository.AddModerator(channelID, target.AccountID, s.now(), maxModerators)
}

// RemoveModerator takes the role back, which only the owner can. It returns the
// chat user of that person.
func (s *Service) RemoveModerator(channelID, actorID, username string) (string, error) {
	target, err := s.moderatorFor(channelID, actorID, username)
	if err != nil {
		return "", err
	}
	_, err = s.repository.RemoveModerator(channelID, target.AccountID)
	return target.UserID, err
}

// moderatorFor finds somebody whose role the owner wants to change.
func (s *Service) moderatorFor(channelID, actorID, username string) (*channelrepository.Member, error) {
	actor, err := s.requireModerator(channelID, actorID)
	if err != nil {
		return nil, err
	}
	if !actor.Owner {
		return nil, ErrNotAllowed
	}
	target, err := s.repository.MemberByUsername(channelID, username)
	if err != nil {
		return nil, err
	}
	if target.Owner {
		return nil, &InvalidError{Field: "username", Message: "The owner can do everything that moderators can."}
	}
	return target, nil
}

// Moderators returns the moderators of a channel for its owner and themselves.
func (s *Service) Moderators(channelID, actorID string) ([]Person, error) {
	if _, err := s.requireModerator(channelID, actorID); err != nil {
		return nil, err
	}
	people, err := s.repository.Moderators(channelID)
	return toPeople(people), err
}

// requireModerator returns the owner or a moderator of a channel, and
// ErrNotAllowed for everybody else.
func (s *Service) requireModerator(channelID, accountID string) (*channelrepository.Member, error) {
	member, err := s.repository.Member(channelID, accountID)
	if err != nil {
		return nil, err
	}
	if !member.Owner && !member.Moderator {
		return nil, ErrNotAllowed
	}
	return member, nil
}

func toPeople(rows []channelrepository.Person) []Person {
	people := make([]Person, 0, len(rows))
	for _, row := range rows {
		people = append(people, Person{
			Username: row.Username,
			Avatar:   row.Avatar,
			Level:    levels.ForXP(row.XP),
			Since:    row.Since,
			Until:    row.Until,
			Reason:   row.Reason,
		})
	}
	return people
}
