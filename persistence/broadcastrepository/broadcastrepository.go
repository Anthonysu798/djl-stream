// Package broadcastrepository stores when channels were live.
package broadcastrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// Repository stores broadcasts.
type Repository struct {
	datastore *datastore.Datastore
}

// New returns a Repository.
func New(ds *datastore.Datastore) *Repository {
	return &Repository{datastore: ds}
}

// Start stores a broadcast that has just begun.
func (r *Repository) Start(broadcast models.Broadcast) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	err := r.datastore.GetQueries().AddBroadcast(context.Background(), db.AddBroadcastParams{
		ID:         broadcast.ID,
		ChannelID:  broadcast.ChannelID,
		Title:      broadcast.Title,
		CategoryID: categoryID(broadcast.Category),
		StartedAt:  broadcast.StartedAt.UTC(),
		IpAddress:  broadcast.IPAddress,
	})
	return errors.Join(err, r.setLastLive(broadcast.ChannelID, broadcast.StartedAt))
}

// Describe changes the title and the category of a broadcast.
func (r *Repository) Describe(id, title string, category *models.Category) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	return r.datastore.GetQueries().DescribeBroadcast(context.Background(), db.DescribeBroadcastParams{
		Title:      title,
		CategoryID: categoryID(category),
		ID:         id,
	})
}

// AddAddress stores that a broadcast also comes from another address.
func (r *Repository) AddAddress(id, address string) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	return r.datastore.GetQueries().AddBroadcastAddress(context.Background(), db.AddBroadcastAddressParams{Address: address, ID: id})
}

// AddSample stores how many viewers there are at a time, and the most there have
// been. When the server can't record the end of the broadcast, the latest sample
// counts as that.
func (r *Repository) AddSample(id string, at time.Time, viewers, peakViewers int) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	return r.datastore.GetQueries().AddBroadcastSample(context.Background(), db.AddBroadcastSampleParams{
		PeakViewers: int64(peakViewers),
		Viewers:     int64(viewers),
		SampledAt:   sql.NullTime{Time: at.UTC(), Valid: true},
		ID:          id,
	})
}

// End stores that a broadcast is over.
func (r *Repository) End(id, channelID string, endedAt time.Time, peakViewers int) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.end(id, channelID, endedAt, peakViewers)
}

// EndAll ends the broadcasts that an earlier run of the server left open, and
// returns how many there were.
func (r *Repository) EndAll() (int, error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	open, err := r.datastore.GetQueries().GetOpenBroadcasts(context.Background())
	if err != nil {
		return 0, err
	}
	for _, broadcast := range open {
		endedAt := broadcast.StartedAt
		if broadcast.LastSampleAt.Valid {
			endedAt = broadcast.LastSampleAt.Time
		}
		if err := r.end(broadcast.ID, broadcast.ChannelID, endedAt, 0); err != nil {
			return 0, err
		}
	}
	return len(open), nil
}

// Ended returns the latest broadcasts of a channel that are over.
func (r *Repository) Ended(channelID string, limit int) ([]models.Broadcast, error) {
	rows, err := r.datastore.GetQueries().GetEndedBroadcasts(context.Background(), db.GetEndedBroadcastsParams{
		ChannelID: channelID,
		MaxCount:  int64(max(limit, 0)),
	})
	if err != nil {
		return nil, err
	}
	broadcasts := make([]models.Broadcast, 0, len(rows))
	for _, row := range rows {
		broadcasts = append(broadcasts, toModel(row.Broadcast, row.CategorySlug, row.CategoryName))
	}
	return broadcasts, nil
}

// Since returns the broadcasts of a channel that started at or after a time,
// the newest first, with the one that is still on.
func (r *Repository) Since(channelID string, start time.Time) ([]models.Broadcast, error) {
	rows, err := r.datastore.GetQueries().GetBroadcastsSince(context.Background(), db.GetBroadcastsSinceParams{
		ChannelID: channelID,
		StartedAt: start.UTC(),
	})
	if err != nil {
		return nil, err
	}
	broadcasts := make([]models.Broadcast, 0, len(rows))
	for _, row := range rows {
		broadcasts = append(broadcasts, toModel(row.Broadcast, row.CategorySlug, row.CategoryName))
	}
	return broadcasts, nil
}

// Addresses returns where the broadcasts of a channel came from, by their id, for
// the copy that people can get of their own data.
func (r *Repository) Addresses(channelID string) (map[string]string, error) {
	rows, err := r.datastore.GetQueries().GetBroadcastAddresses(context.Background(), channelID)
	addresses := make(map[string]string, len(rows))
	for _, row := range rows {
		addresses[row.ID] = row.IpAddress
	}
	return addresses, err
}

// end needs the lock of the database, like setLastLive.
func (r *Repository) end(id, channelID string, endedAt time.Time, peakViewers int) error {
	err := r.datastore.GetQueries().EndBroadcast(context.Background(), db.EndBroadcastParams{
		EndedAt:     sql.NullTime{Time: endedAt.UTC(), Valid: true},
		PeakViewers: int64(peakViewers),
		ID:          id,
	})
	return errors.Join(err, r.setLastLive(channelID, endedAt))
}

func (r *Repository) setLastLive(channelID string, at time.Time) error {
	return r.datastore.GetQueries().SetChannelLastLive(context.Background(), db.SetChannelLastLiveParams{
		LastLiveAt: sql.NullTime{Time: at.UTC(), Valid: true},
		ID:         channelID,
	})
}

func toModel(row db.Broadcast, categorySlug, categoryName string) models.Broadcast {
	broadcast := models.Broadcast{
		ID:          row.ID,
		ChannelID:   row.ChannelID,
		Title:       row.Title,
		StartedAt:   row.StartedAt,
		PeakViewers: int(row.PeakViewers),
	}
	if row.EndedAt.Valid {
		broadcast.EndedAt = &row.EndedAt.Time
	}
	if row.ViewerSamples > 0 {
		// Rounded to the nearest.
		broadcast.AverageViewers = int((row.ViewerTotal + row.ViewerSamples/2) / row.ViewerSamples)
	}
	// The category may have been deleted since.
	if categorySlug != "" {
		broadcast.Category = &models.Category{ID: row.CategoryID, Slug: categorySlug, Name: categoryName}
	}
	return broadcast
}

func categoryID(category *models.Category) string {
	if category == nil {
		return ""
	}
	return category.ID
}
