package models

import (
	"runtime"
	"time"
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
}
