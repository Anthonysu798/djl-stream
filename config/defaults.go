package config

import (
	"time"

	"github.com/Anthonysu798/djl-stream/models"
)

// Defaults will hold default configuration values.
type Defaults struct {
	PageBodyContent string

	FederationGoLiveMessage string

	Summary              string
	ServerWelcomeMessage string
	Logo                 string
	YPServer             string

	Title string

	DatabaseFilePath string

	FederationUsername string
	WebServerIP        string
	Name               string
	AdminPassword      string
	StreamKeys         []models.StreamKey

	StreamVariants []models.StreamOutputVariant

	Tags               []string
	RTMPServerPort     int
	RTMPBindAddress    string
	SegmentsInPlaylist int

	SegmentLengthSeconds int
	WebServerPort        int

	ChatEstablishedUserModeTimeDuration time.Duration

	YPEnabled bool
}

// GetDefaults will return default configuration values.
func GetDefaults() Defaults {
	defaultStreamKey := "abc123"
	defaultStreamKeyComment := "Default stream key"
	return Defaults{
		Name:                 "New DJL Stream server",
		Summary:              "This is a new live video streaming server powered by DJL Stream.",
		ServerWelcomeMessage: "",
		Logo:                 "logo.svg",
		AdminPassword:        "abc123",
		StreamKeys: []models.StreamKey{
			{Key: &defaultStreamKey, Comment: &defaultStreamKeyComment},
		},
		Tags: []string{
			"djlstream",
			"streaming",
		},

		PageBodyContent: `
# Welcome to DJL Stream

- This is a live stream powered by [DJL Stream](` + ProjectURL + `), a live streaming server you run yourself.

- If you're the owner of this server you should visit the admin and customize the content on this page.
	`,

		DatabaseFilePath: "data/djl-stream.db",

		YPEnabled: false,
		YPServer:  "https://owncast.directory",

		WebServerPort:  8080,
		WebServerIP:    "0.0.0.0",
		RTMPServerPort: 1935,

		ChatEstablishedUserModeTimeDuration: time.Minute * 15,

		StreamVariants: []models.StreamOutputVariant{
			{
				IsAudioPassthrough: true,
				VideoBitrate:       1200,
				Framerate:          24,
				CPUUsageLevel:      2,
			},
		},

		FederationUsername:      "streamer",
		FederationGoLiveMessage: "I've gone live!",
	}
}
