package transcoder

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/teris-io/shortid"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/logging"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/utils"
)

// ffmpegFlagMap is the ffmpeg stream selection flag.
const ffmpegFlagMap = "-map"

type execInfo struct {
	binPath string
	command []string
}

func (e *execInfo) String() string {
	return e.binPath + " " + strings.Join(e.command, " ")
}

// Transcoder is a single instance of a video transcoder.
type Transcoder struct {
	codec Codec

	// cfg supplies runtime values (the HLS listener port discovered at
	// startup, the debug flag, the log directory) needed when building
	// the ffmpeg command line.
	cfg *config.Config

	stdin *io.PipeReader

	// process holds the live ffmpeg child process while the transcoder is
	// running. Set in Start, killed in Stop. stopped keeps a Start that comes
	// after Stop from launching it. processMu guards both.
	processMu sync.Mutex
	process   *os.Process
	stopped   bool

	// logMu guards lastLogMessage. Held briefly while
	// handleTranscoderMessage decides whether to emit a deduped log line
	// from the stderr-scanner goroutine.
	logMu sync.RWMutex
	// lastLogMessage is the most recent stderr line surfaced to the
	// logger; used to suppress immediate repeats.
	lastLogMessage string
	// logCount is how many messages were logged since logPeriod.
	logPeriod time.Time
	logCount  int

	TranscoderCompleted  func(error)
	playlistOutputPath   string
	ffmpegPath           string
	segmentIdentifier    string
	internalListenerPort string
	internalListenerHost string
	internalListenerKey  string
	input                string
	segmentOutputPath    string
	variants             []HLSVariant

	currentStreamOutputSettings []models.StreamOutputVariant
	currentLatencyLevel         models.LatencyLevel
	appendToStream              bool
	isEvent                     bool

	// continues keeps the video that is already there, because this transcoder
	// carries a broadcast on.
	continues bool

	// silentAudio gives the outputs a silent audio track, for an input that has
	// none.
	silentAudio bool

	// finishLimit is how long ffmpeg may go on after its input has ended. Zero
	// is for as long as it wants.
	finishLimit time.Duration
}

// HLSVariant is a combination of settings that results in a single HLS stream.
type HLSVariant struct {
	audioBitrate string // The audio bitrate

	videoSize VideoSize // Resizes the video via scaling
	index     int

	framerate    int // The output framerate
	videoBitrate int // The output bitrate

	cpuUsageLevel      int  // The amount of hardware to use for encoding a stream
	isVideoPassthrough bool // Override all settings and just copy the video stream

	isAudioPassthrough bool // Override all settings and just copy the audio stream
}

// VideoSize is the scaled size of the video output.
type VideoSize struct {
	Width  int
	Height int
}

// For limiting the output bitrate
// https://trac.ffmpeg.org/wiki/Limiting%20the%20output%20bitrate
// https://developer.apple.com/documentation/http_live_streaming/about_apple_s_http_live_streaming_tools
// Adjust the max & buffer size until the output bitrate doesn't exceed the ~+10% that Apple's media validator
// complains about.

// getAllocatedVideoBitrate returns the video bitrate we allocate after making some room for audio.
// 192 is pretty average.
func (v *HLSVariant) getAllocatedVideoBitrate() int {
	return int(float64(v.videoBitrate) - 192)
}

// getMaxVideoBitrate returns the maximum video bitrate we allow the encoder to support.
func (v *HLSVariant) getMaxVideoBitrate() int {
	return int(float64(v.getAllocatedVideoBitrate()) * 1.08)
}

// getBufferSize returns how often it checks the bitrate of encoded segments to see if it's too high/low.
func (v *HLSVariant) getBufferSize() int {
	return int(float64(v.getMaxVideoBitrate()))
}

