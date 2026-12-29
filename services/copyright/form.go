package copyright

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata" // Not every system that this runs on has the time zones.
	"unicode/utf8"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/botguard"
)

// How long the parts of a notice can be, in characters. What is longer is refused
// and not cut, because a notice is passed on as it came. The interface has the same
// limits, see web/components/platform/copyright/limits.ts.
const (
	maxName    = 200
	maxAddress = 500
	maxWork    = 1000
	maxLink    = 500
	maxRight   = 500
	maxClaim   = 3000
	maxChannel = 300
	// maxText is for a notice that came by email.
	maxText   = 20000
	maxReason = 1000

	// clockDifference is how far the clock of somebody else may be ahead.
	clockDifference = 15 * time.Minute
)

// The names of the fields in the API.
const (
	fieldName     = "name"
	fieldChannel  = "channel"
	fieldDate     = "date"
	fieldReason   = "reason"
	fieldReceived = "receivedAt"

	codeInvalid  = "invalid"
	codeRequired = "required"
	codeTooLong  = "too_long"
)

// The reasons for refusing a notice.
var (
	ErrDemand          = &accounts.Problem{Code: "notice_demand", Field: "noDemand", Message: "A notice with an offer to settle, or a demand for payment or personal data, is not valid."}
	ErrTooManyNotices  = &accounts.Problem{Code: "too_many_notices", Message: "That is a lot of notices. Write to the operator by email instead, or wait an hour."}
	ErrChannelUnknown  = &accounts.Problem{Code: "channel_unknown", Field: fieldChannel, Message: "There is no channel at this address."}
	ErrChannelInvalid  = &accounts.Problem{Code: "channel_address", Field: fieldChannel, Message: "This is not the address of a channel on this site."}
	ErrLinkInvalid     = &accounts.Problem{Code: "link_invalid", Field: "workLink", Message: "A link has to begin with https:// or http://."}
	ErrDateInvalid     = &accounts.Problem{Code: "date_invalid", Field: fieldDate, Message: "Enter a date and a time that have passed, and a time zone."}
	ErrReceivedInvalid = &accounts.Problem{Code: codeInvalid, Field: fieldReceived, Message: "Enter a day within the last 6 months."}
	ErrReasonTells     = &accounts.Problem{Code: codeInvalid, Field: fieldReason, Message: "The reason has the email address of the owner of the channel in it. The sender of the notice must not learn it."}
)

var usernameForm = regexp.MustCompile(`^[A-Za-z0-9_]{3,25}$`)

// Form is what somebody fills in on the site.
type Form struct {
	Name    string
	Address string
	Email   string
	Work    string
	// WorkLink can be empty.
	WorkLink string
	Right    string
	// Channel is a username or the address of the channel.
	Channel string
	// ChannelGone says that the claimant knows that there is no such channel now.
	ChannelGone bool
	Claim       string
	// Date is YYYY-MM-DD and Time is HH:MM in TimeZone, which is a name such as
	// America/Toronto.
	Date, Time, TimeZone string
	// NoDemand confirms that there is neither an offer nor a demand in it.
	NoDemand bool
	// Website is a field that people don't see. Programs fill it in.
	Website string
	Proof   botguard.Solution
}

// Entry is a notice that the operator got in another way.
type Entry struct {
	Name string
	// Email can be empty.
	Email       string
	Channel     string
	ChannelGone bool
	ReceivedAt  time.Time
	// Text is the whole notice.
	Text string
}

// lineBreaks are all the characters that a program can show as the start of a new
// line. A notice has only one kind, so that every line can be marked as a word of the
// claimant, see quoted.
var lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\v", "\n", "\f", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")

// checkText cleans a text that can't be empty, or says what is wrong with it.
func checkText(field, typed string, limit int, multiline bool) (string, error) {
	typed = lineBreaks.Replace(strings.ToValidUTF8(typed, ""))
	if !multiline {
		typed = strings.ReplaceAll(typed, "\n", " ")
	}
	text := accounts.CleanText(typed, multiline)
	if text == "" {
		return "", &accounts.Problem{Code: codeRequired, Field: field, Message: "This can't be empty."}
	}
	if utf8.RuneCountInString(text) > limit {
		return "", &accounts.Problem{Code: codeTooLong, Field: field, Message: fmt.Sprintf("This can have %d characters.", limit)}
	}
	return text, nil
}

// checkForm cleans a form and returns when the work was used. It says nothing about
// which channels there are.
func (s *Service) checkForm(r *http.Request, form *Form) (time.Time, error) {
	none := time.Time{}
	if form.Website != "" {
		return none, accounts.ErrInvalid
	}
	for _, part := range []struct {
		field     string
		text      *string
		limit     int
		multiline bool
	}{
		{fieldName, &form.Name, maxName, false},
		{"address", &form.Address, maxAddress, true},
		{"work", &form.Work, maxWork, true},
		{"right", &form.Right, maxRight, true},
		{"claim", &form.Claim, maxClaim, true},
	} {
		var err error
		if *part.text, err = checkText(part.field, *part.text, part.limit, part.multiline); err != nil {
			return none, err
		}
	}
	var err error
	if form.Email, err = accounts.ParseEmail(form.Email); err != nil {
		return none, err
	}
	if form.WorkLink, err = checkLink(form.WorkLink); err != nil {
		return none, err
	}
	happenedAt, err := s.timeOf(form)
	if err != nil {
		return none, err
	}
	if !form.NoDemand {
		return none, ErrDemand
	}
	form.Channel, err = s.handleIn(form.Channel, r.Host)
	return happenedAt, err
}

