package models

import (
	"errors"
	"time"
)

// ErrCopyrightNoticeNotFound is returned for a notice that does not exist, or not
// anymore.
var ErrCopyrightNoticeNotFound = errors.New("there is no such notice")

// CopyrightNoticeSource is how a notice came.
type CopyrightNoticeSource string

// The ways a notice can come.
const (
	CopyrightNoticeByForm  CopyrightNoticeSource = "form"
	CopyrightNoticeByEmail CopyrightNoticeSource = "email"
)

// CopyrightNoticeState is what became of a notice.
type CopyrightNoticeState string

// The states of a notice.
const (
	CopyrightNoticeNew       CopyrightNoticeState = "new"
	CopyrightNoticeForwarded CopyrightNoticeState = "forwarded"
	CopyrightNoticeRefused   CopyrightNoticeState = "refused"
)

// CopyrightNotice is a claim that a channel used the work of somebody else.
type CopyrightNotice struct {
	ID string
	// Reference is what the claimant calls it by.
	Reference  string
	Source     CopyrightNoticeSource
	ReceivedAt time.Time
	Claimant   string
	// ClaimantEmail is empty for a notice that came by post.
	ClaimantEmail string
	// Channel is the handle at the time the notice was received.
	Channel string
	// AccountID is whose channel it was then, or empty for the server's own
	// channel and for one that there was not.
	AccountID string
	// HappenedAt is when the work was used, unless only the text says so.
	HappenedAt *time.Time
	// Content is the whole notice as it is passed on. Lists leave it out, and it is
	// empty for spam.
	Content   string
	State     CopyrightNoticeState
	HandledAt *time.Time
	// Reason is why it was not forwarded.
	Reason string
	// TellClaimant is false when nobody has to hear what became of it.
	TellClaimant bool
	ToldAt       *time.Time
	CourtAt      *time.Time
	// RecordID is the record of whose channel it was, or empty.
	RecordID  string
	KeepUntil time.Time
}

// CopyrightRecordUntil returns until when the law wants the operator to know whose
// channel a notice is about: six months that begin on the day it was received, or a
// year after that day when the claimant went to court.
func CopyrightRecordUntil(receivedAt time.Time, isInCourt bool) time.Time {
	if isInCourt {
		return receivedAt.UTC().AddDate(1, 0, 1)
	}
	return receivedAt.UTC().AddDate(0, 6, 0)
}

// Untold reports whether the claimant still has to hear what became of a notice.
func (n *CopyrightNotice) Untold() bool {
	return n.State != CopyrightNoticeNew && n.TellClaimant && n.ToldAt == nil
}