// getString returns a WxH formatted getString for scaling video output.
func (v *VideoSize) getString() string {
	widthString := strconv.Itoa(v.Width)
	heightString := strconv.Itoa(v.Height)

	if widthString != "0" && heightString != "0" {
		return widthString + ":" + heightString
	} else if widthString != "0" {
		return widthString + ":-2"
	} else if heightString != "0" {
		return "-2:" + heightString
	}

	return ""
}

// Stop will stop the transcoder and kill all processing.
func (t *Transcoder) Stop() {
	log.Traceln("Transcoder STOP requested.")

	t.processMu.Lock()
	defer t.processMu.Unlock()
	t.stopped = true
	if t.process == nil {
		return
	}
	if err := t.process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		log.Errorln(err)
	}
}

func (t *Transcoder) isStopped() bool {
	t.processMu.Lock()
	defer t.processMu.Unlock()
	return t.stopped
}

func (t *Transcoder) startProcess(command *exec.Cmd) error {
	t.processMu.Lock()
	defer t.processMu.Unlock()
	if t.stopped {
		return errors.New("the transcoder was stopped before it started")
	}
	if err := command.Start(); err != nil {
		return err
	}
	t.process = command.Process
	return nil
}

// Start will execute the transcoding process with the settings previously set.
// It returns when the process has ended, or right away if it can't be started;
// TranscoderCompleted is told in both cases.
func (t *Transcoder) Start(shouldLog bool) {
	flags := t.getFlags()
	if shouldLog {
		log.Infof("Processing video using codec %s with %d output qualities configured.", t.codec.DisplayName(), len(t.variants))
	}

	err := t.run(flags)
	if t.TranscoderCompleted != nil {
		t.TranscoderCompleted(err)
	}

	if err == nil || t.isStopped() {
		return
	}
	if exitErr := (*exec.ExitError)(nil); !errors.As(err, &exitErr) {
		log.Errorln("unable to process video:", err)
		return
	}
	log.Errorln("transcoding error. look at", logging.GetTranscoderLogFilePath(t.cfg.LogDirectory), "to help debug. your copy of ffmpeg may not support your selected codec of", t.codec.Name(), "https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#video")
}

func (t *Transcoder) run(flags *execInfo) error {
	if err := t.createVariantDirectories(); err != nil {
		return err
	}
	command := flags.String()

	if t.cfg.EnableDebugFeatures {
		log.Println(command)
	}

	commandExec := exec.Command(flags.binPath, flags.command...) // nolint: gosec

	if t.stdin != nil {
		commandExec.Stdin = t.stdin
		if t.finishLimit > 0 {
			ran := make(chan struct{})
			defer close(ran)
			commandExec.Stdin = &endingReader{Reader: t.stdin, onEnd: func() { t.killAfterLimit(ran) }}
		}
	}

	stdout, err := commandExec.StderrPipe()
	if err != nil {
		return err
	}

	if err := t.startProcess(commandExec); err != nil {
		return fmt.Errorf("ffmpeg did not start: %w", err)
	}

	transcoderLog := logging.GetTranscoderLogWriter(t.cfg.LogDirectory)
	fmt.Fprintf(transcoderLog, "ffmpeg started on %s\nCommand line:\n%s\n", time.Now().Format(time.RFC3339), command)

	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			fmt.Fprintln(transcoderLog, line)
			if message, ok := surfaceableTranscoderMessage(line); ok {
				t.handleTranscoderMessage(message)
			}
		}
	}()

	return commandExec.Wait()
}

// SetOutput sets the latency and the qualities to write, in place of the ones in
// the configuration.
func (t *Transcoder) SetOutput(latency models.LatencyLevel, qualities []models.StreamOutputVariant) {
	t.currentLatencyLevel = latency
	t.currentStreamOutputSettings = qualities
	t.variants = nil
	for index, quality := range qualities {
		t.AddVariant(getVariantFromConfigQuality(quality, index))
	}
}

// SetContinues makes the transcoder keep the video that an earlier one of the
// same broadcast wrote.
func (t *Transcoder) SetContinues(continues bool) {
	t.continues = continues
}

