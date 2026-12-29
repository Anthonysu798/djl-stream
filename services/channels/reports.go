package channels

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/teris-io/shortid"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
)

const (
	maxReportLength       = 1000
	maxResolutionLength   = 500
	maxCategoryNameLength = 60
)

var categorySlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// urgentReasons are those that the operator hears about at once: a child in
// danger, and intimate images that somebody did not agree to.
var urgentReasons = map[string]bool{"minors": true, "intimate": true}

// Report tells the operator about a channel, which can be the server's own. The
// reporter can have one open report about each channel, and one more for each
// urgent reason. Others change nothing.
func (s *Service) Report(accountID string, channel *models.Channel, reason, details string) error {
	if channel.AccountID == accountID {
		return ErrOwnChannel
	}
	report, err := s.newReport(accountID, channel, reason, details)
	if err != nil {
		return err
	}
	report.AccountID = channel.AccountID
	added, err := s.repository.AddReport(channel.ID, accountID, *report)
	return s.finish(report, added, err)
}

// ReportMessage tells the operator about a message in the chat of a channel. That
// counts against its author, not the owner of the channel. For each message the
// same goes as for a channel in Report. It can have been hidden in the meantime, so
// that nobody who runs a chat can keep something from the operator.
func (s *Service) ReportMessage(accountID string, channel *models.Channel, messageID, reason, details string) error {
	report, err := s.newReport(accountID, channel, reason, details)
	if err != nil {
		return err
	}
	added, err := s.repository.AddMessageReport(channel.ID, messageID, accountID, *report)
	return s.finish(report, added, err)
}

func (s *Service) newReport(accountID string, channel *models.Channel, reason, details string) (*channelrepository.Report, error) {
	details = cleanText(details)
	if isLongerThan(details, maxReportLength) {
		return nil, &InvalidError{Field: "details", Message: fmt.Sprintf("The details can have up to %d characters.", maxReportLength)}
	}
	if !s.reports.Allow(accountID) {
		return nil, ErrTooMany
	}
	id, err := shortid.Generate()
	if err != nil {
		return nil, err
	}
	confirmed := !s.accounts.EmailRequired()
	if !confirmed {
		if confirmed, err = s.repository.HasConfirmedAddress(accountID); err != nil {
			return nil, err
		}
	}
	report := &channelrepository.Report{
		ID:        id,
		Reason:    reason,
		Details:   details,
		CreatedAt: s.now(),
		Urgent:    urgentReasons[reason],
		Confirmed: confirmed,
	}
	if live, isLive := s.live.LiveChannel(channel.ID); isLive {
		report.BroadcastID = live.BroadcastID
	}
	return report, nil
}

// finish raises the alarm if the report needs it and was saved.
func (s *Service) finish(report *channelrepository.Report, added bool, err error) error {
	if added && report.Urgent && s.alarm != nil {
		s.alarm.UrgentReport(report.Confirmed)
	}
	if errors.Is(err, channelrepository.ErrTooManyReports) {
		return ErrTooMany
	}
	return err
}

// OpenReports returns some of what the operator has not handled, and how much there
// is: the urgent ones first, then those of people with a confirmed address, then the
// oldest.
func (s *Service) OpenReports(offset, limit int) (reports []channelrepository.Report, total int, err error) {
	if total, _, err = s.repository.CountOpenReports(); err != nil {
		return nil, 0, err
	}
	reports, err = s.repository.OpenReports(offset, limit)
	return reports, total, err
}

// CountOpenReports returns how many reports the operator has not handled, and how
// many of them are urgent.
func (s *Service) CountOpenReports() (total, urgent int, err error) {
	return s.repository.CountOpenReports()
}

// ResolveReport marks a report as handled, with what the operator says about it.
// It returns whom the report was about, and false when it was handled already.
func (s *Service) ResolveReport(id, resolution string) (username string, changed bool, err error) {
	resolution = cleanText(resolution)
	if isLongerThan(resolution, maxResolutionLength) {
		return "", false, &InvalidError{Field: "note", Message: fmt.Sprintf("The note can have up to %d characters.", maxResolutionLength)}
	}
	return s.repository.ResolveReport(id, resolution, s.now())
}

// SaveCategory adds or renames a category.
func (s *Service) SaveCategory(slug, name string) (CategoryListing, error) {
	if isLongerThan(slug, maxCategoryNameLength) || !categorySlug.MatchString(slug) {
		return CategoryListing{}, &InvalidError{Field: "slug", Message: "The address has small letters, digits and single dashes between them."}
	}
	name = cleanLine(name)
	if name == "" || isLongerThan(name, maxCategoryNameLength) {
		return CategoryListing{}, &InvalidError{Field: "name", Message: fmt.Sprintf("The name has 1 to %d characters.", maxCategoryNameLength)}
	}
	if err := s.repository.SaveCategory(slug, name); err != nil {
		return CategoryListing{}, err
	}
	s.categoriesChanged()
	return s.Category(slug)
}

// DeleteCategory deletes a category. Its channels are left without one.
func (s *Service) DeleteCategory(slug string) error {
	err := s.repository.DeleteCategory(slug)
	s.categoriesChanged()
	return err
}

func (s *Service) categoriesChanged() {
	s.directory.forget()
	s.offline.Clear()
	s.known.Clear()
}
