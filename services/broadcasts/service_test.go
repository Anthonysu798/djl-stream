package broadcasts

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/nareix/joy5/av"
	joyrtmp "github.com/nareix/joy5/format/rtmp"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/broadcastrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
)

const (
	// ffmpegEnv makes this test binary act as ffmpeg.
	ffmpegEnv = "DJL_STREAM_TEST_FFMPEG"

	// startedFile has the process id of every ffmpeg that was started.
	startedFile = "ffmpeg-started"

	waitLimit = 20 * time.Second
)

func TestMain(m *testing.M) {
	if os.Getenv(ffmpegEnv) != "" {
		if err := actAsFfmpeg(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

// actAsFfmpeg uploads one segment and the playlists right away, and then reads
// its input to the end.
func actAsFfmpeg(args []string) error {
	if slices.Contains(args, "image2") {
		return os.WriteFile(args[len(args)-1], []byte("picture"), 0o600)
	}

	started, err := os.OpenFile(startedFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	fmt.Fprintln(started, os.Getpid())
	_ = started.Close()

	variant := strings.Replace(args[len(args)-1], "%v", "0", 1)
	var segment string
	for i, arg := range args {
		if arg == "-hls_segment_filename" {
			segment = strings.NewReplacer("%v", "0", "%d", "0").Replace(args[i+1])
		}
	}
	content := "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-TARGETDURATION:3\n#EXT-X-MEDIA-SEQUENCE:0\n#EXTINF:3.000000,\n" + filepath.Base(segment) + "\n"
	for _, upload := range []struct{ url, body string }{
		{segment, "video"}, {variant, content}, {strings.Replace(variant, "/0/", "/", 1), "#EXTM3U\n0/stream.m3u8\n"},
	} {
		request, err := http.NewRequest(http.MethodPut, upload.url, bytes.NewReader([]byte(upload.body)))
		if err != nil {
			return err
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return err
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("uploading %s: status %d", upload.url, response.StatusCode)
		}
	}
	_, err = io.Copy(io.Discard, os.Stdin)
	return err
}

// directory knows channels by their stream keys.
type directory struct {
	mu       sync.Mutex
	channels map[string]*models.Channel
}

func (d *directory) find(matches func(string, *models.Channel) bool) (*models.Channel, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for key, channel := range d.channels {
		if matches(key, channel) {
			found := *channel
			return &found, nil
		}
	}
	return nil, models.ErrChannelNotFound
}

func (d *directory) ChannelByStreamKey(streamKey string) (*models.Channel, error) {
	return d.find(func(key string, _ *models.Channel) bool { return key == streamKey })
}

func (d *directory) ChannelByID(channelID string) (*models.Channel, error) {
	return d.find(func(_ string, channel *models.Channel) bool { return channel.ID == channelID })
}

func (d *directory) change(streamKey string, do func(*models.Channel)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	do(d.channels[streamKey])
}

// activity notes what is reported.
type activity struct {
	models.Activity
	mu                sync.Mutex
	watched, streamed []string
}

func (a *activity) Watched(accountID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.watched = append(a.watched, accountID)
}

func (a *activity) Streamed(accountID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.streamed = append(a.streamed, accountID)
}

// platform is a server with the channels "one" and "two", whose stream keys are
// "key-one" and "key-two".
type platform struct {
	*Service
	directory *directory
	activity  *activity
	settings  configrepository.ConfigRepository
	store     *datastore.Datastore
	address   string
}

func newPlatform(t *testing.T) *platform {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for ffmpeg is a shell script")
	}
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("ffmpeg", []byte("#!/bin/sh\n"+ffmpegEnv+"=1 exec '"+executable+"' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(startedFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	ds, err := datastore.SetupPersistence("test.db", "backup")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	settings := configrepository.New(ds)
	// The default depends on the machine that runs the test.
	limits := settings.GetPlatformSettings()
	limits.MaxLiveChannels = 10
	if err := settings.SetPlatformSettings(limits); err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	if err := errors.Join(settings.SetRTMPPortNumber(float64(port)), settings.SetReconnectWait(60)); err != nil {
		t.Fatal(err)
	}

	cfg := config.NewDefault()
	cfg.LogDirectory = "logs"
	p := &platform{
		directory: &directory{channels: map[string]*models.Channel{
			"key-one": {ID: "one", AccountID: "ada", Handle: "ada", Title: "First", EmailVerified: true},
			"key-two": {ID: "two", AccountID: "ben", Handle: "ben", Title: "Second", EmailVerified: true},
		}},
		activity: &activity{},
		settings: settings,
		store:    ds,
		address:  net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
	}
	p.Service = New(Deps{
		Repository:       broadcastrepository.New(ds),
		Channels:         p.directory,
		Activity:         p.activity,
		ConfigRepository: settings,
		Config:           cfg,
	})
	p.closeAfter = 100 * time.Millisecond

	ingest := rtmp.New(rtmp.Deps{ConfigRepository: settings, Config: cfg})
	ingest.SetChannels(p.Service)
	go ingest.Start(func(*rtmp.Broadcast) error { return errors.New("not under test") }, func(models.Broadcaster) {})
	t.Cleanup(func() {
		ingest.Stop()
		p.stop()
	})
	eventually(t, "listening", func() bool {
		conn, err := net.Dial("tcp", p.address)
		if err == nil {
			_ = conn.Close()
		}
		return err == nil
	})
	return p
}

func (p *platform) stop() {
	ctx, cancel := context.WithTimeout(context.Background(), waitLimit)
	defer cancel()
	p.Stop(ctx)
}

func (p *platform) start(t *testing.T) {
	t.Helper()
	if err := p.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func eventually(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(waitLimit); !done(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("never happened:", what)
		}
	}
}

// software is broadcasting software. closed is closed once it was disconnected.
type software struct {
	conn   net.Conn
	closed chan struct{}
}

// broadcast sends video until it is disconnected.
func (p *platform) broadcast(streamKey string) software {
	return p.send(streamKey, av.H264, av.Packet{Type: av.H264DecoderConfig, Data: []byte{1}}, av.Packet{Type: av.AACDecoderConfig, Data: []byte{1}})
}

// send sends what comes first, and then packets of one type.
func (p *platform) send(streamKey string, packetType int, first ...av.Packet) software {
	s := software{closed: make(chan struct{})}
	c, conn, err := joyrtmp.NewClient().Dial("rtmp://"+p.address+"/live/"+streamKey, joyrtmp.PrepareWriting)
	if err != nil {
		close(s.closed)
		return s
	}
	s.conn = conn
	go func() {
		defer close(s.closed)
		defer conn.Close()
		for _, pkt := range first {
			if c.WritePacket(pkt) != nil {
				return
			}
		}
		for i := 0; ; i++ {
			pkt := av.Packet{Type: packetType, Data: make([]byte, 100), Time: time.Duration(i) * 10 * time.Millisecond}
			if c.WritePacket(pkt) != nil {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	return s
}

func (s software) waitUntilClosed(t *testing.T) {
	t.Helper()
	select {
	case <-s.closed:
	case <-time.After(waitLimit):
		t.Fatal("the software is still connected")
	}
}

func (p *platform) isLive(channelID string) bool {
	_, live := p.LiveChannel(channelID)
	return live
}

func (p *platform) goLive(t *testing.T, channelID string) software {
	t.Helper()
	s := p.broadcast("key-" + channelID)
	eventually(t, channelID+" is live", func() bool { return p.isLive(channelID) })
	return s
}

func (p *platform) channelCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.open)
}

// transcoders returns how many were started and how many of them are running.
func transcoders(t *testing.T) (started, running int) {
	t.Helper()
	content, err := os.ReadFile(startedFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range strings.Fields(string(content)) {
		pid, err := strconv.Atoi(field)
		if err != nil {
			t.Fatal(err)
		}
		started++
		if process, err := os.FindProcess(pid); err == nil && process.Signal(syscall.Signal(0)) == nil {
			running++
		}
	}
	return started, running
}

func (p *platform) expectNothingLeft(t *testing.T) {
	t.Helper()
	eventually(t, "every channel is closed", func() bool { return p.channelCount() == 0 })
	p.cleanUps.Wait()
	if _, running := transcoders(t); running != 0 {
		t.Errorf("%d transcoders are still running", running)
	}
	if left, _ := filepath.Glob("data/channels/*"); len(left) != 0 {
		t.Errorf("folders are left: %v", left)
	}
}

func TestChannelsAreLiveAtTheSameTime(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	goroutines := runtime.NumGoroutine()

	one := p.goLive(t, "one")
	two := p.goLive(t, "two")
	if live := p.Live(); len(live) != 2 || live[0].BroadcastID == live[1].BroadcastID {
		t.Fatalf("live: %+v", live)
	}
	first, _ := p.VideoDirectory("one")
	second, _ := p.VideoDirectory("two")
	if !strings.HasPrefix(first, filepath.Join("data", "channels", "one.")) || !strings.HasPrefix(second, filepath.Join("data", "channels", "two.")) {
		t.Errorf("the video is in %q and %q", first, second)
	}
	for _, directory := range []string{first, second} {
		eventually(t, "a master playlist", func() bool { _, err := os.Stat(filepath.Join(directory, "stream.m3u8")); return err == nil })
	}

	if !p.End("one") {
		t.Error("nothing was ended")
	}
	if p.isLive("one") || !p.isLive("two") {
		t.Error("the wrong channel has ended")
	}
	if p.End("one") {
		t.Error("ended twice")
	}
	if playlist, err := os.ReadFile(filepath.Join(first, "0", "stream.m3u8")); err != nil || !strings.Contains(string(playlist), "#EXT-X-ENDLIST") {
		t.Errorf("players don't learn that the stream has ended: %v\n%s", err, playlist)
	}
	eventually(t, "the folder is gone", func() bool { _, err := os.Stat(filepath.Dir(first)); return os.IsNotExist(err) })
	if _, found := p.VideoDirectory("one"); found {
		t.Error("the closed channel still has a folder")
	}
	if _, err := os.Stat(filepath.Join(second, "0", "stream.m3u8")); err != nil {
		t.Error("the video of the other channel is gone:", err)
	}

	_ = two.conn.Close()
	eventually(t, "two waits for its creator", func() bool { return p.isReconnecting("two") })
	p.End("two")

	for _, id := range []string{"one", "two"} {
		ended, err := p.repository.Ended(id, 10)
		if err != nil || len(ended) != 1 || ended[0].EndedAt == nil || ended[0].Title == "" {
			t.Errorf("%s: %+v, %v", id, ended, err)
		}
	}
	// The first is still sending, which is ignored until it stops.
	_ = one.conn.Close()
	p.mu.Lock()
	for _, c := range p.open {
		c.slot.Release()
	}
	p.mu.Unlock()
	p.expectNothingLeft(t)
	eventually(t, "every goroutine has ended", func() bool { return runtime.NumGoroutine() <= goroutines })
}

func TestLimitOfLiveChannels(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	settings := models.DefaultPlatformSettings()
	settings.MaxLiveChannels = 1
	if err := p.settings.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}

	first := p.goLive(t, "one")
	p.broadcast("key-two").waitUntilClosed(t)
	if got := p.Status("two"); got.Refused != RefusedServerFull || got.Live != nil {
		t.Errorf("status of the refused channel: %+v", got)
	}

	// A creator who reconnects has a place already.
	live, _ := p.LiveChannel("one")
	_ = first.conn.Close()
	eventually(t, "waiting for the creator", func() bool { return p.isReconnecting("one") })
	p.broadcast("key-two").waitUntilClosed(t)
	p.broadcast("key-one")
	eventually(t, "the creator is back", func() bool { return !p.isReconnecting("one") })
	if again, ok := p.LiveChannel("one"); !ok || again.BroadcastID != live.BroadcastID {
		t.Error("the stream did not go on")
	}

	p.End("one")
	eventually(t, "the place is free", func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.placesTaken() == 0
	})
	p.goLive(t, "two")
	if got := p.Status("two"); got.Refused != "" || got.Live == nil {
		t.Errorf("status after it went live: %+v", got)
	}
}

// Software without video can be connected all the time, and must not keep
// anybody else out.
func TestOnlyVideoTakesAPlace(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	settings := models.DefaultPlatformSettings()
	settings.MaxLiveChannels = 1
	if err := p.settings.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}

	video := av.Packet{Type: av.H264DecoderConfig, Data: []byte{1}}
	audio := av.Packet{Type: av.AACDecoderConfig, Data: []byte{1}}
	for name, first := range map[string][]av.Packet{"only audio": {audio}, "video that never comes": {video, audio}} {
		useless := p.send("key-one", av.AAC, first...)
		eventually(t, name+" is connected", func() bool { return p.channelCount() == 1 })
		p.mu.Lock()
		taken := p.placesTaken()
		p.mu.Unlock()
		if taken != 0 {
			t.Errorf("%s: %d places are taken", name, taken)
		}
		two := p.goLive(t, "two")
		useless.waitUntilClosed(t)
		if got := p.Status("one").Refused; got != RefusedNoVideo {
			t.Errorf("%s: refused because of %q", name, got)
		}
		_ = two.conn.Close()
		p.End("two")
		p.mu.Lock()
		for _, c := range p.open {
			c.slot.Release()
		}
		p.mu.Unlock()
		p.expectNothingLeft(t)
	}
}

// The object storage takes its time to remove a stream that has ended.
func TestCreatorReturnsDuringTheCleanup(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	removing, goOn := make(chan struct{}), make(chan struct{})
	var once sync.Once
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if r.Method == http.MethodGet {
			once.Do(func() { close(removing) })
			<-goOn
			_, _ = io.WriteString(w, "<ListBucketResult/>")
		}
	}))
	defer storage.Close()
	defer p.stop()
	if err := p.settings.SetS3Config(models.S3{
		Enabled: true, Endpoint: storage.URL, AccessKey: "key", Secret: "secret", Region: "region", Bucket: "bucket", ForcePathStyle: true,
	}); err != nil {
		t.Fatal(err)
	}

	first := p.goLive(t, "one")
	before, _ := p.VideoDirectory("one")
	_ = first.conn.Close()
	eventually(t, "waiting for the creator", func() bool { return p.isReconnecting("one") })
	p.End("one")
	p.mu.Lock()
	p.open["one"].slot.Release()
	p.mu.Unlock()
	select {
	case <-removing:
	case <-time.After(waitLimit):
		t.Fatal("nothing is cleaned up")
	}

	returned := p.goLive(t, "one")
	after, _ := p.VideoDirectory("one")
	if before == after {
		t.Errorf("both streams use %s", after)
	}
	close(goOn)
	eventually(t, "the first folder is gone", func() bool { _, err := os.Stat(filepath.Dir(before)); return os.IsNotExist(err) })
	select {
	case <-returned.closed:
		t.Error("the creator was disconnected by the cleanup")
	default:
	}
	if _, err := os.Stat(filepath.Join(after, "0", "stream.m3u8")); err != nil || !p.isLive("one") {
		t.Error("the new stream was cleaned up too:", err)
	}
}

func TestThumbnailComesWithTheFirstVideo(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	p.closeAfter = time.Minute
	p.goLive(t, "one")
	eventually(t, "there is a thumbnail", func() bool { live, _ := p.LiveChannel("one"); return live.HasThumbnail })
	directory, found := p.PicturesDirectory("one")
	if picture, err := os.ReadFile(filepath.Join(directory, "thumbnail.jpg")); !found || string(picture) != "picture" {
		t.Errorf("found %t, %q, %v", found, picture, err)
	}

	p.mu.Lock()
	c := p.open["one"]
	p.mu.Unlock()
	p.End("one")
	if _, found := p.PicturesDirectory("one"); found {
		t.Error("a picture is shown after the end")
	}

	// The next broadcast doesn't start with the picture of this one.
	c.Started()
	if _, err := os.Stat(filepath.Join(directory, "thumbnail.jpg")); !os.IsNotExist(err) {
		t.Error("the old picture is still there:", err)
	}
	c.Offline()
}

func (p *platform) isReconnecting(channelID string) bool {
	live, _ := p.LiveChannel(channelID)
	return live.Reconnecting
}

func TestCreatorsWhoMayNotStream(t *testing.T) {
	p := newPlatform(t)
	p.broadcast("key-one").waitUntilClosed(t)
	if p.channelCount() != 0 {
		t.Fatal("somebody was let in before the start")
	}
	p.start(t)

	p.directory.change("key-one", func(c *models.Channel) { c.EmailVerified = false })
	p.directory.change("key-two", func(c *models.Channel) { c.Suspended = true })
	for key, want := range map[string]Refusal{"key-one": RefusedEmailUnverified, "key-two": RefusedSuspended, "unknown": ""} {
		p.broadcast(key).waitUntilClosed(t)
		if got := p.Status(strings.TrimPrefix(key, "key-")).Refused; got != want {
			t.Errorf("%s was refused because of %q, want %q", key, got, want)
		}
	}

	p.directory.change("key-one", func(c *models.Channel) { c.EmailVerified = true })
	p.goLive(t, "one")
	p.broadcast("key-one").waitUntilClosed(t)
	eventually(t, "the second software is reported", func() bool { return p.Status("one").Refused == RefusedAlreadyLive })

	// The reasons for software come from the slot.
	p.directory.change("key-two", func(c *models.Channel) { c.Suspended = false })
	newChannel(p.Service, &models.Channel{ID: "two"}).rememberRefusal(rtmp.ErrNoVideo)
	if got := p.Status("two").Refused; got != RefusedNoVideo {
		t.Errorf("software without video was refused because of %q", got)
	}
	if !p.isLive("one") {
		t.Error("the second software ended the stream")
	}
	p.End("one")
	if got := p.Status("one").Refused; got != "" {
		t.Errorf("still refused because of %q although the stream has ended", got)
	}
}

// gate keeps out the accounts and addresses in it.
type gate map[string]bool

func (g gate) MaySignUp(string, string) (bool, error) { return true, nil }

func (g gate) MayGoLive(accountID, ipAddress string) (bool, error) {
	return !g[accountID] && !g[ipAddress], nil
}

func TestCreatorsWhoAreKeptOut(t *testing.T) {
	p := newPlatform(t)
	p.gate = gate{"ada": true}
	p.start(t)
	p.broadcast("key-one").waitUntilClosed(t)
	if got := p.Status("one").Refused; got != RefusedBlocked {
		t.Errorf("refused because of %q", got)
	}
	p.goLive(t, "two")
}

func TestAddressOfABroadcastIsStored(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	p.goLive(t, "one")
	var address string
	eventually(t, "the broadcast is stored", func() bool {
		return p.store.DB.QueryRow("SELECT ip_address FROM broadcasts").Scan(&address) == nil
	})
	if address != "127.0.0.1" {
		t.Errorf("the address is %q", address)
	}

	p.mu.Lock()
	c := p.open["one"]
	p.mu.Unlock()
	for _, next := range []string{"127.0.0.1", "127.0.0.10", "2001:db8::1", "127.0.0.1"} {
		c.cameFrom(next)
	}
	if err := p.store.DB.QueryRow("SELECT ip_address FROM broadcasts").Scan(&address); err != nil || address != "127.0.0.1, 127.0.0.10, 2001:db8::1" {
		t.Errorf("after it moved the addresses are %q, %v", address, err)
	}
}

func TestEndAfterTheKeyWasReset(t *testing.T) {
	p := newPlatform(t)
	p.start(t)

	// With a key that is still good the software stays connected and is ignored.
	kept := p.goLive(t, "one")
	p.End("one")
	select {
	case <-kept.closed:
		t.Error("the software was disconnected, so it would come back by itself")
	case <-time.After(300 * time.Millisecond):
	}
	// It is remembered for as long as it sends, without anything running for it.
	eventually(t, "the channel is merely on hold", func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		c := p.open["one"]
		return c != nil && c.stream == nil && c.slot.IsIgnoring()
	})

	old := p.goLive(t, "two")
	p.directory.mu.Lock()
	p.directory.channels["new"] = p.directory.channels["key-two"]
	delete(p.directory.channels, "key-two")
	p.directory.mu.Unlock()
	p.End("two")
	old.waitUntilClosed(t)
	if p.isLive("two") {
		t.Error("the stream with the old key goes on")
	}
	p.broadcast("key-two").waitUntilClosed(t)
	p.broadcast("new")
	eventually(t, "live with the new key", func() bool { return p.isLive("two") })
}

