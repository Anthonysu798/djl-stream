package transcoder

import (
	"context"
	"os/exec"
	"path"
	"strconv"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/utils"
)

// ThumbnailGenerator periodically snapshots the most recent HLS segment
// into thumbnail.jpg + preview.gif while a stream is online. One
// instance per active stream, owned by the stream service.
type ThumbnailGenerator struct {
	stop             func()
	cfg              *config.Config
	configRepository models.EngineConfig
}

// NewThumbnailGenerator returns an idle generator. Call Start to begin.
func NewThumbnailGenerator(cfg *config.Config, configRepository models.EngineConfig) *ThumbnailGenerator {
	return &ThumbnailGenerator{cfg: cfg, configRepository: configRepository}
}

// Stop will stop the periodic generating of a thumbnail from video.
func (g *ThumbnailGenerator) Stop() {
	if g.stop != nil {
		g.stop()
	}
}

// Start starts generating thumbnails.
func (g *ThumbnailGenerator) Start(chunkPath string, variantIndex int, isVideoPassthrough bool) {
	// Every 20 seconds create a thumbnail from the most
	// recent video segment.
	g.stop = utils.RunEvery(20*time.Second, func() {
		if err := g.fireThumbnailGenerator(chunkPath, variantIndex); err != nil {
			logMsg := "Unable to generate thumbnail: " + err.Error()
			if isVideoPassthrough {
				logMsg += ". Video Passthrough is enabled. You should disable it to fix this, and other, streaming errors. https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#troubleshooting"
			}
			log.Errorln("Unable to generate thumbnail:", logMsg)
		}
	})
}

func (g *ThumbnailGenerator) fireThumbnailGenerator(segmentPath string, variantIndex int) error {
	previewGifFile := path.Join(g.cfg.TempDir, "preview.gif")

	framePath := path.Join(segmentPath, strconv.Itoa(variantIndex))
	mostRecentFile, err := newestSegment(framePath)
	if err != nil {
		return err
	}
	if mostRecentFile == "" {
		return nil
	}
	ffmpegPath, err := utils.ValidatedFfmpegPath(g.configRepository.GetFfMpegPath())
	if err != nil {
		return err
	}
	if err := makeThumbnail(context.Background(), ffmpegPath, mostRecentFile, g.cfg.TempDir); err != nil {
		return err
	}

	g.makeAnimatedGifPreview(ffmpegPath, mostRecentFile, previewGifFile)

	return nil
}

func (g *ThumbnailGenerator) makeAnimatedGifPreview(ffmpegPath string, sourceFile string, outputFile string) {
	outputFileTemp := path.Join(g.cfg.TempDir, "temppreview.gif")

	// Filter is pulled from https://engineering.giphy.com/how-to-make-gifs-with-ffmpeg/
	animatedGifFlags := []string{
		"-y",            // Overwrite file
		"-threads", "1", // Low priority processing
		"-i", sourceFile, // Input
		"-t", "1", // Output is one second in length
		"-filter_complex", "[0:v] fps=8,scale=w=480:h=-1:flags=lanczos,split [a][b];[a] palettegen=stats_mode=full [p];[b][p] paletteuse=new=1",
		outputFileTemp,
	}

	if _, err := exec.Command(ffmpegPath, animatedGifFlags...).Output(); err != nil {
		log.Errorln(err)
		// rename temp file
	} else if err := utils.Move(outputFileTemp, outputFile); err != nil {
		log.Errorln(err)
	}
}
