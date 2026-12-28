// Package safetyrepository stores what the operator did, and who can't sign up or
// go live.
package safetyrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/teris-io/shortid"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// Reasons for not changing what is blocked.
var (
	ErrAlreadyBlocked = errors.New("this is blocked already")
	ErrNotBlocked     = errors.New("this is not blocked")
	ErrTooManyBlocked = errors.New("there are too many blocked sources")
)

// Repository stores what keeps the site safe.
type Repository struct {
	datastore *datastore.Datastore
}

// New returns a Repository.
func New(ds *datastore.Datastore) *Repository {
	return &Repository{datastore: ds}
}

// AddAction writes down something that the operator did.
func (r *Repository) AddAction(action models.AdminAction) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().AddAdminAction(context.Background(), db.AddAdminActionParams{
		CreatedAt: action.CreatedAt.UTC(),
		Action:    string(action.Action),
		Target:    action.Target,
		Note:      action.Note,
		IpAddress: action.IPAddress,
	})
}

// Actions returns some of what the operator did, the latest first, and how much
// there is.
func (r *Repository) Actions(offset, limit int) ([]models.AdminAction, int, error) {
	total, err := r.datastore.GetQueries().CountAdminActions(context.Background())
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.datastore.GetQueries().GetAdminActions(context.Background(), db.GetAdminActionsParams{Limit: int64(limit), Offset: int64(offset)})
	actions := make([]models.AdminAction, 0, len(rows))
	for _, row := range rows {
		actions = append(actions, models.AdminAction{
			ID:        row.ID,
			CreatedAt: row.CreatedAt,
			Action:    models.AdminActionKind(row.Action),
			Target:    row.Target,
			Note:      row.Note,
			IPAddress: row.IpAddress,
		})
	}
	return actions, int(total), err
}

// DeleteActionsBefore forgets what the operator did up to a time.
func (r *Repository) DeleteActionsBefore(before time.Time) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().DeleteOldAdminActions(context.Background(), before.UTC())
}

// DeleteReportsHandledBefore forgets the reports that were handled up to a time.
func (r *Repository) DeleteReportsHandledBefore(before time.Time) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().DeleteOldChannelReports(context.Background(), sql.NullTime{Time: before.UTC(), Valid: true})
}

// ClearAddressesOfBroadcastsBefore forgets where the broadcasts came from that
// ended up to a time.
func (r *Repository) ClearAddressesOfBroadcastsBefore(before time.Time) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().ClearOldBroadcastAddresses(context.Background(), sql.NullTime{Time: before.UTC(), Valid: true})
}

// Block adds a source, unless there are limit already. It fills in the ID.
func (r *Repository) Block(source models.BlockedSource, limit int) (*models.BlockedSource, error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	count, err := r.datastore.GetQueries().CountBlockedSources(context.Background())
	if err != nil {
		return nil, err
	}
	if int(count) >= limit {
		return nil, ErrTooManyBlocked
	}
	if source.ID, err = shortid.Generate(); err != nil {
		return nil, err
	}
	added, err := r.datastore.GetQueries().AddBlockedSource(context.Background(), db.AddBlockedSourceParams{
		ID:        source.ID,
		Kind:      string(source.Kind),
		Value:     source.Value,
		Note:      source.Note,
		CreatedAt: source.CreatedAt.UTC(),
	})
	if err == nil && added == 0 {
		err = ErrAlreadyBlocked
	}
	return &source, err
}

// Unblock removes a source and returns its value.
func (r *Repository) Unblock(id string) (string, error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	removed, err := r.datastore.GetQueries().DeleteBlockedSource(context.Background(), id)
	if err != nil {
		return "", err
	}
	if len(removed) == 0 {
		return "", ErrNotBlocked
	}
	return removed[0], nil
}

// Blocked returns all sources, the latest first.
func (r *Repository) Blocked() ([]models.BlockedSource, error) {
	rows, err := r.datastore.GetQueries().GetBlockedSources(context.Background())
	sources := make([]models.BlockedSource, 0, len(rows))
	for _, row := range rows {
		sources = append(sources, models.BlockedSource{
			ID:        row.ID,
			Kind:      models.BlockedKind(row.Kind),
			Value:     row.Value,
			Note:      row.Note,
			CreatedAt: row.CreatedAt,
		})
	}
	return sources, err
}

// BlockedValues returns the values of all sources of a kind.
func (r *Repository) BlockedValues(kind models.BlockedKind) ([]string, error) {
	return r.datastore.GetQueries().GetBlockedValues(context.Background(), string(kind))
}