// A creator whose connection comes and goes has one transcoder at most.
func TestFlappingCreatorLeavesNothingBehind(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	if err := p.settings.SetReconnectWait(1); err != nil {
		t.Fatal(err)
	}
	goroutines := runtime.NumGoroutine()

	for i := range 8 {
		before, _ := transcoders(t)
		s := p.broadcast("key-one")
		if i%2 == 0 {
			eventually(t, "a transcoder is started", func() bool { started, _ := transcoders(t); return started > before })
		} else {
			time.Sleep(time.Duration(i) * 10 * time.Millisecond)
		}
		if s.conn != nil {
			_ = s.conn.Close()
		}
		if _, running := transcoders(t); running > 1 {
			t.Fatalf("%d transcoders are running", running)
		}
		s.waitUntilClosed(t)
	}
	p.expectNothingLeft(t)
	eventually(t, "every goroutine has ended", func() bool { return runtime.NumGoroutine() <= goroutines })
}

func TestWatch(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	if p.Watch(request, "one", "ben") != 0 || p.Watch(request, "no such channel", "") != 0 {
		t.Error("a channel that isn't live has viewers")
	}
	if len(p.activity.watched) != 0 {
		t.Error("watching nothing was reported")
	}

	p.goLive(t, "one")
	p.Watch(request, "one", "ben")
	p.Watch(request, "one", "")
	if got := p.Watch(request, "one", "ada"); got != 3 {
		t.Errorf("%d viewers, want two accounts and a guest", got)
	}
	if got := p.activity.watched; len(got) != 1 || got[0] != "ben" {
		t.Errorf("reported %v, want only the account that isn't the creator's", got)
	}
	if live, _ := p.LiveChannel("one"); live.Viewers != 3 || live.PeakViewers != 3 {
		t.Errorf("%+v", live)
	}
}

