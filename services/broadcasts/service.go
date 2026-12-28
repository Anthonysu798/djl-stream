// Package broadcasts puts channels on the air. Each live channel has a stream
// service, a transcoder and a folder of its own, and nothing runs for the
// others.
package broadcasts

import (
	"context"
	"errors"
	"net/http"
	"os"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/broadcastrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/stream"
	"github.com/Anthonysu798/djl-stream/services/transcoder"
)

// ThumbnailFile is the picture of a live channel, within its PicturesDirectory.
const ThumbnailFile = transcoder.ThumbnailFile

const (
	// closeAfter is how long the video of a stream that has ended is kept, so
	// that players get to its end.
	closeAfter = time.Minute

	// closeLimit is how long cleaning up after a stream may take, with files in
	// an object storage.
	closeLimit = 30 * time.Second

	// endLimit is how long End waits.
	endLimit = 10 * time.Second

	// refusalMemory is how long a refused stream is worth mentioning when nobody
	// tries again.
	refusalMemory = 10 * time.Minute

	// sampleInterval is how often the viewers of a broadcast are stored. After a
	// crash its length is wrong by this much at most.
	sampleInterval = 15 * time.Second
)

// Refusal is why a creator could not go live.
type Refusal string

// The refusals. The web interface explains them.
const (
	RefusedServerFull      Refusal = "server_full"
	RefusedSuspended       Refusal = "suspended"
	RefusedEmailUnverified Refusal = "email_unverified"
	RefusedAlreadyLive     Refusal = "already_live"
	// RefusedNoVideo is for software that sends no H.264 video.
	RefusedNoVideo Refusal = "no_video"
	// RefusedBlocked is for somebody whom the operator keeps out.
	RefusedBlocked Refusal = "blocked"
)

// Deps are what the service needs.
type Deps struct {
	Repository       *broadcastrepository.Repository
	Channels         models.ChannelDirectory
	Activity         models.Activity
	ConfigRepository configrepository.ConfigRepository
	Config           *config.Config
	// Gate knows whom the operator keeps out. Without one that is nobody.
	Gate models.Gate
}

// Service runs the live channels.
type Service struct {
	repository       *broadcastrepository.Repository
	channels         models.ChannelDirectory
	activity         models.Activity
	configRepository configrepository.ConfigRepository
	cfg              *config.Config
	gate             models.Gate
	closeAfter       time.Duration
	pictures         pictureMaker

	// cleanUps are the streams that are being closed.
	cleanUps sync.WaitGroup

	// mu guards the fields below and those of every channel. It is never held
	// for long.
	mu sync.Mutex

	// running is false until an earlier run was cleaned up after, and once the
	// server stops. stopped tells the two apart.
	running, stopped bool

	// open has the channels that are live or were just now, by id.
	open map[string]*channel

	// refusals has the latest one of a channel, by id.
	refusals map[string]rememberedRefusal
}

type rememberedRefusal struct {
	reason Refusal
	at     time.Time
}

var (
	_ models.LiveChannels = (*Service)(nil)
	_ rtmp.Channels       = (*Service)(nil)
)

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{
		repository:       deps.Repository,
		channels:         deps.Channels,
		activity:         deps.Activity,
		configRepository: deps.ConfigRepository,
		cfg:              deps.Config,
		gate:             deps.Gate,
		closeAfter:       closeAfter,
		pictures:         newPictureMaker(),
		open:             make(map[string]*channel),
		refusals:         make(map[string]rememberedRefusal),
	}
}

// Start cleans up after an earlier run that was not stopped, and lets channels
// go live from then on.
func (s *Service) Start(ctx context.Context) error {
	ended, err := s.repository.EndAll()
	if err != nil {
		return err
	}
	if ended > 0 {
		log.Infof("Ended %d broadcasts of channels that were live when the server stopped.", ended)
	}

	leftovers, err := os.ReadDir(s.cfg.ChannelsDirectory)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	cleanUp := func() {
		s.removeLeftovers(ctx, leftovers)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.running = !s.stopped
	}
	if len(leftovers) > 0 && s.configRepository.GetS3Config().Enabled {
		// The object storage can be slow, and the rest of the server doesn't
		// need this.
		go cleanUp()
		return nil
	}
	cleanUp()
	return nil
}

