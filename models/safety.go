package models

import (
	"errors"
	"time"
)

// ErrRecordNotFound is returned for a record that does not exist, or not anymore.
var ErrRecordNotFound = errors.New("there is no such record")

// RecordKind is what a record of an account is about.
type RecordKind string

// The kinds of records.
const (
	RecordSafety    RecordKind = "safety"
	RecordCopyright RecordKind = "copyright"
	RecordOther     RecordKind = "other"
)

// Valid reports whether this is one of the kinds.
func (k RecordKind) Valid() bool {
	return k == RecordSafety || k == RecordCopyright || k == RecordOther
}

// KeptUntil returns when a record that is made now is deleted, unless the
// operator chooses a later date. A copyright notice can turn into a claim for 6
// months. The rest gives the operator time to decide.
func (k RecordKind) KeptUntil(now time.Time) time.Time {
	if k == RecordCopyright {
		return now.AddDate(0, 6, 0)
	}
	return now.AddDate(0, 0, 30)
}

// RecordCause is why a record was made.
type RecordCause string

// The causes of records.
const (
	RecordOfSuspension RecordCause = "suspended"
	RecordOfDeletion   RecordCause = "deleted"
	RecordOnRequest    RecordCause = "requested"
)

// AccountRecord says that what was known about an account at one moment is kept.
// The content is apart from it, because it can be large.
type AccountRecord struct {
	ID        string
	AccountID string
	Username  string
	Kind      RecordKind
	Cause     RecordCause
	Note      string
	CreatedAt time.Time
	KeepUntil time.Time
	// HasAccount is false once the account was deleted.
	HasAccount bool
}

// AdminActionKind is something that the operator does.
type AdminActionKind string

// What is written down about the operator.
const (
	ActionSuspended        AdminActionKind = "account_suspended"
	ActionRestored         AdminActionKind = "account_restored"
	ActionDeleted          AdminActionKind = "account_deleted"
	ActionReportResolved   AdminActionKind = "report_resolved"
	ActionStreamEnded      AdminActionKind = "stream_ended"
	ActionProfileCleared   AdminActionKind = "profile_cleared"
	ActionRecordMade       AdminActionKind = "record_made"
	ActionRecordExtended   AdminActionKind = "record_extended"
	ActionRecordDeleted    AdminActionKind = "record_deleted"
	ActionRecordDownloaded AdminActionKind = "record_downloaded"
	ActionSettingsChanged  AdminActionKind = "settings_changed"
	ActionBlocked          AdminActionKind = "source_blocked"
	ActionUnblocked        AdminActionKind = "source_unblocked"

	ActionAnnouncementStarted AdminActionKind = "announcement_started"
	ActionAnnouncementStopped AdminActionKind = "announcement_stopped"
	ActionAnnouncementResumed AdminActionKind = "announcement_resumed"
	ActionNoticeChanged       AdminActionKind = "notice_changed"

	ActionCopyrightEntered   AdminActionKind = "copyright_entered"
	ActionCopyrightForwarded AdminActionKind = "copyright_forwarded"
	ActionCopyrightRefused   AdminActionKind = "copyright_refused"
	ActionCopyrightTold      AdminActionKind = "copyright_told"
	ActionCopyrightCourt     AdminActionKind = "copyright_court"
)

// AdminAction is one thing that the operator did.
type AdminAction struct {
	ID        int64
	CreatedAt time.Time
	Action    AdminActionKind
	// Target is a username, or what was blocked.
	Target string
	Note   string
	// IPAddress is where the operator was.
	IPAddress string
}

// BlockedKind is what a BlockedSource has.
type BlockedKind string

// The kinds of blocked sources.
const (
	BlockedDomain  BlockedKind = "domain"
	BlockedAddress BlockedKind = "address"
)

// BlockedSource is an email domain or a range of addresses that can't sign up or
// go live.
type BlockedSource struct {
	ID   string
	Kind BlockedKind
	// Value is a domain in lower case, or a range such as 203.0.113.0/24.
	Value     string
	Note      string
	CreatedAt time.Time
}
