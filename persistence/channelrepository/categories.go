package channelrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
)

// Errors for what does not exist or makes no sense.
var (
	ErrCategoryNotFound = errors.New("there is no such category")
	ErrReportNotFound   = errors.New("there is no such report")
	ErrMessageNotFound  = errors.New("there is no such message")
	ErrOwnMessage       = errors.New("the message is by the reporter")
)

// Report is a complaint about a channel, or about a message in its chat.
type Report struct {
	ID string
	// Channel is the handle of the channel. It is empty when the channel is gone,
	// which only a report about a message outlives.
	Channel string
	// AccountID is the account that it is about, and Username its name: the owner
	// of the channel, or the author of the message. They are empty for the server's
	// own channel.
	AccountID string
	Username  string
	// Reporter is a username.
	Reporter  string
	Reason    string
	Details   string
	CreatedAt time.Time
	// Urgent is set for a reason that can't wait.
	Urgent bool
	// BroadcastID is the broadcast that was live, or empty. Reports that are read
	// have its title and start instead, unless it is gone.
	BroadcastID        string
	BroadcastTitle     string
	BroadcastStartedAt *time.Time
	// Message is nil when it is about the channel.
	Message *ReportedMessage
}

// ReportedMessage is a copy of a chat message.
type ReportedMessage struct {
	// Body is HTML.
	Body   string
	SentAt *time.Time
	// Hidden is set when it was hidden before the report.
	Hidden bool
}

func reportedMessage(row db.ChannelReport) *ReportedMessage {
	if row.MessageID == "" {
		return nil
	}
	message := &ReportedMessage{Body: row.MessageBody, Hidden: row.MessageHidden}
	if row.MessageAt.Valid {
		sentAt := row.MessageAt.Time.UTC()
		message.SentAt = &sentAt
	}
	return message
}

// reportedHandle returns the address of the channel that a report has. owner is
// empty when there is no such account.
func reportedHandle(channelID, owner string) string {
	if channelID == models.MainChannelID {
		return models.MainChannelHandle
	}
	return owner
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

// AddReport saves a report about a channel and tells whether it did. Somebody can
// have one open report about a channel, and one more for each urgent reason.
// channelID and reporterID are ids, unlike the names in a Report. The AccountID is
// that of the owner.
func (r *Repository) AddReport(channelID, reporterID string, report Report) (added bool, err error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	count, err := r.datastore.GetQueries().AddChannelReport(context.Background(), db.AddChannelReportParams{
		ID:          report.ID,
		ChannelID:   channelID,
		AccountID:   report.AccountID,
		Reason:      report.Reason,
		Details:     report.Details,
		CreatedAt:   report.CreatedAt.UTC(),
		BroadcastID: report.BroadcastID,
		Urgent:      report.Urgent,
		ReporterID:  reporterID,
	})
	return count > 0, err
}

// AddMessageReport saves a report about a message in the chat of a channel, with a
// copy of the message, and tells whether it did. Somebody can have as many about a
// message as AddReport allows about a channel. It returns ErrMessageNotFound for a
// message that is not stored, or whose author has no account anymore, and
// ErrOwnMessage for one of the reporter.
func (r *Repository) AddMessageReport(channelID, messageID, reporterID string, report Report) (added bool, err error) {
	err = r.transaction(func(queries *db.Queries) error {
		ctx := context.Background()
		author, err := queries.GetMessageAuthor(ctx, db.GetMessageAuthorParams{MessageID: messageID, ChannelID: channelID})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMessageNotFound
		}
		if err != nil {
			return err
		}
		if author == reporterID {
			return ErrOwnMessage
		}
		count, err := queries.AddMessageReport(ctx, db.AddMessageReportParams{
			ID:          report.ID,
			Reason:      report.Reason,
			Details:     report.Details,
			CreatedAt:   report.CreatedAt.UTC(),
			BroadcastID: report.BroadcastID,
			Urgent:      report.Urgent,
			ReporterID:  reporterID,
			MessageID:   messageID,
		})
		added = count > 0
		return err
	})
	return added, err
}

// OpenReports returns the reports nobody has handled: the urgent ones first, then
// the oldest.
func (r *Repository) OpenReports(limit int) ([]Report, error) {
	rows, err := r.datastore.GetQueries().GetOpenChannelReports(context.Background(), int64(limit))
	reports := make([]Report, 0, len(rows))
	for _, row := range rows {
		reports = append(reports, Report{
			ID:                 row.ChannelReport.ID,
			Channel:            reportedHandle(row.ChannelReport.ChannelID, row.Channel),
			AccountID:          row.ChannelReport.AccountID,
			Username:           row.Username,
			Reporter:           row.Reporter,
			Reason:             row.ChannelReport.Reason,
			Details:            row.ChannelReport.Details,
			CreatedAt:          row.ChannelReport.CreatedAt,
			Urgent:             row.ChannelReport.Urgent,
			BroadcastTitle:     row.BroadcastTitle,
			BroadcastStartedAt: toTime(row.BroadcastStartedAt),
			Message:            reportedMessage(row.ChannelReport),
		})
	}
	return reports, err
}

// CountOpenReports returns how many reports nobody has handled, and how many of
// them are urgent.
func (r *Repository) CountOpenReports() (total, urgent int, err error) {
	count, err := r.datastore.GetQueries().CountOpenChannelReports(context.Background())
	return int(count.Total), int(count.Urgent), err
}

// ResolveReport marks a report as handled and returns the username of whom it was
// about, or the handle of the server's own channel. It is fine if it was handled already, which changed says.
func (r *Repository) ResolveReport(id, resolution string, now time.Time) (username string, changed bool, err error) {
	err = r.transaction(func(queries *db.Queries) error {
		ctx := context.Background()
		var err error
		if username, err = queries.GetReportedAccount(ctx, id); errors.Is(err, sql.ErrNoRows) {
			return ErrReportNotFound
		} else if err != nil {
			return err
		}
		if username == "" {
			username = models.MainChannelHandle
		}
		resolved, err := queries.ResolveChannelReport(ctx, db.ResolveChannelReportParams{
			ResolvedAt: toNullTime(&now),
			Resolution: resolution,
			ID:         id,
		})
		changed = resolved > 0
		return err
	})
	return username, changed, err
}
