package channels

import (
	"fmt"
	"regexp"

	"github.com/teris-io/shortid"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
)

const (
	maxReportLength       = 1000
	maxOpenReports        = 500
	maxCategoryNameLength = 60
)

var categorySlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Report tells the operator about a channel. The reporter can have one open
// report about each channel, and more change nothing.
func (s *Service) Report(accountID string, channel *models.Channel, reason, details string) error {
	if channel.AccountID == accountID {
		return ErrOwnChannel
	}
	details = cleanText(details)
	if isLongerThan(details, maxReportLength) {
		return &InvalidError{Field: "details", Message: fmt.Sprintf("The details can have up to %d characters.", maxReportLength)}
	}
	if !s.reports.Allow(accountID) {
		return ErrTooMany
	}
	id, err := shortid.Generate()
	if err != nil {
		return err
	}
	return s.repository.AddReport(channel.ID, accountID, channelrepository.Report{
		ID:        id,
		Reason:    reason,
		Details:   details,
		CreatedAt: s.now(),
	})
}

// OpenReports returns what the operator has not handled, the oldest first.
func (s *Service) OpenReports() ([]channelrepository.Report, error) {
	return s.repository.OpenReports(maxOpenReports)
}

// ResolveReport marks a report as handled.
func (s *Service) ResolveReport(id string) error {
	return s.repository.ResolveReport(id, s.now())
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
