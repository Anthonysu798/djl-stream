package accountrepository

import (
	"context"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
)

// Listed is an account as the admin sees it.
type Listed struct {
	Account       models.Account
	ChannelID     string
	FollowerCount int
	// LastSeenAt is nil when nobody is signed in.
	LastSeenAt *time.Time
}

// Filter picks accounts for List.
type Filter struct {
	// Search is looked for in usernames and email addresses.
	Search        string
	OnlySuspended bool
	Offset, Limit int
}

// List returns a page of the accounts, the newest first, and how many there are
// on all pages.
func (r *Repository) List(filter Filter) ([]Listed, int, error) {
	ctx, q := context.Background(), r.datastore.GetQueries()
	search := strings.ToLower(filter.Search)
	onlySuspended := int64(0)
	if filter.OnlySuspended {
		onlySuspended = 1
	}

	total, err := q.CountAccounts(ctx, db.CountAccountsParams{Search: search, OnlySuspended: onlySuspended})
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.GetAccountsPage(ctx, db.GetAccountsPageParams{
		Search:        search,
		OnlySuspended: onlySuspended,
		PageOffset:    int64(filter.Offset),
		PageLimit:     int64(filter.Limit),
	})
	if err != nil {
		return nil, 0, err
	}

	accounts := make([]Listed, 0, len(rows))
	for _, row := range rows {
		accounts = append(accounts, Listed{Account: *toAccount(row.Account), ChannelID: row.ChannelID, FollowerCount: int(row.FollowerCount)})
	}
	return accounts, int(total), r.addLastSeen(accounts)
}

// OfChannels returns the accounts of these channels, the newest first.
func (r *Repository) OfChannels(channelIDs []string) ([]Listed, error) {
	if len(channelIDs) == 0 {
		return nil, nil
	}
	rows, err := r.datastore.GetQueries().GetAccountsOfChannels(context.Background(), channelIDs)
	if err != nil {
		return nil, err
	}
	accounts := make([]Listed, 0, len(rows))
	for _, row := range rows {
		accounts = append(accounts, Listed{Account: *toAccount(row.Account), ChannelID: row.ChannelID, FollowerCount: int(row.FollowerCount)})
	}
	return accounts, r.addLastSeen(accounts)
}

func (r *Repository) addLastSeen(accounts []Listed) error {
	if len(accounts) == 0 {
		return nil
	}
	ids := make([]string, 0, len(accounts))
	for i := range accounts {
		ids = append(ids, accounts[i].Account.ID)
	}
	rows, err := r.datastore.GetQueries().GetLastSeenOfAccounts(context.Background(), ids)
	if err != nil {
		return err
	}

	lastSeen := make(map[string]time.Time, len(ids))
	for _, row := range rows {
		if row.LastSeenAt.After(lastSeen[row.AccountID]) {
			lastSeen[row.AccountID] = row.LastSeenAt
		}
	}
	for i := range accounts {
		if seen, ok := lastSeen[accounts[i].Account.ID]; ok {
			accounts[i].LastSeenAt = &seen
		}
	}
	return nil
}