func (s *Service) removeLeftovers(ctx context.Context, leftovers []os.DirEntry) {
	ctx, cancel := context.WithTimeout(ctx, closeLimit)
	defer cancel()
	for _, leftover := range leftovers {
		if err := stream.RemoveLeftover(ctx, s.cfg, s.configRepository, leftover.Name()); err != nil {
			log.Warnln("unable to clean up after a channel that was live when the server stopped:", err)
		}
	}
}

// Stop takes every channel off the air. It returns when that is done or when ctx
// ends.
func (s *Service) Stop(ctx context.Context) {
	s.mu.Lock()
	s.running, s.stopped = false, true
	var stopping sync.WaitGroup
	for _, c := range s.open {
		stopping.Go(func() { c.stop(ctx) })
	}
	s.mu.Unlock()

	done := make(chan struct{})
	go func() {
		stopping.Wait()
		s.cleanUps.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		log.Warnln("The channels took too long to end.")
	}
}

// Admit implements rtmp.Channels. Whether there is a place for the channel is
// only decided once its video comes in, see takePlace.
func (s *Service) Admit(streamKey, address string) (*rtmp.Slot, func(), error) {
	owner, err := s.channels.ChannelByStreamKey(streamKey)
	switch {
	case errors.Is(err, models.ErrChannelNotFound):
		return nil, nil, rtmp.ErrUnknownStreamKey
	case err != nil:
		log.Errorln("unable to look up a stream key:", err)
		return nil, nil, err
	case owner.Suspended:
		return nil, nil, s.refuse(owner.ID, RefusedSuspended)
	case !owner.EmailVerified:
		return nil, nil, s.refuse(owner.ID, RefusedEmailUnverified)
	}
	if s.gate != nil {
		allowed, err := s.gate.MayGoLive(owner.AccountID, address)
		if err != nil {
			log.Errorln("unable to look up whom the operator keeps out:", err)
			return nil, nil, err
		}
		if !allowed {
			return nil, nil, s.refuse(owner.ID, RefusedBlocked)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return nil, nil, errNotRunning
	}

	c := s.open[owner.ID]
	if c == nil {
		c = newChannel(s, owner)
	}
	if c.slot.IsHeld(streamKey) {
		// The creator ended this stream, and what still comes in is ignored.
		return c.slot, func() {}, nil
	}
	s.open[owner.ID] = c
	c.connections++
	return c.slot, func() { s.leave(c) }, nil
}

// takePlace lets a channel go live whose video has started to come in, unless
// as many are live as the operator allows. release has to be called once it is
// live, or can't be.
func (s *Service) takePlace(c *channel) (release func(), err error) {
	limit := s.configRepository.GetPlatformSettings().MaxLiveChannels
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return nil, errNotRunning
	}
	if c.connections == 0 {
		// Its hold ended in the moment it connected. It is let in next time.
		return nil, errors.New("the connection was not let in")
	}
	if !c.takesPlace() && s.placesTaken() >= limit {
		s.rememberLocked(c.id, RefusedServerFull)
		return nil, refusedError(RefusedServerFull)
	}
	c.goingLive++
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		c.goingLive--
	}, nil
}

func (s *Service) leave(c *channel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.connections--
	s.settle(c)
}

// placesTaken counts the channels that are live or about to be. It needs mu,
// like settle.
func (s *Service) placesTaken() int {
	taken := 0
	for _, c := range s.open {
		if c.takesPlace() {
			taken++
		}
	}
	return taken
}

// settle is called when something of a channel has ended. It lets go of the
// channel, or has another look later when there still is something to clean up.
func (s *Service) settle(c *channel) {
	if c.isInUse() || !s.running {
		return
	}
	if c.closing != nil {
		c.closing.Stop()
	}
	if c.stream == nil && c.slot.IsIdle() {
		delete(s.open, c.id)
		return
	}
	c.closing = time.AfterFunc(s.closeAfter, c.close)
}

var errNotRunning = errors.New("channels can't go live at the moment")

// refusedError is an error that the creator is told about.
type refusedError Refusal

func (e refusedError) Error() string { return "the channel can't go live: " + string(e) }

func (s *Service) refuse(channelID string, reason Refusal) error {
	s.remember(channelID, reason)
	return refusedError(reason)
}

func (s *Service) remember(channelID string, reason Refusal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rememberLocked(channelID, reason)
}

func (s *Service) rememberLocked(channelID string, reason Refusal) {
	for id, refusal := range s.refusals {
		if time.Since(refusal.at) >= refusalMemory {
			delete(s.refusals, id)
		}
	}
	s.refusals[channelID] = rememberedRefusal{reason: reason, at: time.Now()}
}