func TestEveryMinuteOfABroadcast(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	p.goLive(t, "one")
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	p.Watch(request, "one", "ben")
	p.Watch(request, "one", "")

	p.mu.Lock()
	c := p.open["one"]
	current := c.broadcast
	p.mu.Unlock()
	c.whileOn(current, func() { c.sample(current) })
	p.directory.change("key-one", func(c *models.Channel) {
		c.Title = "Another title"
		c.Category = &models.Category{ID: "music"}
	})
	c.tick(current)

	since, err := p.repository.Since("one", current.startedAt.Add(-time.Minute))
	if err != nil || len(since) != 1 {
		t.Fatal(since, err)
	}
	got := since[0]
	if got.Title != "Another title" || got.Category == nil || got.Category.Name != "Music" || got.PeakViewers != 2 || got.AverageViewers != 2 || got.EndedAt != nil {
		t.Errorf("stored %+v", got)
	}
	if len(p.activity.streamed) != 1 || p.activity.streamed[0] != "ada" {
		t.Errorf("reported %v", p.activity.streamed)
	}

	// Somebody suspended the account and nobody ended the stream.
	p.directory.change("key-one", func(c *models.Channel) { c.Suspended = true })
	c.tick(current)
	if p.isLive("one") {
		t.Error("a suspended channel is live")
	}
	c.tick(current)
	if len(p.activity.streamed) != 1 {
		t.Error("the time after the end was reported")
	}
	p.expectNothingLeft(t)
}

