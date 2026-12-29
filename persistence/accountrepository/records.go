package accountrepository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
)

// How much of each kind goes into a record, the latest first. A channel can have
// more, and a record has to stay a file that people can open. LeftOut says so.
const (
	maxRecordBroadcasts = 1000
	maxRecordReports    = 1000
	maxRecordMessages   = 20000
)

// Snapshot is what a record holds. Its JSON is what the operator downloads, so
// it explains itself: no codes and no secrets, and every time is UTC.
type Snapshot struct {
	TakenAt    time.Time         `json:"takenAt"`
	Account    SnapshotAccount   `json:"account"`
	Channel    SnapshotChannel   `json:"channel"`
	Sessions   []SnapshotSession `json:"sessions"`
	Broadcasts []SnapshotStream  `json:"broadcasts"`
	Reports    []SnapshotReport  `json:"reports"`
	Messages   []SnapshotMessage `json:"messages"`
	LeftOut    []string          `json:"leftOut,omitempty"`
}

// SnapshotAccount is the person.
type SnapshotAccount struct {
	ID              string                `json:"id"`
	ChatUserID      string                `json:"chatUserId"`
	Username        string                `json:"username"`
	Email           string                `json:"email"`
	EmailVerifiedAt *time.Time            `json:"emailVerifiedAt,omitempty"`
	SignedUpAt      time.Time             `json:"signedUpAt"`
	Language        string                `json:"language"`
	SuspendedAt     *time.Time            `json:"suspendedAt,omitempty"`
	SuspendedReason string                `json:"suspendedReason,omitempty"`
	Bio             string                `json:"bio"`
	Links           []models.SocialHandle `json:"links"`
}

// SnapshotChannel is what the channel said about itself.
type SnapshotChannel struct {
	ID         string     `json:"id"`
	Handle     string     `json:"handle"`
	Title      string     `json:"title"`
	Category   string     `json:"category"`
	Language   string     `json:"language"`
	Tags       []string   `json:"tags"`
	Followers  int        `json:"followers"`
	LastLiveAt *time.Time `json:"lastLiveAt,omitempty"`
}

// SnapshotSession is a browser that was signed in.
type SnapshotSession struct {
	SignedInAt time.Time `json:"signedInAt"`
	LastSeenAt time.Time `json:"lastSeenAt"`
	// IPAddress is the one of LastSeenAt.
	IPAddress string `json:"ipAddress"`
	Browser   string `json:"browser"`
}

// SnapshotStream is a time that the channel was live. Without EndedAt it still
// was.
type SnapshotStream struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Category    string     `json:"category"`
	StartedAt   time.Time  `json:"startedAt"`
	EndedAt     *time.Time `json:"endedAt,omitempty"`
	PeakViewers int        `json:"peakViewers"`
	// IPAddresses is empty for a stream that ended more than 90 days before.
	IPAddresses []string `json:"ipAddresses"`
}

// SnapshotReport is a complaint about the channel, or about a message of its owner
// in any chat.
type SnapshotReport struct {
	Reason  string `json:"reason"`
	Details string `json:"details"`
	// Reporter is empty once the account of the reporter was deleted.
	Reporter    string     `json:"reporter"`
	CreatedAt   time.Time  `json:"createdAt"`
	BroadcastID string     `json:"broadcastId,omitempty"`
	ResolvedAt  *time.Time `json:"resolvedAt,omitempty"`
	Resolution  string     `json:"resolution,omitempty"`
	// Message is missing when it is about the channel.
	Message *SnapshotReportedMessage `json:"message,omitempty"`
}

// SnapshotReportedMessage is a copy that was made when somebody reported it.
type SnapshotReportedMessage struct {
	// Channel is the handle of the channel where it was written, or empty when that
	// is gone.
	Channel string     `json:"channel"`
	Text    string     `json:"text"`
	SentAt  *time.Time `json:"sentAt,omitempty"`
	// WasHidden is set when it was hidden before the report.
	WasHidden bool `json:"wasHidden"`
}

