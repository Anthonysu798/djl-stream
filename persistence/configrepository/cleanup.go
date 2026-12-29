package configrepository

import (
	"database/sql"
	"errors"
	"time"
)

// GetCleanupSeen returns the latest time that services/cleanup has seen on the clock.
// It is zero before the first.
func (r *SqlConfigRepository) GetCleanupSeen() (time.Time, error) {
	text, err := r.datastore.GetString(cleanupSeenKey)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, text)
}

// SetCleanupSeen saves it.
func (r *SqlConfigRepository) SetCleanupSeen(at time.Time) error {
	return r.datastore.SetString(cleanupSeenKey, at.UTC().Format(time.RFC3339))
}