// SetSilentAudio gives the outputs a silent audio track. An input without audio
// needs it.
func (t *Transcoder) SetSilentAudio(silent bool) {
	t.silentAudio = silent
}

// SetFinishLimit kills ffmpeg when it is still busy this long after its input
// has ended.
func (t *Transcoder) SetFinishLimit(limit time.Duration) {
	t.finishLimit = limit
}

// killAfterLimit makes sure that ffmpeg ends. ran is closed once it has.
func (t *Transcoder) killAfterLimit(ran <-chan struct{}) {
	go func() {
		limit := time.NewTimer(t.finishLimit)
		defer limit.Stop()
		select {
		case <-ran:
		case <-limit.C:
			log.Warnln("The transcoder did not finish in time.")
			t.Stop()
		}
	}()
}

// endingReader reports the end of what it reads.
type endingReader struct {
	io.Reader
	onEnd func()
	ended bool
}

func (r *endingReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if err != nil && !r.ended {
		r.ended = true
		r.onEnd()
	}
	return n, err
}

// SetLatencyLevel will set the latency level for the instance of the transcoder.
func (t *Transcoder) SetLatencyLevel(level models.LatencyLevel) {
	t.currentLatencyLevel = level
}

// SetIsEvent will allow you to set a stream as an "event".
func (t *Transcoder) SetIsEvent(isEvent bool) {
	t.isEvent = isEvent
}

func (t *Transcoder) GetString() string {
	ffmpegFlags := t.getFlags()
	return ffmpegFlags.String()
}

func (t *Transcoder) getFlags() *execInfo {
	host := t.internalListenerHost
	if host == "" {
		host = "127.0.0.1"
	}
	localListenerAddress := "http://" + net.JoinHostPort(host, t.internalListenerPort)
	if t.internalListenerKey != "" {
		localListenerAddress += "/" + t.internalListenerKey
	}

	hlsOptionFlags := []string{
		"program_date_time",
		"independent_segments",
	}

	if t.appendToStream {
		hlsOptionFlags = append(hlsOptionFlags, "append_list")
	}

	if t.segmentIdentifier == "" {
		t.segmentIdentifier = shortid.MustGenerate()
	}

	hlsEventString := make([]string, 0, 2)
	if t.isEvent {
		hlsEventString = append(hlsEventString, "-hls_playlist_type", "event")
	} else {
		// Don't let the transcoder close the playlist. We do it manually.
		hlsOptionFlags = append(hlsOptionFlags, "omit_endlist")
	}

	hlsOptionsString := make([]string, 0, len(hlsOptionFlags))
	if len(hlsOptionFlags) > 0 {
		hlsOptionsString = append(hlsOptionsString, "-hls_flags", strings.Join(hlsOptionFlags, "+"))
	}

	ffmpegFlags := make([]string, 0, 64)
	// level+info tags each stderr line with its log level so the scanner can
	// separate diagnostic output (kept in transcoder.log) from problems that
	// get surfaced to the djl-stream log.
	ffmpegFlags = append(ffmpegFlags, "-hide_banner", "-nostats", "-loglevel", "level+info")
	ffmpegFlags = append(ffmpegFlags, t.codec.GlobalFlags()...)
	ffmpegFlags = append(ffmpegFlags, []string{
		"-fflags", "+genpts", // Generate presentation time stamp if missing
		"-flags", "+cgop", // Force closed GOPs
	}...)
	if t.silentAudio {
		// Otherwise ffmpeg spends several seconds looking for an audio track.
		ffmpegFlags = append(ffmpegFlags, "-analyzeduration", "1000000")
	}
	ffmpegFlags = append(ffmpegFlags, "-i", t.input)
	if t.silentAudio {
		ffmpegFlags = append(ffmpegFlags,
			"-f", "lavfi", "-i", "anullsrc=channel_layout=stereo:sample_rate=48000",
			"-shortest", // The silence has no end of its own
		)
	}

	ffmpegFlags = append(ffmpegFlags, t.getVariantsString()...)
	ffmpegFlags = append(ffmpegFlags, []string{
		// HLS Output
		"-f", "hls",

		"-hls_time", strconv.Itoa(t.currentLatencyLevel.SecondsPerSegment), // Length of each segment
		"-hls_list_size", strconv.Itoa(t.currentLatencyLevel.SegmentCount), // Max # in variant playlist
	}...)
	ffmpegFlags = append(ffmpegFlags, hlsOptionsString...)
	ffmpegFlags = append(ffmpegFlags, hlsEventString...)
	ffmpegFlags = append(ffmpegFlags, []string{
		"-segment_format_options", "mpegts_flags=mpegts_copyts=1",
	}...)
	ffmpegFlags = append(ffmpegFlags, t.codec.ExtraArguments()...)

	ffmpegFlags = append(ffmpegFlags, []string{
		// Video settings
		"-pix_fmt", t.codec.PixelFormat(),
		"-sc_threshold", "0", // Disable scene change detection for creating segments

		// Filenames
		"-master_pl_name", masterPlaylist,

		"-hls_segment_filename", localListenerAddress + "/%v/stream-" + t.segmentIdentifier + "-%d.ts", // Send HLS segments back to us over HTTP
		"-max_muxing_queue_size", "400", // Workaround for Too many packets error: https://trac.ffmpeg.org/ticket/6375?cversion=0

		"-method", "PUT", // HLS results sent back to us will be over PUTs

		localListenerAddress + "/%v/stream.m3u8", // Send HLS playlists back to us over HTTP
	}...)

	return &execInfo{
		binPath: t.ffmpegPath,
		command: ffmpegFlags,
	}
}