// SnapshotMessage was written in the channel, or by its owner in another.
type SnapshotMessage struct {
	// Channel is the handle of the channel where it was written.
	Channel string `json:"channel"`
	// Author is the name that the chat showed. People choose it, and it can be the
	// username of somebody else.
	Author   string `json:"author"`
	AuthorID string `json:"authorId"`
	// AuthorUsername is who that is. It is empty for somebody without an account.
	AuthorUsername string     `json:"authorUsername"`
	Text           string     `json:"text"`
	SentAt         *time.Time `json:"sentAt,omitempty"`
	HiddenAt       *time.Time `json:"hiddenAt,omitempty"`
}

// KeepRecord stores what is known about an account now.
func (r *Repository) KeepRecord(accountID string, kind models.RecordKind, note string) (*models.AccountRecord, error) {
	var record *models.AccountRecord
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		record, err = keepRecord(ctx, q, accountID, kind, models.RecordOnRequest, note)
		return err
	})
	return record, err
}

// keepRecord is part of the change that would lose what it stores, so that
// nothing can get lost in between.
func keepRecord(ctx context.Context, q *db.Queries, accountID string, kind models.RecordKind, cause models.RecordCause, note string) (*models.AccountRecord, error) {
	now := time.Now().UTC()
	return keepRecordUntil(ctx, q, accountID, kind, cause, note, now, kind.KeptUntil(now))
}

// KeepOwnerRecord stores who has a channel that a notice about copyright is about.
func (r *Repository) KeepOwnerRecord(accountID, note string, until time.Time) (*models.AccountRecord, error) {
	var record *models.AccountRecord
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		record, err = keepRecordUntil(ctx, q, accountID, models.RecordCopyright, models.RecordOnRequest, note, time.Now().UTC(), until)
		return err
	})
	return record, err
}

// keepLastOwnerRecord stores who had the channel when an account is about to be
// deleted and there are new notices about copyright that nothing would be left for.
// It is a record of its own next to one for safety, because each has its own time.
func keepLastOwnerRecord(ctx context.Context, q *db.Queries, accountID string) error {
	notices, err := q.GetCopyrightNoticesWithoutRecord(ctx, accountID)
	if err != nil {
		return err
	}
	until := time.Time{}
	for i := range notices {
		if own := models.CopyrightRecordUntil(notices[i].ReceivedAt, notices[i].CourtAt.Valid); own.After(until) {
			until = own
		}
	}
	if !until.After(time.Now()) {
		return nil
	}
	record, err := keepRecordUntil(ctx, q, accountID, models.RecordCopyright, models.RecordOfDeletion, "", time.Now().UTC(), until)
	if err != nil {
		return err
	}
	for i := range notices {
		if err := q.SetCopyrightNoticeRecord(ctx, db.SetCopyrightNoticeRecordParams{RecordID: record.ID, ID: notices[i].ID}); err != nil {
			return err
		}
	}
	return nil
}

func keepRecordUntil(ctx context.Context, q *db.Queries, accountID string, kind models.RecordKind, cause models.RecordCause, note string, now, until time.Time) (*models.AccountRecord, error) {
	snapshot, err := takeSnapshot(ctx, q, accountID, kind, now)
	if err != nil {
		return nil, err
	}
	content, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	record := &models.AccountRecord{
		ID:         newID(),
		AccountID:  accountID,
		Username:   snapshot.Account.Username,
		Kind:       kind,
		Cause:      cause,
		Note:       note,
		CreatedAt:  now,
		KeepUntil:  until.UTC(),
		HasAccount: cause != models.RecordOfDeletion,
	}
	return record, q.AddAccountRecord(ctx, db.AddAccountRecordParams{
		ID:        record.ID,
		AccountID: record.AccountID,
		Username:  record.Username,
		Kind:      string(record.Kind),
		Cause:     string(record.Cause),
		Note:      record.Note,
		Content:   string(content),
		CreatedAt: record.CreatedAt,
		KeepUntil: record.KeepUntil,
	})
}

