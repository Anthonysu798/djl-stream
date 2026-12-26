package platform

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/services/channels"
)

func TestCreatorStatus(t *testing.T) {
	// Every time in an answer is in UTC, wherever the server is.
	startedAt := time.Date(2026, 7, 1, 13, 0, 0, 0, time.FixedZone("", -5*60*60))
	for name, test := range map[string]struct {
		status broadcasts.Status
		want   string
	}{
		"off the air": {
			broadcasts.Status{},
			`{"followerCount":7,"isLive":false,"peakViewers":0,"reconnecting":false,"serverUrl":"rtmp://x/live","viewers":0}`,
		},
		"refused": {
			broadcasts.Status{Refused: broadcasts.RefusedServerFull},
			`{"followerCount":7,"isLive":false,"peakViewers":0,"reconnecting":false,"refused":"server_full","serverUrl":"rtmp://x/live","viewers":0}`,
		},
		"live": {
			broadcasts.Status{
				Live:  &models.LiveChannel{StartedAt: startedAt, Viewers: 3, PeakViewers: 5, Reconnecting: true},
				Video: &models.InboundStreamDetails{VideoCodec: "H.264", AudioCodec: "AAC", Encoder: "obs", Width: 1920, Height: 1080, VideoBitrate: 6000, AudioBitrate: 160, VideoFramerate: 60},
			},
			`{"followerCount":7,"isLive":true,"peakViewers":5,"reconnecting":true,"serverUrl":"rtmp://x/live","startedAt":"2026-07-01T18:00:00Z",` +
				`"video":{"audioBitrate":160,"audioCodec":"AAC","encoder":"obs","framerate":60,"height":1080,"videoBitrate":6000,"videoCodec":"H.264","width":1920},"viewers":3}`,
		},
	} {
		got, err := json.Marshal(creatorStatus(test.status, 7, "rtmp://x/live"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != test.want {
			t.Errorf("%s:\ngot  %s\nwant %s", name, got, test.want)
		}
	}
	for _, reason := range []broadcasts.Refusal{broadcasts.RefusedServerFull, broadcasts.RefusedSuspended, broadcasts.RefusedEmailUnverified, broadcasts.RefusedAlreadyLive, broadcasts.RefusedNoVideo} {
		if answer := creatorStatus(broadcasts.Status{Refused: reason}, 0, ""); !answer.Refused.Valid() {
			t.Errorf("the API doesn't know the reason %q", reason)
		}
	}
}

func TestCardLeavesOutAThumbnailThatDoesNotExistYet(t *testing.T) {
	h := &Handler{}
	live := &models.LiveChannel{ChannelID: "ada"}
	listing := channels.Listing{Channel: models.Channel{ID: "ada"}, Live: live}
	if card := h.toCard(listing); !card.IsLive || card.ThumbnailUrl != nil {
		t.Errorf("%+v", card)
	}
	live.HasThumbnail = true
	if card := h.toCard(listing); card.ThumbnailUrl == nil || *card.ThumbnailUrl != "/media/channels/ada/thumbnail.jpg" {
		t.Errorf("%+v", card)
	}
}