func TestStartCleansUpAfterACrash(t *testing.T) {
	p := newPlatform(t)
	for _, name := range []string{"one.a/hls/0/stream.m3u8", "one.a/tmp/thumbnail.jpg", "one.b/hls/stream.m3u8", "gone.c/hls/stream.m3u8"} {
		file := filepath.Join("data", "channels", name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, nil, 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	startedAt := time.Now().Add(-time.Hour)
	if err := p.repository.Start(models.Broadcast{ID: "open", ChannelID: "one", StartedAt: startedAt}); err != nil {
		t.Fatal(err)
	}
	last := startedAt.Add(200 * time.Second)
	for range 5 {
		if err := p.repository.AddSample("open", last, 1, 1); err != nil {
			t.Fatal(err)
		}
	}

	p.start(t)
	p.expectNothingLeft(t)
	ended, err := p.repository.Ended("one", 1)
	if err != nil || len(ended) != 1 {
		t.Fatal(ended, err)
	}
	if !ended[0].EndedAt.Equal(last) {
		t.Errorf("ended at %s, want %s", ended[0].EndedAt, last)
	}
}

func TestStopEndsEveryChannel(t *testing.T) {
	p := newPlatform(t)
	p.start(t)
	p.goLive(t, "one")
	lost := p.goLive(t, "two")
	_ = lost.conn.Close()
	eventually(t, "waiting for the creator", func() bool { return p.isReconnecting("two") })

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	p.Stop(ctx)
	if ctx.Err() != nil {
		t.Error("the end took too long")
	}
	if len(p.Live()) != 0 {
		t.Error("a channel is still live")
	}
	if _, running := transcoders(t); running != 0 {
		t.Errorf("%d transcoders are still running", running)
	}
	if left, _ := filepath.Glob("data/channels/*"); len(left) != 0 {
		t.Errorf("folders are left: %v", left)
	}
	if open, err := p.repository.EndAll(); err != nil || open != 0 {
		t.Errorf("%d broadcasts have no end, %v", open, err)
	}
	p.broadcast("key-one").waitUntilClosed(t)
	if len(p.Live()) != 0 {
		t.Error("a channel went live after Stop")
	}
}