// takeSnapshot reads what is known. A record about copyright only has to say who has
// the channel, so it does without the messages, many of which are from others.
func takeSnapshot(ctx context.Context, q *db.Queries, accountID string, kind models.RecordKind, now time.Time) (*Snapshot, error) {
	account, err := accountFrom(q.GetAccountByID(ctx, accountID))
	if err != nil {
		return nil, err
	}
	channel, err := q.GetChannelByAccountID(ctx, accountID)
	if err != nil {
		return nil, notFound(err)
	}
	snapshot := &Snapshot{
		TakenAt: now,
		Account: SnapshotAccount{
			ID:              account.ID,
			ChatUserID:      account.UserID,
			Username:        account.Username,
			Email:           account.Email,
			EmailVerifiedAt: account.EmailVerifiedAt,
			SignedUpAt:      account.CreatedAt.UTC(),
			Language:        account.Language,
			SuspendedAt:     account.SuspendedAt,
			SuspendedReason: account.SuspendedReason,
			Bio:             account.Bio,
			Links:           account.Links,
		},
		Channel: SnapshotChannel{
			ID:         channel.ID,
			Handle:     channel.Username,
			Title:      channel.Title,
			Category:   channel.CategoryName,
			Language:   channel.Language,
			Tags:       []string{},
			Followers:  int(channel.Followers),
			LastLiveAt: utcPointer(channel.LastLiveAt),
		},
		Messages: []SnapshotMessage{},
	}
	if err := json.Unmarshal([]byte(channel.Tags), &snapshot.Channel.Tags); err != nil {
		return nil, err
	}
	err = firstError(
		snapshot.addSessions(ctx, q, accountID),
		snapshot.addBroadcasts(ctx, q, channel.ID),
		snapshot.addReports(ctx, q, accountID),
	)
	if kind == models.RecordCopyright {
		// These have a copy of the message.
		snapshot.Reports = slices.DeleteFunc(snapshot.Reports, func(report SnapshotReport) bool { return report.Message != nil })
		snapshot.LeftOut = append(snapshot.LeftOut, "chat messages and reports about them")
		return snapshot, err
	}
	return snapshot, firstError(err, snapshot.addMessages(ctx, q, channel.ID, account.UserID))
}

func (s *Snapshot) addSessions(ctx context.Context, q *db.Queries, accountID string) error {
	rows, err := q.GetRecordSessions(ctx, accountID)
	s.Sessions = make([]SnapshotSession, 0, len(rows))
	for _, row := range rows {
		s.Sessions = append(s.Sessions, SnapshotSession{
			SignedInAt: row.CreatedAt.UTC(), LastSeenAt: row.LastSeenAt.UTC(), IPAddress: row.IpAddress, Browser: row.UserAgent,
		})
	}
	return err
}

func (s *Snapshot) addBroadcasts(ctx context.Context, q *db.Queries, channelID string) error {
	rows, err := q.GetRecordBroadcasts(ctx, db.GetRecordBroadcastsParams{ChannelID: channelID, Limit: maxRecordBroadcasts + 1})
	rows = upTo(s, rows, maxRecordBroadcasts, "older broadcasts")
	s.Broadcasts = make([]SnapshotStream, 0, len(rows))
	for _, row := range rows {
		s.Broadcasts = append(s.Broadcasts, SnapshotStream{
			ID:          row.Broadcast.ID,
			Title:       row.Broadcast.Title,
			Category:    row.CategoryName,
			StartedAt:   row.Broadcast.StartedAt.UTC(),
			EndedAt:     utcPointer(row.Broadcast.EndedAt),
			PeakViewers: int(row.Broadcast.PeakViewers),
			IPAddresses: strings.FieldsFunc(row.Broadcast.IpAddress, func(r rune) bool { return r == ',' || r == ' ' }),
		})
	}
	return err
}

func (s *Snapshot) addReports(ctx context.Context, q *db.Queries, accountID string) error {
	rows, err := q.GetRecordReports(ctx, db.GetRecordReportsParams{AccountID: accountID, Limit: maxRecordReports + 1})
	rows = upTo(s, rows, maxRecordReports, "older reports")
	s.Reports = make([]SnapshotReport, 0, len(rows))
	for _, row := range rows {
		s.Reports = append(s.Reports, SnapshotReport{
			Reason:      row.ChannelReport.Reason,
			Details:     row.ChannelReport.Details,
			Reporter:    row.Reporter,
			CreatedAt:   row.ChannelReport.CreatedAt.UTC(),
			BroadcastID: row.ChannelReport.BroadcastID,
			ResolvedAt:  utcPointer(row.ChannelReport.ResolvedAt),
			Resolution:  row.ChannelReport.Resolution,
			Message:     reportedMessage(row.ChannelReport, row.Handle),
		})
	}
	return err
}

