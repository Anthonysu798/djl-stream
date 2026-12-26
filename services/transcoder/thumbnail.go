package transcoder

import (
	"context"
	"os"
	"os/exec"
	"path"
	"strconv"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/utils"
)

// ThumbnailFile is the name of the picture of a stream within the temporary
// folder of its configuration.
const ThumbnailFile = "thumbnail.jpg"

// UpdateThumbnail makes one picture of the newest segment of an output, for a
// stream that has nobody making them all the time. It does nothing while the
// newest segment is still the one that previous names, and returns the one that
// was used.
func UpdateThumbnail(ctx context.Context, cfg *config.Config, configRepository models.EngineConfig, variantIndex int, previous string) (string, error) {
	segment, err := newestSegment(path.Join(cfg.HLSDirectory, strconv.Itoa(variantIndex)))
	if err != nil || segment == "" || segment == previous {
		return previous, err
	}
	ffmpegPath, err := utils.ValidatedFfmpegPath(configRepository.GetFfMpegPath())
	if err != nil {
		return previous, err
	}
	if err := makeThumbnail(ctx, ffmpegPath, segment, cfg.TempDir); err != nil {
		return previous, err
	}
	return segment, nil
}

// newestSegment returns the path of the latest segment in a folder, or nothing
// when there is none.
func newestSegment(framePath string) (string, error) {
	files, err := os.ReadDir(framePath)
	if err != nil {
		return "", err
	}

	var modTime time.Time
	var names []string
	for _, f := range files {
		if path.Ext(f.Name()) != ".ts" {
			continue
		}

		fi, err := f.Info()
		if err != nil {
			continue
		}

		if fi.Mode().IsRegular() {
			if !fi.ModTime().Before(modTime) {
				if fi.ModTime().After(modTime) {
					modTime = fi.ModTime()
					names = names[:0]
				}
				names = append(names, fi.Name())
			}
		}
	}
	if len(names) == 0 {
		return "", nil
	}
	return path.Join(framePath, names[0]), nil
}

// makeThumbnail writes the first picture of a segment to the thumbnail in
// directory.
func makeThumbnail(ctx context.Context, ffmpegPath, segment, directory string) error {
	// JPG takes less time to encode than PNG
	outputFile := path.Join(directory, ThumbnailFile)
	outputFileTemp := path.Join(directory, "tempthumbnail.jpg")

	thumbnailCmdFlags := []string{
		"-y",            // Overwrite file
		"-threads", "1", // Low priority processing
		"-t", "1", // Pull from frame 1
		"-i", segment, // Input
		"-f", "image2", // format
		"-vframes", "1", // Single frame
		outputFileTemp,
	}

	if _, err := exec.CommandContext(ctx, ffmpegPath, thumbnailCmdFlags...).Output(); err != nil {
		return err
	}

	// rename temp file
	if err := utils.Move(outputFileTemp, outputFile); err != nil {
		log.Errorln(err)
	}
	return nil
}