// Live implements models.LiveChannels.
func (s *Service) Live() []models.LiveChannel {
	s.mu.Lock()
	defer s.mu.Unlock()
	live := make([]models.LiveChannel, 0, len(s.open))
	for _, c := range s.open {
		if c.broadcast != nil {
			live = append(live, c.describe())
		}
	}
	return live
}

// LiveChannel implements models.LiveChannels.
func (s *Service) LiveChannel(channelID string) (models.LiveChannel, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.open[channelID]
	if c == nil || c.broadcast == nil {
		return models.LiveChannel{}, false
	}
	return c.describe(), true
}

// describe needs the mu of the service, and a broadcast.
func (c *channel) describe() models.LiveChannel {
	viewers, peak := c.broadcast.audience.viewers(time.Now())
	return models.LiveChannel{
		ChannelID:    c.id,
		BroadcastID:  c.broadcast.id,
		StartedAt:    c.broadcast.startedAt,
		Viewers:      viewers,
		PeakViewers:  peak,
		Reconnecting: c.stream != nil && c.stream.Reconnecting(),
		HasThumbnail: c.broadcast.hasThumbnail,
	}
}

// End implements models.LiveChannels. The software of the creator can't bring
// the stream back by reconnecting on its own, only by starting it again. When
// its stream key is not valid anymore, or the channel is suspended, it is
// disconnected. So the key has to be changed first.
func (s *Service) End(channelID string) bool {
	s.mu.Lock()
	c := s.open[channelID]
	var current *stream.Service
	if c != nil {
		current = c.stream
	}
	s.mu.Unlock()
	if c == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), endLimit)
	defer cancel()
	wasLive := current != nil && !errors.Is(current.End(ctx), stream.ErrNotLive)
	if !wasLive {
		// It may be connected and not have sent any video yet.
		wasLive = c.slot.Disconnect()
	}
	for _, streamKey := range c.slot.HeldKeys() {
		if owner, err := s.channels.ChannelByStreamKey(streamKey); errors.Is(err, models.ErrChannelNotFound) || (err == nil && owner.Suspended) {
			c.slot.ReleaseKey(streamKey)
		}
	}
	return wasLive
}

// Watch counts a viewer until a minute after the latest call, and returns how
// many there are. accountID is empty for a guest.
func (s *Service) Watch(r *http.Request, channelID, accountID string) int {
	s.mu.Lock()
	c := s.open[channelID]
	var current *broadcast
	if c != nil {
		current = c.broadcast
	}
	s.mu.Unlock()
	if current == nil {
		return 0
	}

	viewers := current.audience.watch(r, accountID, time.Now())
	if accountID != "" && accountID != c.accountID {
		s.activity.Watched(accountID)
	}
	return viewers
}

// Status is how the stream of a creator is doing.
type Status struct {
	// Live is nil while there is nothing to watch.
	Live *models.LiveChannel
	// Video describes what comes in. It is nil while that isn't known.
	Video *models.InboundStreamDetails
	// Refused is why the latest attempt to go live failed. It is empty when it
	// didn't, or when that is long ago.
	Refused Refusal
}

// Status returns how the stream of a channel is doing.
func (s *Service) Status(channelID string) Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	var status Status
	if refusal, ok := s.refusals[channelID]; ok && time.Since(refusal.at) < refusalMemory {
		status.Refused = refusal.reason
	}
	c := s.open[channelID]
	if c == nil {
		return status
	}
	if c.broadcast != nil {
		live := c.describe()
		status.Live = &live
	}
	if c.stream != nil {
		if broadcaster := c.stream.GetBroadcaster(); broadcaster != nil {
			status.Video = &broadcaster.StreamDetails
		}
	}
	return status
}

// VideoDirectory returns the folder with the video of a channel that is live, or
// was until a moment ago.
func (s *Service) VideoDirectory(channelID string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.open[channelID]
	if c == nil || c.stream == nil {
		return "", false
	}
	return c.stream.HLSDirectory(), true
}

// PicturesDirectory returns the folder with the thumbnail of a live channel. In
// the first moments there is none.
func (s *Service) PicturesDirectory(channelID string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.open[channelID]
	if c == nil || c.stream == nil || c.broadcast == nil {
		return "", false
	}
	return c.stream.PicturesDirectory(), true
}