func reportedMessage(report db.ChannelReport, handle string) *SnapshotReportedMessage {
	if report.MessageID == "" {
		return nil
	}
	if report.ChannelID == models.MainChannelID {
		handle = models.MainChannelHandle
	}
	return &SnapshotReportedMessage{Channel: handle, Text: report.MessageBody, SentAt: utcPointer(report.MessageAt), WasHidden: report.MessageHidden}
}

func (s *Snapshot) addMessages(ctx context.Context, q *db.Queries, channelID, userID string) error {
	rows, err := q.GetRecordMessages(ctx, db.GetRecordMessagesParams{
		ChannelID: channelID,
		UserID:    sql.NullString{String: userID, Valid: true},
		MaxCount:  maxRecordMessages + 1,
	})
	rows = upTo(s, rows, maxRecordMessages, "older messages")
	s.Messages = make([]SnapshotMessage, 0, len(rows))
	for _, row := range rows {
		handle := row.Handle
		if handle == "" {
			handle = models.MainChannelHandle
		}
		s.Messages = append(s.Messages, SnapshotMessage{
			Channel:  handle,
			Author:   row.Author,
			AuthorID: row.UserID,

			AuthorUsername: row.AuthorUsername,
			Text:           row.Body,
			SentAt:         utcPointer(row.Timestamp),
			HiddenAt:       utcPointer(row.HiddenAt),
		})
	}
	return err
}

// upTo cuts rows and notes that in the snapshot.
func upTo[T any](s *Snapshot, rows []T, limit int, what string) []T {
	if len(rows) <= limit {
		return rows
	}
	s.LeftOut = append(s.LeftOut, what)
	return rows[:limit]
}

func utcPointer(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	at := value.Time.UTC()
	return &at
}

// Records returns some of the records, the newest first, and how many there are.
func (r *Repository) Records(offset, limit int) ([]models.AccountRecord, int, error) {
	ctx, q := context.Background(), r.datastore.GetQueries()
	total, err := q.CountAccountRecords(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.GetAccountRecords(ctx, db.GetAccountRecordsParams{Limit: int64(limit), Offset: int64(offset)})
	records := make([]models.AccountRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, models.AccountRecord{
			ID:         row.ID,
			AccountID:  row.AccountID,
			Username:   row.Username,
			Kind:       models.RecordKind(row.Kind),
			Cause:      models.RecordCause(row.Cause),
			Note:       row.Note,
			CreatedAt:  row.CreatedAt,
			KeepUntil:  row.KeepUntil,
			HasAccount: row.HasAccount != 0,
		})
	}
	return records, int(total), err
}

// Record returns a record and what it holds, as JSON. HasAccount is not looked up.
func (r *Repository) Record(id string) (*models.AccountRecord, json.RawMessage, error) {
	row, err := r.datastore.GetQueries().GetAccountRecord(context.Background(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, models.ErrRecordNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	return &models.AccountRecord{
		ID:        row.ID,
		AccountID: row.AccountID,
		Username:  row.Username,
		Kind:      models.RecordKind(row.Kind),
		Cause:     models.RecordCause(row.Cause),
		Note:      row.Note,
		CreatedAt: row.CreatedAt,
		KeepUntil: row.KeepUntil,
	}, json.RawMessage(row.Content), nil
}

// KeepRecordUntil changes when a record is deleted.
func (r *Repository) KeepRecordUntil(id string, until time.Time) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.SetAccountRecordKeepUntil(ctx, db.SetAccountRecordKeepUntilParams{KeepUntil: until.UTC(), ID: id})
	})
}

// DeleteRecord deletes a record before its time.
func (r *Repository) DeleteRecord(id string) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.DeleteAccountRecord(ctx, id)
	})
}

// DeleteExpiredRecords deletes the records whose time is over, and returns how
// many there were.
func (r *Repository) DeleteExpiredRecords(now time.Time) (int, error) {
	var deleted int64
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		deleted, err = q.DeleteExpiredAccountRecords(ctx, now.UTC())
		return err
	})
	return int(deleted), err
}
