package models

import (
	"net"
	"net/mail"
	"runtime"
	"strings"
	"time"
	"unicode"
)

// mostLiveByDefault is what no server goes above until its operator says so.
const mostLiveByDefault = 10

// DefaultMaxLiveChannels is how many channels can be live at once until the
// operator says otherwise. Every one of them transcodes video, which takes up to
// a processor core. With more than the processor can do, the video of all of them
// stops again and again.
func DefaultMaxLiveChannels() int {
	// Unlike the number of processors, this knows the limit of a container.
	return min(runtime.GOMAXPROCS(0), mostLiveByDefault)
}

// SMTPSecurity is how a connection to an SMTP server is protected.
type SMTPSecurity string

// The kinds of protection.
const (
	SMTPSecurityStartTLS SMTPSecurity = "starttls"
	SMTPSecurityTLS      SMTPSecurity = "tls"
	SMTPSecurityNone     SMTPSecurity = "none"
)

// SMTPSettings say how to send email. Without a host the server sends none.
type SMTPSettings struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	Security SMTPSecurity
	// PasswordFromEnvironment is only for the database. It stands there instead of
	// a password that came from the environment.
	PasswordFromEnvironment bool
}

// Invalid returns the first field that keeps these settings from working, and
// why. Without a host and a sender only the rest has to make sense.
func (s SMTPSettings) Invalid() (field, reason string) {
	switch s.Security {
	case SMTPSecurityStartTLS, SMTPSecurityTLS, SMTPSecurityNone:
	default:
		return "Security", "Choose starttls, tls or none."
	}
	if s.Port < 1 || s.Port > 65535 {
		return "Port", "Choose a port from 1 to 65535."
	}
	if strings.ContainsAny(s.Host, "/@ ") || (strings.Contains(s.Host, ":") && net.ParseIP(s.Host) == nil) {
		return "Host", "Enter a name such as smtp.example.com."
	}
	if s.From != "" || s.Host != "" {
		if _, err := mail.ParseAddress(s.From); err != nil {
			return "From", "Enter the address that emails come from."
		}
	}
	for name, value := range map[string]string{"Host": s.Host, "Username": s.Username, "Password": s.Password, "From": s.From} {
		if strings.ContainsFunc(value, unicode.IsControl) {
			return name, "This has characters that don't belong there."
		}
	}
	return "", ""
}

// PlatformSettings are what the operator decides about the platform.
type PlatformSettings struct {
	SignupsOpen     bool
	MaxLiveChannels int
	// StreamServerURL is shown to creators. When empty it follows from the
	// address of the site.
	StreamServerURL string
	SMTP            SMTPSettings
	Operator        PlatformOperator
}

// PlatformOperator is who runs the site, for the legal pages. What the operator
// has not filled in is empty.
type PlatformOperator struct {
	Name    string
	Address string
	// Contact is an email address or the https address of a contact page.
	Contact string
	// Law completes "governed by", as in "the laws of Ontario, Canada".
	Law string
	// PrivacyPerson is the name or the title of who is in charge of personal data.
	PrivacyPerson string
	// PrivacyContact is like Contact, for what is about personal data. Contact is
	// used while it is empty.
	PrivacyContact string
}

// SiteNotice is a short text of the operator on top of every page.
type SiteNotice struct {
	// ID is another one for every text, so that who closed one sees the next.
	ID   string
	Text string
	// LinkURL is an https address or a path of this site, or empty.
	LinkURL string
	// Until is when it goes away by itself, or nil.
	Until *time.Time
}

// Shows reports whether visitors see the notice.
func (n SiteNotice) Shows(now time.Time) bool {
	return n.Text != "" && (n.Until == nil || now.Before(*n.Until))
}

// DefaultPlatformSettings are those of a new server.
func DefaultPlatformSettings() PlatformSettings {
	return PlatformSettings{
		SignupsOpen:     true,
		MaxLiveChannels: DefaultMaxLiveChannels(),
		SMTP:            SMTPSettings{Port: 587, Security: SMTPSecurityStartTLS},
	}
}

// LevelSummary is how far somebody is.
type LevelSummary struct {
	Level        int
	XP           int
	LevelStartXP int
	// NextLevelXP is LevelStartXP at the highest level.
	NextLevelXP int
	StreakDays  int
	CanClaim    bool
	NextReward  int
}

// Broadcast is a time that a channel was live. EndedAt is nil while it is.
type Broadcast struct {
	ID             string
	ChannelID      string
	Title          string
	Category       *Category
	StartedAt      time.Time
	EndedAt        *time.Time
	PeakViewers    int
	AverageViewers int
	// IPAddress is where the stream came from. It is only for storing: nothing
	// that reads broadcasts for people fills it in, except the owner's own export.
	IPAddress string
}