func getVariantFromConfigQuality(quality models.StreamOutputVariant, index int) HLSVariant {
	variant := HLSVariant{}
	variant.index = index
	variant.isAudioPassthrough = quality.IsAudioPassthrough
	variant.isVideoPassthrough = quality.IsVideoPassthrough

	// If no audio bitrate is specified then we pass through original audio
	if quality.AudioBitrate == 0 {
		variant.isAudioPassthrough = true
	}

	if quality.VideoBitrate == 0 {
		quality.VideoBitrate = 1200
	}

	// If the video is being passed through then
	// don't continue to set options on the variant.
	if variant.isVideoPassthrough {
		return variant
	}

	// Set a default, reasonable preset if one is not provided.
	// "superfast" and "ultrafast" are generally not recommended since they look bad.
	// https://trac.ffmpeg.org/wiki/Encode/H.264
	variant.cpuUsageLevel = quality.CPUUsageLevel

	variant.SetVideoBitrate(quality.VideoBitrate)
	variant.SetAudioBitrate(strconv.Itoa(quality.AudioBitrate) + "k")
	variant.SetVideoScalingWidth(quality.ScaledWidth)
	variant.SetVideoScalingHeight(quality.ScaledHeight)
	variant.SetVideoFramerate(quality.GetFramerate())

	return variant
}

// NewTranscoder will return a new Transcoder, populated by the config. It
// fails when there is no usable copy of ffmpeg.
func NewTranscoder(cfg *config.Config, configRepository models.EngineConfig) (*Transcoder, error) {
	ffmpegPath, err := utils.ValidatedFfmpegPath(configRepository.GetFfMpegPath())
	if err != nil {
		return nil, err
	}

	transcoder := new(Transcoder)
	transcoder.cfg = cfg
	transcoder.ffmpegPath = ffmpegPath
	transcoder.internalListenerPort = cfg.InternalHLSListenerPort
	transcoder.internalListenerHost = cfg.InternalHLSListenerHost
	transcoder.internalListenerKey = cfg.InternalHLSListenerKey

	transcoder.codec = getCodec(configRepository.GetVideoCodec())
	transcoder.segmentOutputPath = cfg.HLSDirectory
	transcoder.playlistOutputPath = cfg.HLSDirectory

	transcoder.input = "pipe:0" // stdin

	transcoder.SetOutput(configRepository.GetStreamLatencyLevel(), configRepository.GetStreamOutputVariants())

	return transcoder, nil
}

