package accounts

import (
	_ "embed" // For the lists below.
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat"
)

const (
	minPasswordBytes = 8
	// maxPasswordBytes is as much as bcrypt looks at.
	maxPasswordBytes = 72
	// minPasswordRunes keeps "aaaaaaaa" and "abababab" out.
	minPasswordRunes = 3

	maxEmailBytes = 254

	maxBioRunes         = 300
	maxLinks            = 8
	maxLinkBytes        = 300
	maxLinkPlatform     = 40
	maxReasonRunes      = 300
	maxUserAgentRunes   = 300
	maxLanguageTagBytes = 20
)

var (
	usernameForm = regexp.MustCompile(`^[A-Za-z0-9_]{3,25}$`)
	// localPart is what comes before the "@", without the quoted form that no
	// mail provider hands out.
	localPart   = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+/=?^_`{|}~-]+(\\.[A-Za-z0-9!#$%&'*+/=?^_`{|}~-]+)*$")
	domainForm  = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+([a-z]{2,63}|xn--[a-z0-9-]{1,59})$`)
	languageTag = regexp.MustCompile(`^[A-Za-z]{2,3}([-_][A-Za-z0-9]{2,8})*$`)

	//go:embed disposable_domains.txt
	disposableDomainList string
	//go:embed common_passwords.txt
	commonPasswordList string

	disposableDomains = sync.OnceValue(func() map[string]struct{} { return setOfLines(disposableDomainList) })
	commonPasswords   = sync.OnceValue(func() map[string]struct{} { return setOfLines(commonPasswordList) })
)

func setOfLines(list string) map[string]struct{} {
	set := map[string]struct{}{}
	for _, line := range strings.Fields(list) {
		set[line] = struct{}{}
	}
	return set
}

// CheckUsername returns why somebody can't have a username, or nil.
func (s *Service) CheckUsername(username string) error {
	if !usernameForm.MatchString(username) {
		return ErrUsernameInvalid
	}
	if models.IsReservedHandle(username) {
		return ErrUsernameReserved
	}
	if _, isForbidden := chat.ForbiddenUsername(username, s.configRepository.GetForbiddenUsernameList()); isForbidden {
		return ErrUsernameReserved
	}
	taken, err := s.repository.UsernameTaken(username)
	if err != nil {
		return err
	}
	if taken {
		return ErrUsernameTaken
	}
	return nil
}

// emailAddress is an address in the form to write to, and the key that has to
// be unique.
type emailAddress struct {
	address, key string
}

// parseEmail reads what somebody typed as their address.
func parseEmail(typed string) (emailAddress, error) {
	typed = strings.TrimSpace(typed)
	local, domain, found := strings.Cut(typed, "@")
	if !found || len(typed) > maxEmailBytes || len(local) > 64 || !localPart.MatchString(local) {
		return emailAddress{}, ErrEmailInvalid
	}
	domain, err := idna.Lookup.ToASCII(domain)
	if err != nil || !domainForm.MatchString(domain) {
		return emailAddress{}, ErrEmailInvalid
	}

	address := local + "@" + domain
	if parsed, err := mail.ParseAddress(address); err != nil || parsed.Address != address || len(address) > maxEmailBytes {
		return emailAddress{}, ErrEmailInvalid
	}
	return emailAddress{address: address, key: strings.ToLower(address)}, nil
}

// ParseEmail returns an address in the form to write to, or ErrEmailInvalid.
func ParseEmail(typed string) (string, error) {
	email, err := parseEmail(typed)
	return email.address, err
}

// parseNewEmail also refuses addresses that are thrown away.
func parseNewEmail(typed string) (emailAddress, error) {
	email, err := parseEmail(typed)
	if err != nil {
		return email, err
	}
	_, domain, _ := strings.Cut(email.key, "@")
	for domain != "" {
		if _, isDisposable := disposableDomains()[domain]; isDisposable {
			return email, ErrEmailDisposable
		}
		// These also hand out addresses at names within theirs.
		_, domain, _ = strings.Cut(domain, ".")
	}
	return email, nil
}

// checkPassword refuses a new password that is easy to guess. Pass what is
// known of the username and address, or nothing.
func checkPassword(password, username, email string) error {
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes || !utf8.ValidString(password) {
		return ErrPasswordWeak
	}
	runes := map[rune]struct{}{}
	for _, r := range password {
		runes[r] = struct{}{}
	}
	if len(runes) < minPasswordRunes {
		return ErrPasswordWeak
	}

	local, _, _ := strings.Cut(email, "@")
	for _, known := range []string{username, email, local} {
		if known != "" && strings.EqualFold(password, known) {
			return ErrPasswordWeak
		}
	}
	if _, isCommon := commonPasswords()[strings.ToLower(password)]; isCommon {
		return ErrPasswordWeak
	}
	return nil
}

func checkLanguage(language string) error {
	if language != "" && (len(language) > maxLanguageTagBytes || !languageTag.MatchString(language)) {
		return ErrLanguageInvalid
	}
	return nil
}

// cleanText removes control characters, except for line breaks when it can have
// more than one line, and the space around it.
func cleanText(text string, multiline bool) string {
	text = strings.ReplaceAll(strings.ToValidUTF8(text, ""), "\r\n", "\n")
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' && multiline {
			return r
		}
		if unicode.IsControl(r) || isDirectionOverride(r) {
			return -1
		}
		return r
	}, text))
}

// CleanText is what the server keeps of a text that somebody typed: without control
// characters and without the space around it.
func CleanText(text string, multiline bool) string {
	return cleanText(text, multiline)
}

// isDirectionOverride reports the characters that can turn the text around them
// into something else. Languages written from right to left don't need them.
func isDirectionOverride(r rune) bool {
	return (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069)
}

func shorten(text string, runes int) string {
	if utf8.RuneCountInString(text) <= runes {
		return text
	}
	return string([]rune(text)[:runes])
}

func cleanLinks(links []models.SocialHandle) ([]models.SocialHandle, error) {
	if len(links) > maxLinks {
		return nil, ErrLinksInvalid
	}
	clean := make([]models.SocialHandle, 0, len(links))
	for _, link := range links {
		platform := cleanText(link.Platform, false)
		address, err := url.Parse(cleanText(link.URL, false))
		if err != nil || (address.Scheme != "https" && address.Scheme != "http") || address.Host == "" || address.User != nil {
			return nil, ErrLinksInvalid
		}
		if len(address.String()) > maxLinkBytes || utf8.RuneCountInString(platform) > maxLinkPlatform {
			return nil, ErrLinksInvalid
		}
		clean = append(clean, models.SocialHandle{Platform: platform, URL: address.String()})
	}
	return clean, nil
}
