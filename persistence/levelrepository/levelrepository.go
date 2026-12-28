// Package levelrepository stores experience and streaks.
package levelrepository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// ErrAlreadyClaimed is returned for a second daily reward on the same day.
var ErrAlreadyClaimed = errors.New("the reward of today was claimed already")

// onlyOnce is the day of what can be earned a single time.
const onlyOnce = ""

// Repository stores levels.
type Repository struct {
	datastore *datastore.Datastore
}

// New returns a Repository.
func New(ds *datastore.Datastore) *Repository {
	return &Repository{datastore: ds}
}

// Level is what an account has earned.
type Level struct {
	XP            int
	StreakDays    int
	LongestStreak int
	// LastClaimDay is the UTC day of the latest daily reward, or empty.
	LastClaimDay string
}

// Award is experience for something an account did.
type Award struct {
	AccountID string
	// Day is a UTC day as YYYY-MM-DD.
	Day    string
	Source string
	XP     int
	// Limit is how much the source gives per day.
	Limit int
	// Once names what the award is for if it is only given a single time.
	Once string
}

// Claim is a daily reward.
type Claim struct {
	AccountID string
	Day       string
	Source    string
	// Reward returns the streak and the experience that follow from the level
	// before the claim.
	Reward func(before Level) (streak, xp int)
	// KeepSince is the oldest day that is still needed after it.
	KeepSince string
}

// Get returns models.ErrAccountNotFound for an account that does not exist.
func (r *Repository) Get(accountID string) (Level, error) {
	return level(r.datastore.GetQueries().GetAccountLevel(context.Background(), accountID))
}

// EarnedOn returns what an account earned on a day from each source.
func (r *Repository) EarnedOn(accountID, day string) (map[string]int, error) {
	rows, err := r.datastore.GetQueries().GetXPOfDay(context.Background(), db.GetXPOfDayParams{AccountID: accountID, Day: day})
	earned := make(map[string]int, len(rows))
	for _, row := range rows {
		earned[row.Source] = int(row.Xp)
	}
	return earned, err
}

// DaysWith returns the days since one on which a source gave something, the
// earliest first.
func (r *Repository) DaysWith(accountID, source, since string) ([]string, error) {
	return r.datastore.GetQueries().GetDaysWithXP(context.Background(), db.GetDaysWithXPParams{
		AccountID: accountID,
		Day:       since,
		Source:    source,
	})
}

// Gain is experience from one source on one day.
type Gain struct {
	// Day is empty for what is only earned once.
	Day    string
	Source string
	// Channel is the one that was followed, if it still can be seen.
	Channel string
	XP      int
}

// Gains returns everything that is stored about what an account earned.
func (r *Repository) Gains(accountID string) ([]Gain, error) {
	rows, err := r.datastore.GetQueries().GetAllXPDays(context.Background(), accountID)
	gains := make([]Gain, 0, len(rows))
	for _, row := range rows {
		// The id of the channel says nothing to anybody.
		source, _, _ := strings.Cut(row.Source, ":")
		gains = append(gains, Gain{Day: row.Day, Source: source, Channel: row.Channel, XP: int(row.Xp)})
	}
	return gains, err
}

// Give adds what the limit of the day leaves of an award, and returns the
// experience the account has after it.
func (r *Repository) Give(award Award) (int, error) {
	total := 0
	err := r.transaction(func(ctx context.Context, queries *db.Queries) error {
		gained, err := remaining(ctx, queries, award)
		if err != nil {
			return err
		}
		// This comes first, because it fails for an account that was deleted.
		after, err := queries.AddXP(ctx, db.AddXPParams{Gained: gained, AccountID: award.AccountID})
		if errors.Is(err, sql.ErrNoRows) {
			return models.ErrAccountNotFound
		}
		if err != nil {
			return err
		}
		total = int(after)

		if award.Once != "" {
			// Above the limit too, or it would only have to be repeated tomorrow.
			err = queries.AddXPOfDay(ctx, db.AddXPOfDayParams{AccountID: award.AccountID, Day: onlyOnce, Source: award.Once, Xp: gained})
		}
		if err != nil || gained == 0 {
			return err
		}
		return queries.AddXPOfDay(ctx, db.AddXPOfDayParams{AccountID: award.AccountID, Day: award.Day, Source: award.Source, Xp: gained})
	})
	return total, err
}

// remaining returns how much of an award is not above the limit of the day, and
// nothing for one that was given before and works once.
func remaining(ctx context.Context, queries *db.Queries, award Award) (int64, error) {
	if award.Once != "" {
		_, err := queries.GetXPOfSource(ctx, db.GetXPOfSourceParams{AccountID: award.AccountID, Day: onlyOnce, Source: award.Once})
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
	}
	earned, err := queries.GetXPOfSource(ctx, db.GetXPOfSourceParams{AccountID: award.AccountID, Day: award.Day, Source: award.Source})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	return int64(max(0, min(award.XP, award.Limit-int(earned)))), nil
}

// SaveClaim gives a daily reward once a day, and returns the level after it.
func (r *Repository) SaveClaim(claim Claim) (Level, error) {
	var after Level
	err := r.transaction(func(ctx context.Context, queries *db.Queries) error {
		before, err := level(queries.GetAccountLevel(ctx, claim.AccountID))
		if err != nil {
			return err
		}
		// A later day means that the clock was set back.
		if before.LastClaimDay >= claim.Day {
			return ErrAlreadyClaimed
		}

		streak, xp := claim.Reward(before)
		after, err = level(queries.SaveClaim(ctx, db.SaveClaimParams{
			Gained:     int64(xp),
			StreakDays: int64(streak),
			Day:        claim.Day,
			AccountID:  claim.AccountID,
		}))
		if err != nil {
			return err
		}
		if err := queries.AddXPOfDay(ctx, db.AddXPOfDayParams{AccountID: claim.AccountID, Day: claim.Day, Source: claim.Source, Xp: int64(xp)}); err != nil {
			return err
		}
		return queries.RemoveOldXPDays(ctx, db.RemoveOldXPDaysParams{AccountID: claim.AccountID, Day: claim.KeepSince})
	})
	return after, err
}

// transaction runs statements that belong together. They must use nothing but
// the queries they are given, because the database has one connection.
func (r *Repository) transaction(statements func(context.Context, *db.Queries) error) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	tx, err := r.datastore.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	if err := statements(context.Background(), r.datastore.GetQueries().WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

func level(row db.AccountLevel, err error) (Level, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Level{}, models.ErrAccountNotFound
	}
	if err != nil {
		return Level{}, err
	}
	return Level{
		XP:            int(row.Xp),
		StreakDays:    int(row.StreakDays),
		LongestStreak: int(row.LongestStreak),
		LastClaimDay:  row.LastClaimDay,
	}, nil
}
