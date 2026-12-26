package channelrepository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
)

// Errors of a change that the people in a channel don't allow.
var (
	ErrIsModerator       = errors.New("this is a moderator of the channel")
	ErrTooManyModerators = errors.New("the channel has too many moderators")
)

// Member is what an account is to a channel.
type Member struct {
	AccountID     string
	UserID        string
	Username      string
	XP            int
	CreatedAt     time.Time
	EmailVerified bool
	Suspended     bool
	Owner         bool
	Moderator     bool
	FollowedAt    *time.Time
	// Banned does not look at the time: BannedUntil may have passed.
	Banned      bool
	BannedUntil *time.Time
}

// Ban keeps an account from chatting in a channel.
type Ban struct {
	ChannelID string
	AccountID string
	Reason    string
	// CreatedBy is the account that decided it.
	CreatedBy string
	CreatedAt time.Time
	// ExpiresAt is nil for a ban without an end.
	ExpiresAt *time.Time
}

// MemberByUserID finds somebody by their chat user.
func (r *Repository) MemberByUserID(channelID, userID string) (*Member, error) {
	accountID, err := r.datastore.GetQueries().GetMemberIDByUserID(context.Background(), userID)
	return r.memberOf(channelID, accountID, err)
}

// MemberByUsername does not mind upper and lower case.
func (r *Repository) MemberByUsername(channelID, username string) (*Member, error) {
	accountID, err := r.datastore.GetQueries().GetMemberIDByUsername(context.Background(), strings.ToLower(username))
	return r.memberOf(channelID, accountID, err)
}

// Member returns models.ErrAccountNotFound or models.ErrChannelNotFound when
// one of them does not exist. The server's own channel has no people, so there
// everybody is a stranger.
func (r *Repository) Member(channelID, accountID string) (*Member, error) {
	return r.memberOf(channelID, accountID, nil)
}

func (r *Repository) memberOf(channelID, accountID string, err error) (*Member, error) {
	var row db.GetChannelMemberRow
	if err == nil {
		row, err = r.datastore.GetQueries().GetChannelMember(context.Background(), db.GetChannelMemberParams{
			ChannelID: channelID,
			AccountID: accountID,
		})
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	if row.OwnerID == "" && channelID != models.MainChannelID {
		return nil, models.ErrChannelNotFound
	}
	return &Member{
		AccountID:     row.ID,
		UserID:        row.UserID,
		Username:      row.Username,
		XP:            int(row.Xp),
		CreatedAt:     row.CreatedAt,
		EmailVerified: row.EmailVerifiedAt.Valid,
		Suspended:     row.SuspendedAt.Valid,
		Owner:         row.OwnerID == row.ID,
		Moderator:     row.ModeratorSince.Valid,
		FollowedAt:    toTime(row.FollowedAt),
		Banned:        row.BannedAt.Valid,
		BannedUntil:   toTime(row.BannedUntil),
	}, nil
}

// SaveBan adds or replaces a ban. A moderator loses that role with it when
// demote is set, and can't be banned otherwise.
func (r *Repository) SaveBan(ban Ban, demote bool) error {
	return r.transaction(func(queries *db.Queries) error {
		ctx := context.Background()
		who := db.IsChannelModeratorParams{ChannelID: ban.ChannelID, AccountID: ban.AccountID}
		if demote {
			if _, err := queries.RemoveChannelModerator(ctx, db.RemoveChannelModeratorParams(who)); err != nil {
				return err
			}
		} else if moderator, err := queries.IsChannelModerator(ctx, who); err != nil {
			return err
		} else if moderator > 0 {
			return ErrIsModerator
		}

		if err := queries.RemoveExpiredChannelBans(ctx, db.RemoveExpiredChannelBansParams{
			ChannelID: ban.ChannelID,
			ExpiresAt: toNullTime(&ban.CreatedAt),
		}); err != nil {
			return err
		}
		saved, err := queries.SaveChannelBan(ctx, db.SaveChannelBanParams{
			Reason:    ban.Reason,
			CreatedBy: ban.CreatedBy,
			CreatedAt: ban.CreatedAt.UTC(),
			ExpiresAt: toNullTime(ban.ExpiresAt),
			AccountID: ban.AccountID,
			ChannelID: ban.ChannelID,
		})
		if err == nil && saved == 0 {
			return models.ErrAccountNotFound
		}
		return err
	})
}

// RemoveBan reports whether there was a ban.
func (r *Repository) RemoveBan(channelID, accountID string) (bool, error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	removed, err := r.datastore.GetQueries().RemoveChannelBan(context.Background(), db.RemoveChannelBanParams{
		ChannelID: channelID,
		AccountID: accountID,
	})
	return removed > 0, err
}

// Bans returns some of those that have not ended, the newest first, and how
// many there are.
func (r *Repository) Bans(channelID string, now time.Time, offset, limit int) ([]Person, int, error) {
	total, err := r.datastore.GetQueries().CountChannelBans(context.Background(), db.CountChannelBansParams{
		ChannelID: channelID,
		ExpiresAt: toNullTime(&now),
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.datastore.GetQueries().GetChannelBans(context.Background(), db.GetChannelBansParams{
		ChannelID: channelID,
		ExpiresAt: toNullTime(&now),
		Limit:     int64(limit),
		Offset:    int64(offset),
	})
	people := make([]Person, 0, len(rows))
	for _, row := range rows {
		people = append(people, Person{
			Username: row.Username,
			Avatar:   row.Avatar,
			XP:       int(row.Xp),
			Since:    row.CreatedAt,
			Until:    toTime(row.ExpiresAt),
			Reason:   row.Reason,
		})
	}
	return people, int(total), err
}

// AddModerator makes an account a moderator, unless that would be more than
// limit. A ban ends with it. It is fine if the account is one already.
func (r *Repository) AddModerator(channelID, accountID string, now time.Time, limit int) error {
	return r.transaction(func(queries *db.Queries) error {
		ctx := context.Background()
		who := db.IsChannelModeratorParams{ChannelID: channelID, AccountID: accountID}
		if already, err := queries.IsChannelModerator(ctx, who); err != nil || already > 0 {
			return err
		}
		count, err := queries.CountChannelModerators(ctx, channelID)
		if err != nil {
			return err
		}
		if int(count) >= limit {
			return ErrTooManyModerators
		}
		if _, err := queries.RemoveChannelBan(ctx, db.RemoveChannelBanParams(who)); err != nil {
			return err
		}
		added, err := queries.AddChannelModerator(ctx, db.AddChannelModeratorParams{
			CreatedAt: now.UTC(),
			AccountID: accountID,
			ChannelID: channelID,
		})
		if err == nil && added == 0 {
			return models.ErrAccountNotFound
		}
		return err
	})
}

// RemoveModerator reports whether the account was a moderator.
func (r *Repository) RemoveModerator(channelID, accountID string) (bool, error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	removed, err := r.datastore.GetQueries().RemoveChannelModerator(context.Background(), db.RemoveChannelModeratorParams{
		ChannelID: channelID,
		AccountID: accountID,
	})
	return removed > 0, err
}

// Moderators returns all moderators of a channel, the longest serving first.
func (r *Repository) Moderators(channelID string) ([]Person, error) {
	rows, err := r.datastore.GetQueries().GetChannelModerators(context.Background(), channelID)
	people := make([]Person, 0, len(rows))
	for _, row := range rows {
		people = append(people, Person{Username: row.Username, Avatar: row.Avatar, XP: int(row.Xp), Since: row.CreatedAt})
	}
	return people, err
}
