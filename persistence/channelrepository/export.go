package channelrepository

import (
	"context"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
)

// Link is what an account is to the channel of somebody else.
type Link struct {
	Channel string
	Since   time.Time
	// Until and Reason are for bans.
	Until  *time.Time
	Reason string
}

// BanMade is a ban that an account decided as a moderator.
type BanMade struct {
	Channel, Username, Reason string
	Since                     time.Time
	Until                     *time.Time
}

// ReportSent is a complaint of an account about a channel.
type ReportSent struct {
	Channel, Reason, Details string
	CreatedAt                time.Time
}

// Export is what is stored about an account in connection with the channels of
// others.
type Export struct {
	Following   []Link
	ModeratorOf []Link
	BannedFrom  []Link
	BansMade    []BanMade
	Reports     []ReportSent
}

// Export returns it for the copy that people can get of their own data. Who
// banned them is left out, because that is about somebody else.
func (r *Repository) Export(accountID string) (Export, error) {
	var export Export
	err := r.transaction(func(q *db.Queries) error {
		ctx := context.Background()
		follows, err := q.GetFollowsOfAccount(ctx, accountID)
		if err != nil {
			return err
		}
		for _, row := range follows {
			export.Following = append(export.Following, Link{Channel: row.Username, Since: row.CreatedAt})
		}
		roles, err := q.GetModeratorRolesOfAccount(ctx, accountID)
		if err != nil {
			return err
		}
		for _, row := range roles {
			export.ModeratorOf = append(export.ModeratorOf, Link{Channel: row.Username, Since: row.CreatedAt})
		}
		bans, err := q.GetBansOfAccount(ctx, accountID)
		if err != nil {
			return err
		}
		for _, row := range bans {
			export.BannedFrom = append(export.BannedFrom, Link{Channel: row.Username, Since: row.CreatedAt, Until: toTime(row.ExpiresAt), Reason: row.Reason})
		}
		return addWhatWasDone(ctx, q, accountID, &export)
	})
	return export, err
}

func addWhatWasDone(ctx context.Context, q *db.Queries, accountID string, export *Export) error {
	bans, err := q.GetBansMadeElsewhere(ctx, accountID)
	if err != nil {
		return err
	}
	for _, row := range bans {
		export.BansMade = append(export.BansMade, BanMade{
			Channel: row.Channel, Username: row.Username, Reason: row.Reason, Since: row.CreatedAt, Until: toTime(row.ExpiresAt),
		})
	}
	reports, err := q.GetReportsOfAccount(ctx, accountID)
	if err != nil {
		return err
	}
	for _, row := range reports {
		export.Reports = append(export.Reports, ReportSent(row))
	}
	return nil
}