func (s *Service) fromEntry(r *http.Request, entry Entry) (models.CopyrightNotice, error) {
	none := models.CopyrightNotice{}
	name, err := checkText(fieldName, entry.Name, maxName, false)
	if err != nil {
		return none, err
	}
	text, err := checkText("text", entry.Text, maxText, true)
	if err != nil {
		return none, err
	}
	email := ""
	if strings.TrimSpace(entry.Email) != "" {
		if email, err = accounts.ParseEmail(entry.Email); err != nil {
			return none, err
		}
	}
	now := s.now()
	// The day counts as a whole, wherever the operator is.
	if entry.ReceivedAt.After(now.AddDate(0, 0, 1)) || !entry.ReceivedAt.AddDate(0, 6, 0).After(now) {
		return none, ErrReceivedInvalid
	}
	handle, err := s.handleIn(entry.Channel, r.Host)
	if err != nil {
		return none, err
	}
	handle, accountID, err := s.findChannel(handle)
	if err != nil {
		return none, err
	}
	if accountID == "" && handle != models.MainChannelHandle && !entry.ChannelGone {
		return none, ErrChannelUnknown
	}
	return models.CopyrightNotice{
		Source:        models.CopyrightNoticeByEmail,
		ReceivedAt:    entry.ReceivedAt,
		Claimant:      name,
		ClaimantEmail: email,
		Channel:       handle,
		AccountID:     accountID,
		Content:       text,
	}, nil
}

func checkLink(typed string) (string, error) {
	link := accounts.CleanText(typed, false)
	if link == "" {
		return "", nil
	}
	address, err := url.Parse(link)
	if err != nil || (address.Scheme != "https" && address.Scheme != "http") || address.Host == "" || len(link) > maxLink {
		return "", ErrLinkInvalid
	}
	return link, nil
}

// timeOf reads when the work was used.
func (s *Service) timeOf(form *Form) (time.Time, error) {
	// "Local" is the zone of this server, which says nothing.
	if form.TimeZone == "" || form.TimeZone == "Local" {
		return time.Time{}, ErrDateInvalid
	}
	zone, err := time.LoadLocation(form.TimeZone)
	if err != nil {
		return time.Time{}, ErrDateInvalid
	}
	at, err := time.ParseInLocation("2006-01-02 15:04", form.Date+" "+form.Time, zone)
	if err != nil || at.After(s.now().Add(clockDifference)) || at.Year() < 2000 {
		return time.Time{}, ErrDateInvalid
	}
	return at, nil
}

// findChannel returns the handle of a channel as its owner writes it, and whose it is.
// The account is empty for the server's own channel and when there is none. It finds a
// suspended channel as well.
func (s *Service) findChannel(handle string) (own, accountID string, err error) {
	if strings.EqualFold(handle, models.MainChannelHandle) {
		return models.MainChannelHandle, "", nil
	}
	account, err := s.accounts.AccountByUsername(handle)
	if errors.Is(err, models.ErrAccountNotFound) {
		return handle, "", nil
	}
	if err != nil {
		return "", "", err
	}
	return account.Username, account.ID, nil
}

// isPublic returns ErrChannelUnknown for a channel that visitors can't see: nobody
// has it, or its owner is suspended. The answer is the same, as it is on the site.
func (s *Service) isPublic(accountID, handle string) error {
	if handle == models.MainChannelHandle {
		return nil
	}
	if accountID == "" {
		return ErrChannelUnknown
	}
	account, err := s.accounts.AccountByID(accountID)
	if errors.Is(err, models.ErrAccountNotFound) || (err == nil && account.SuspendedAt != nil) {
		return ErrChannelUnknown
	}
	return err
}

// handleIn takes the username out of what somebody typed: the name itself, or the
// address of the channel with or without https://. host is where the request went.
func (s *Service) handleIn(typed, host string) (string, error) {
	typed, err := checkText(fieldChannel, typed, maxChannel, false)
	if err != nil {
		return "", err
	}
	handle := strings.TrimPrefix(typed, "@")
	if strings.Contains(typed, "/") {
		handle = s.handleOf(typed, host)
	}
	if !usernameForm.MatchString(handle) {
		return "", ErrChannelInvalid
	}
	return handle, nil
}

// handleOf returns the first part of an address of this site, or nothing for that of
// another.
func (s *Service) handleOf(typed, host string) string {
	if strings.HasPrefix(typed, "/") {
		typed = "https://" + host + typed
	} else if !strings.Contains(typed, "://") {
		typed = "https://" + typed
	}
	address, err := url.Parse(typed)
	if err != nil {
		return ""
	}
	own, err := url.Parse(s.configRepository.GetServerURL())
	if !strings.EqualFold(address.Host, host) && (err != nil || !strings.EqualFold(address.Host, own.Host)) {
		return ""
	}
	handle, _, _ := strings.Cut(strings.TrimPrefix(address.Path, "/"), "/")
	return handle
}