// Uses `map` https://www.ffmpeg.org/ffmpeg-all.html#Stream-specifiers-1 https://www.ffmpeg.org/ffmpeg-all.html#Advanced-options
func (v *HLSVariant) getVariantString(t *Transcoder) []string {
	variantEncoderCommands := v.getVideoQualityString(t)
	if t.silentAudio {
		variantEncoderCommands = append(variantEncoderCommands, v.getSilentAudioString()...)
	} else {
		variantEncoderCommands = append(variantEncoderCommands, v.getAudioQualityString()...)
	}

	if (v.videoSize.Width != 0 || v.videoSize.Height != 0) && !v.isVideoPassthrough {
		// Order here matters, you must scale before changing hardware formats
		filters := []string{
			v.getScalingString(t.codec.Scaler()),
		}
		if t.codec.ExtraFilters() != "" {
			filters = append(filters, t.codec.ExtraFilters())
		}
		scalingAlgorithm := "bilinear"
		variantEncoderCommands = append(variantEncoderCommands, []string{
			"-sws_flags", scalingAlgorithm,
			"-filter:v:" + strconv.Itoa(v.index), strings.Join(filters, ","),
		}...)
	} else if t.codec.ExtraFilters() != "" && !v.isVideoPassthrough {
		variantEncoderCommands = append(variantEncoderCommands, []string{
			"-filter:v:" + strconv.Itoa(v.index), t.codec.ExtraFilters(),
		}...)
	}

	preset := t.codec.GetPresetForLevel(v.cpuUsageLevel)
	if preset != "" {
		variantEncoderCommands = append(variantEncoderCommands, []string{
			"-preset", preset,
		}...)
	}

	return variantEncoderCommands
}

// Get the command flags for the variants.
func (t *Transcoder) getVariantsString() []string {
	variantsCommandFlags := make([]string, 0, len(t.variants)*20)
	streamMap := make([]string, 0, len(t.variants))

	for _, variant := range t.variants {
		variantsCommandFlags = append(variantsCommandFlags, variant.getVariantString(t)...)
		streamMap = append(streamMap, fmt.Sprintf("v:%d,a:%d", variant.index, variant.index))
	}
	variantsCommandFlags = append(variantsCommandFlags, "-var_stream_map", strings.Join(streamMap, " "))
	return variantsCommandFlags
}

// Video Scaling
// https://trac.ffmpeg.org/wiki/Scaling
// If we'd like to keep the aspect ratio, we need to specify only one component, either width or height.
// Some codecs require the size of width and height to be a multiple of n. You can achieve this by setting the width or height to -n.

// SetVideoScalingWidth will set the scaled video width of this variant.
func (v *HLSVariant) SetVideoScalingWidth(width int) {
	v.videoSize.Width = width
}

// SetVideoScalingHeight will set the scaled video height of this variant.
func (v *HLSVariant) SetVideoScalingHeight(height int) {
	v.videoSize.Height = height
}

func (v *HLSVariant) getScalingString(scaler string) string {
	if scaler == "" {
		scaler = "scale"
	}
	return fmt.Sprintf("%s=%s", scaler, v.videoSize.getString())
}

// Video Quality

// SetVideoBitrate will set the output bitrate of this variant's video.
func (v *HLSVariant) SetVideoBitrate(bitrate int) {
	v.videoBitrate = bitrate
}

