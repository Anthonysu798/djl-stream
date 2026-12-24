package transcoder

import (
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
)

func TestInputWithoutAudioGetsSilence(t *testing.T) {
	transcoder := &Transcoder{cfg: &config.Config{}, input: "pipe:0"}
	transcoder.SetCodec("libx264")
	transcoder.SetOutput(models.GetLatencyLevel(2), []models.StreamOutputVariant{
		{IsAudioPassthrough: true, VideoBitrate: 1200, Framerate: 24},
		{IsVideoPassthrough: true, AudioBitrate: 128},
	})

	command := transcoder.GetString()
	if strings.Contains(command, "anullsrc") || strings.Count(command, "-map a:0?") != 2 {
		t.Errorf("audio that comes in is not used: %s", command)
	}

	transcoder.SetSilentAudio(true)
	command = transcoder.GetString()
	for _, want := range []string{
		"-i pipe:0 -f lavfi -i anullsrc=channel_layout=stereo:sample_rate=48000 -shortest",
		"-map 1:a:0 -c:a:0 aac",
		"-map 1:a:0 -c:a:1 aac",
		"-var_stream_map v:0,a:0 v:1,a:1",
	} {
		if !strings.Contains(command, want) {
			t.Errorf("missing %q in %s", want, command)
		}
	}
	if strings.Contains(command, "a:0?") {
		t.Errorf("maps an audio track that isn't there: %s", command)
	}
}
