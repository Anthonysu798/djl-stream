package accounts

import (
	"encoding/json"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
)

const (
	cleanRecordsInterval = 24 * time.Hour

	// maxRecordYears is how far ahead a record can be kept, from now.
	maxRecordYears = 2

	maxRecordNoteRunes = 1000
)

// The reasons for refusing a change of a record.
var (
	ErrRecordKind = &Problem{Code: codeInvalid, Field: "kind", Message: "Choose safety, copyright or other."}
	ErrRecordDate = &Problem{Code: codeInvalid, Field: "keepUntil", Message: "Choose a date after the one there is, at most 2 years from now."}
)

// KeepRecord keeps what is known about an account now, for the operator alone. An
// account that is suspended, or deleted while there are open reports about it,
// gets a record without this.
func (s *Service) KeepRecord(accountID string, kind models.RecordKind, note string) (*models.AccountRecord, error) {
	if !kind.Valid() {
		return nil, ErrRecordKind
	}
	return s.repository.KeepRecord(accountID, kind, shorten(cleanText(note, true), maxRecordNoteRunes))
}

// KeepOwnerRecord keeps who has a channel that a notice about copyright is about.
func (s *Service) KeepOwnerRecord(accountID, note string, until time.Time) (*models.AccountRecord, error) {
	return s.repository.KeepOwnerRecord(accountID, note, until)
}

// Records returns some of the records, the newest first, and how many there are.
func (s *Service) Records(offset, limit int) ([]models.AccountRecord, int, error) {
	return s.repository.Records(offset, limit)
}

// Record returns a record and what it holds.
func (s *Service) Record(id string) (*models.AccountRecord, json.RawMessage, error) {
	return s.repository.Record(id)
}

// ExtendRecord keeps a record for longer, and returns it.
func (s *Service) ExtendRecord(id string, until time.Time) (*models.AccountRecord, error) {
	record, _, err := s.repository.Record(id)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	// The last day counts as a whole, wherever the operator is.
	latest := now.AddDate(maxRecordYears, 0, 1)
	if !until.After(record.KeepUntil) || !until.After(now) || until.After(latest) {
		return nil, ErrRecordDate
	}
	record.KeepUntil = until.UTC()
	return record, s.repository.KeepRecordUntil(id, until)
}

// DeleteRecord deletes a record before its time, and returns whom it was about.
func (s *Service) DeleteRecord(id string) (*models.AccountRecord, error) {
	record, _, err := s.repository.Record(id)
	if err != nil {
		return nil, err
	}
	return record, s.repository.DeleteRecord(id)
}

// cleanRecords deletes the records whose time is over.
func (s *Service) cleanRecords() {
	deleted, err := s.repository.DeleteExpiredRecords(time.Now())
	if err != nil {
		log.Errorln("unable to delete old records of accounts:", err)
	}
	if deleted > 0 {
		log.Infof("Deleted %d records of accounts whose time was over.", deleted)
	}
}