func (v *HLSVariant) getVideoQualityString(t *Transcoder) []string {
	if v.isVideoPassthrough {
		return []string{
			ffmpegFlagMap, "v:0", fmt.Sprintf("-c:v:%d", v.index), "copy",
		}
	}

	gop := v.framerate * t.currentLatencyLevel.SecondsPerSegment // force an i-frame every segment
	cmd := make([]string, 0, 20)
	cmd = append(
		cmd,
		ffmpegFlagMap, "v:0",
		fmt.Sprintf("-c:v:%d", v.index), t.codec.Name(), // Video codec used for this variant
		fmt.Sprintf("-b:v:%d", v.index), fmt.Sprintf("%dk", v.getAllocatedVideoBitrate()), // The average bitrate for this variant allowing space for audio
		fmt.Sprintf("-maxrate:v:%d", v.index), fmt.Sprintf("%dk", v.getMaxVideoBitrate()), // The max bitrate allowed for this variant
		fmt.Sprintf("-g:v:%d", v.index), fmt.Sprintf("%d", gop), // Suggested interval where i-frames are encoded into the segments
		fmt.Sprintf("-keyint_min:v:%d", v.index), fmt.Sprintf("%d", gop), // minimum i-keyframe interval
		fmt.Sprintf("-r:v:%d", v.index), fmt.Sprintf("%d", v.framerate),
	)
	cmd = append(cmd, t.codec.VariantFlags(v)...)

	return cmd
}

// SetVideoFramerate will set the output framerate of this variant's video.
func (v *HLSVariant) SetVideoFramerate(framerate int) {
	v.framerate = framerate
}

// SetCPUUsageLevel will set the hardware usage of this variant.
func (v *HLSVariant) SetCPUUsageLevel(level int) {
	v.cpuUsageLevel = level
}

// Audio Quality

// SetAudioBitrate will set the output framerate of this variant's audio.
func (v *HLSVariant) SetAudioBitrate(bitrate string) {
	v.audioBitrate = bitrate
}

func (v *HLSVariant) getAudioQualityString() []string {
	if v.isAudioPassthrough {
		return []string{
			ffmpegFlagMap, "a:0?", fmt.Sprintf("-c:a:%d", v.index), "copy",
		}
	}

	// libfdk_aac is not a part of every ffmpeg install, so use "aac" instead
	encoderCodec := "aac"
	return []string{
		ffmpegFlagMap, "a:0?",
		fmt.Sprintf("-c:a:%d", v.index), encoderCodec,
		fmt.Sprintf("-b:a:%d", v.index), v.audioBitrate,
	}
}

// getSilentAudioString encodes the generated silence, which can't be passed
// through.
func (v *HLSVariant) getSilentAudioString() []string {
	return []string{
		ffmpegFlagMap, "1:a:0",
		fmt.Sprintf("-c:a:%d", v.index), "aac",
		fmt.Sprintf("-b:a:%d", v.index), "64k",
	}
}

// AddVariant adds a new HLS variant to include in the output.
func (t *Transcoder) AddVariant(variant HLSVariant) {
	variant.index = len(t.variants)
	t.variants = append(t.variants, variant)
}

// SetInput sets the input stream on the filesystem.
func (t *Transcoder) SetInput(input string) {
	t.input = input
}

// SetStdin sets the Stdin of the ffmpeg command.
func (t *Transcoder) SetStdin(pipe *io.PipeReader) {
	t.stdin = pipe
}

// SetOutputPath sets the root directory that should include playlists and video segments.
func (t *Transcoder) SetOutputPath(output string) {
	t.segmentOutputPath = output
}

// SetIdentifier enables appending a unique identifier to segment file name.
func (t *Transcoder) SetIdentifier(output string) {
	t.segmentIdentifier = output
}

// SetInternalHTTPPort will set the port to be used for internal communication.
func (t *Transcoder) SetInternalHTTPPort(port string) {
	t.internalListenerPort = port
}

// SetInternalHTTPHost sets the host the transcoder PUTs finished HLS output
// to. Defaults to 127.0.0.1 when unset.
func (t *Transcoder) SetInternalHTTPHost(host string) {
	t.internalListenerHost = host
}

// SetCodec will set the codec to be used for the transocder.
func (t *Transcoder) SetCodec(codecName string) {
	t.codec = getCodec(codecName)
}
