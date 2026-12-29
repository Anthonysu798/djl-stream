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
	ErrTooManyReports   = errors.New("the reporter has too many open reports")
)

// MaxOpenReportsOfOne is how many open reports one account can have, and as many
// urgent ones, so that nobody who reported a lot of spam is refused with something
// that can't wait.
const MaxOpenReportsOfOne = 20

// Report is a complaint about a channel, or about a message in its chat.
type Report struct {
	ID string
	// Channel is the handle of the channel. It is empty when the channel is gone,
	// which only a report about a message outlives.
	Channel string
	// AccountID is the account that it is about, and Username its name: the owner
	// of the channel, or the author of the message. They are empty for the server's
	// own channel, and for a message whose author had deleted their account.
	AccountID string
	Username  string
	// Suspended is set while that account is suspended.
	Suspended bool
	// Reporter is a username.
	Reporter  string
	Reason    string
	Details   string
	CreatedAt time.Time
	// Urgent is set for a reason that can't wait.
	Urgent bool
	// Confirmed is set when the reporter had a confirmed address, or nobody needed
	// one. It is not read back.
	Confirmed bool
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
// have one open report about a channel, and one more for each urgent reason, but
// not more than MaxOpenReportsOfOne. channelID and reporterID are ids,
// unlike the names in a Report. The AccountID is that of the owner.
func (r *Repository) AddReport(channelID, reporterID string, report Report) (added bool, err error) {
	return r.addReport(reporterID, report.Urgent, func(ctx context.Context, queries *db.Queries) (int64, error) {
		return queries.AddChannelReport(ctx, db.AddChannelReportParams{
			ID:                report.ID,
			ChannelID:         channelID,
			AccountID:         report.AccountID,
			Reason:            report.Reason,
			Details:           report.Details,
			CreatedAt:         report.CreatedAt.UTC(),
			BroadcastID:       report.BroadcastID,
			Urgent:            report.Urgent,
			ReporterConfirmed: report.Confirmed,
			ReporterID:        reporterID,
		})
	})
}

// AddMessageReport saves a report about a message in the chat of a channel, with a
// copy of the message, and tells whether it did. Somebody can have as many about a
// message as AddReport allows about a channel. The author can have deleted their
// account since. It returns ErrMessageNotFound for a message that is not stored, and
// ErrOwnMessage for one of the reporter.
func (r *Repository) AddMessageReport(channelID, messageID, reporterID string, report Report) (added bool, err error) {
	return r.addReport(reporterID, report.Urgent, func(ctx context.Context, queries *db.Queries) (int64, error) {
		author, err := queries.GetMessageAuthor(ctx, db.GetMessageAuthorParams{MessageID: messageID, ChannelID: channelID})
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrMessageNotFound
		}
		if err != nil {
			return 0, err
		}
		if author == reporterID {
			return 0, ErrOwnMessage
		}
		return queries.AddMessageReport(ctx, db.AddMessageReportParams{
			ID:                report.ID,
			Reason:            report.Reason,
			Details:           report.Details,
			CreatedAt:         report.CreatedAt.UTC(),
			BroadcastID:       report.BroadcastID,
			Urgent:            report.Urgent,
			ReporterConfirmed: report.Confirmed,
			ReporterID:        reporterID,
			MessageID:         messageID,
		})
	})
}

// addReport takes back what add did if it is one too many. One that is there already
// changes nothing, so it is never too many.
func (r *Repository) addReport(reporterID string, isUrgent bool, add func(context.Context, *db.Queries) (int64, error)) (added bool, err error) {
	err = r.transaction(func(queries *db.Queries) error {
		ctx := context.Background()
		count, err := add(ctx, queries)
		if err != nil || count == 0 {
			return err
		}
		open, err := queries.CountOpenReportsOfReporter(ctx, db.CountOpenReportsOfReporterParams{ReporterID: reporterID, Urgent: isUrgent})
		if err != nil {
			return err
		}
		if open > MaxOpenReportsOfOne {
			return ErrTooManyReports
		}
		added = true
		return nil
	})
	return added && err == nil, err
}

// HasConfirmedAddress tells whether an account has confirmed its email address.
func (r *Repository) HasConfirmedAddress(accountID string) (bool, error) {
	count, err := r.datastore.GetQueries().HasConfirmedAddress(context.Background(), accountID)
	return count > 0, err
}

// OpenReports returns some of the reports nobody has handled: the urgent ones first,
// then those of people with a confirmed address, then the oldest.
func (r *Repository) OpenReports(offset, limit int) ([]Report, error) {
	rows, err := r.datastore.GetQueries().GetOpenChannelReports(context.Background(), db.GetOpenChannelReportsParams{Start: int64(offset), MaxCount: int64(limit)})
	reports := make([]Report, 0, len(rows))
	for _, row := range rows {
		reports = append(reports, Report{
			ID:                 row.ChannelReport.ID,
			Channel:            reportedHandle(row.ChannelReport.ChannelID, row.Channel),
			AccountID:          row.ChannelReport.AccountID,
			Username:           row.Username,
			Suspended:          row.Suspended,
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
// about, or the handle of the server's own channel. The name is empty for a message of
// somebody who had deleted their account. It is fine if it was handled already, which changed says.
func (r *Repository) ResolveReport(id, resolution string, now time.Time) (username string, changed bool, err error) {
	err = r.transaction(func(queries *db.Queries) error {
		ctx := context.Background()
		var err error
		reported, err := queries.GetReportedAccount(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrReportNotFound
		} else if err != nil {
			return err
		}
		username = reported.Username
		if username == "" && reported.MessageID == "" {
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
