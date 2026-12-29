// Package siteclockrepository stores for how long the site has been on, all runs of
// the server together. People can only come back or confirm something while it is,
// and unlike the time of day nobody sets it. It is in the database like what is
// compared with it, so an old backup has both as they were.
package siteclockrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// Repository stores the clock.
type Repository struct {
	datastore *datastore.Datastore
}

// New returns a Repository.
func New(ds *datastore.Datastore) *Repository {
	return &Repository{datastore: ds}
}

// Advance adds a time that the site was on, in whole seconds. It returns what the
// clock says then, and when it was last cleaned up, which is negative for never.
//
// A clock that is lost starts again at the latest time that something was stored
// with. That is not after the right one, so nobody loses time.
func (r *Repository) Advance(by time.Duration) (now, cleanedAt time.Duration, err error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	ctx, q := context.Background(), r.datastore.GetQueries()

	seconds := int64(max(by, 0) / time.Second)
	row, err := q.AdvanceSiteClock(ctx, seconds)
	if errors.Is(err, sql.ErrNoRows) {
		log.Warnln("The time that the site was on is lost, so it goes on from the latest one that is known.")
		if err := q.RestoreSiteClock(ctx); err != nil {
			return 0, 0, err
		}
		row, err = q.AdvanceSiteClock(ctx, seconds)
	}
	if err != nil {
		return 0, 0, err
	}
	cleanedAt = -1
	if row.CleanedAt.Valid {
		cleanedAt = time.Duration(row.CleanedAt.Int64) * time.Second
	}
	return time.Duration(row.Seconds) * time.Second, cleanedAt, nil
}

// SetCleaned remembers that it was cleaned up now.
func (r *Repository) SetCleaned() error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().SetSiteCleaned(context.Background())
}
