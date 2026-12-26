package channelrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
)

// Errors for what does not exist.
var (
	ErrCategoryNotFound = errors.New("there is no such category")
	ErrReportNotFound   = errors.New("there is no such report")
)

// Report is a complaint about a channel.
type Report struct {
	ID string
	// Channel is the handle of the channel and Reporter a username.
	Channel string
	// AccountID is the account that the channel belongs to.
	AccountID string
	Reporter  string
	Reason    string
	Details   string
	CreatedAt time.Time
}

// Categories returns all of them in the order the operator wants.
func (r *Repository) Categories() ([]models.Category, error) {
	rows, err := r.datastore.GetQueries().GetCategories(context.Background())
	categories := make([]models.Category, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, models.Category{ID: row.ID, Slug: row.Slug, Name: row.Name})
	}
	return categories, err
}

// CategoryBySlug returns ErrCategoryNotFound when there is none.
func (r *Repository) CategoryBySlug(slug string) (*models.Category, error) {
	return category(r.datastore.GetQueries().GetCategoryBySlug(context.Background(), slug))
}

func category(row db.Category, err error) (*models.Category, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}
	return &models.Category{ID: row.ID, Slug: row.Slug, Name: row.Name}, nil
}

// SaveCategory renames a category, or adds it after the others.
func (r *Repository) SaveCategory(slug, name string) error {
	return r.transaction(func(queries *db.Queries) error {
		renamed, err := queries.RenameCategory(context.Background(), db.RenameCategoryParams{Name: name, Slug: slug})
		if err != nil || renamed > 0 {
			return err
		}
		return queries.AddCategory(context.Background(), db.AddCategoryParams{ID: slug, Slug: slug, Name: name})
	})
}

// DeleteCategory deletes a category. Its channels are left without one.
func (r *Repository) DeleteCategory(slug string) error {
	return r.transaction(func(queries *db.Queries) error {
		deleted, err := category(queries.GetCategoryBySlug(context.Background(), slug))
		if err != nil {
			return err
		}
		if err := queries.RemoveCategoryFromChannels(context.Background(), deleted.ID); err != nil {
			return err
		}
		return queries.DeleteCategory(context.Background(), deleted.ID)
	})
}

// AddReport saves a report, unless the reporter has an open one about the same
// channel. channelID and reporterID are ids, unlike the names in a Report.
func (r *Repository) AddReport(channelID, reporterID string, report Report) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	_, err := r.datastore.GetQueries().AddChannelReport(context.Background(), db.AddChannelReportParams{
		ID:         report.ID,
		Reason:     report.Reason,
		Details:    report.Details,
		CreatedAt:  report.CreatedAt.UTC(),
		ReporterID: reporterID,
		ChannelID:  channelID,
	})
	return err
}

// OpenReports returns the reports nobody has handled, the oldest first.
func (r *Repository) OpenReports(limit int) ([]Report, error) {
	rows, err := r.datastore.GetQueries().GetOpenChannelReports(context.Background(), int64(limit))
	reports := make([]Report, 0, len(rows))
	for _, row := range rows {
		reports = append(reports, Report(row))
	}
	return reports, err
}

// ResolveReport marks a report as handled. It is fine if it was already.
func (r *Repository) ResolveReport(id string, now time.Time) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	resolved, err := r.datastore.GetQueries().ResolveChannelReport(context.Background(), db.ResolveChannelReportParams{
		ResolvedAt: toNullTime(&now),
		ID:         id,
	})
	if err == nil && resolved == 0 {
		return ErrReportNotFound
	}
	return err
}
