package broadcasts

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/teris-io/shortid"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/rtmp"
	"github.com/Anthonysu798/djl-stream/services/stream"
	"github.com/Anthonysu798/djl-stream/utils"
)

// channel is a channel that somebody streams on, or did until a moment ago. It
// goes through these steps:
//
//   - The software of the creator connects.
//   - Video comes in. That takes one of the places for live channels, and the
//     stream is opened: a folder, a listener for the transcoder and the
//     transcoder itself.
//   - There is video to watch. From here on the channel is listed as live, and
//     there is a broadcast in the database.
//   - The stream ends. The place is free again.
//   - Nobody has come back for a while. The stream is closed, and everything of
//     it is gone.
type channel struct {
	service *Service
	id      string
	// accountID and handle are those of the creator.
	accountID string
	handle    string

	// slot is where the software of the creator connects.
	slot *rtmp.Slot

	// openMu lets one connection at a time open the stream. An old one can still
	// be about to, when another takes over from it.
	openMu sync.Mutex

	// broadcastMu keeps what happens to the broadcast in the database in order.
	broadcastMu sync.Mutex

	// The fields below are under the mu of the service.

	// stream is nil while it is closed.
	stream *stream.Service
	// connections is how many were let in and are not off the air yet, and
	// goingLive how many of them have video and are about to be on the air.
	connections, goingLive int
	// onAir is true from the start of a stream to its end.
	onAir bool
	// address is where the software connected from that went on the air last.
	address string
	// broadcast is what people can watch. It is nil until there is video.
	broadcast *broadcast
	// closing closes the stream some time after its end.
	closing *time.Timer
}

// broadcast is one time that a channel is live.
type broadcast struct {
	id        string
	startedAt time.Time
	audience  *audience

	// title and category are what the database has. Under broadcastMu, like
	// sampled, which tells whether the viewers were counted for the average.
	title    string
	category *models.Category
	sampled  bool

	// hasThumbnail is under the mu of the service.
	hasThumbnail bool

	// stopWork ends everything that is done over and over for the broadcast.
	stopWork func()
}

var _ stream.Announcements = (*channel)(nil)

func newChannel(service *Service, owner *models.Channel) *channel {
	c := &channel{service: service, id: owner.ID, accountID: owner.AccountID, handle: owner.Handle}
	c.slot = rtmp.NewSlot(rtmp.SlotDeps{
		Name:          owner.Handle,
		OnConnect:     c.connect,
		OnBroadcaster: c.describeVideo,
		OnRefused:     c.rememberRefusal,
	})
	return c
}

// rememberRefusal keeps a reason that the creator can do something about. Those
// of the service itself are remembered where they arise.
func (c *channel) rememberRefusal(reason error) {
	switch {
	case errors.Is(reason, rtmp.ErrAlreadyLive):
		c.rememberAlreadyLive()
	case errors.Is(reason, rtmp.ErrNoVideo):
		c.service.remember(c.id, RefusedNoVideo)
	}
}

// rememberAlreadyLive leaves out software that got in the way of other software
// before that was live.
func (c *channel) rememberAlreadyLive() {
	s := c.service
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.onAir {
		s.rememberLocked(c.id, RefusedAlreadyLive)
	}
}

// takesPlace reports whether the channel counts for the limit. It needs the mu
// of the service, like isInUse.
func (c *channel) takesPlace() bool {
	return c.onAir || c.goingLive > 0
}

// isInUse reports whether the stream is still needed, or could be in a moment.
func (c *channel) isInUse() bool {
	return c.onAir || c.connections > 0
}

// connect puts software on the air once its video comes in.
func (c *channel) connect(inbound *rtmp.Broadcast) error {
	release, err := c.service.takePlace(c)
	if err != nil {
		return err
	}
	defer release()

	opened, err := c.open()
	if err == nil {
		c.cameFrom(inbound.Address)
		err = opened.Connect(inbound)
	}
	if err != nil {
		log.Warnf("The channel %s could not go live: %s", c.handle, err)
	}
	return err
}

// cameFrom remembers where the software is, and stores it when a broadcast goes on
// from another place.
func (c *channel) cameFrom(address string) {
	s := c.service
	s.mu.Lock()
	hasMoved := address != c.address
	c.address = address
	current := c.broadcast
	s.mu.Unlock()
	if current == nil || !hasMoved {
		return
	}
	c.whileOn(current, func() {
		if err := s.repository.AddAddress(current.id, address); err != nil {
			log.Errorln("unable to store the address of a broadcast:", err)
		}
	})
}

// open returns the stream of the channel, which may have to be set up first. It
// gets a new folder, because the one of an earlier stream may still be in the
// middle of being cleaned up. Nobody sees that in the address of the video.
func (c *channel) open() (*stream.Service, error) {
	c.openMu.Lock()
	defer c.openMu.Unlock()

	s := c.service
	s.mu.Lock()
	current := c.stream
	s.mu.Unlock()
	if current != nil {
		return current, nil
	}

	opened := stream.NewChannel(stream.ChannelDeps{
		ChannelID:        c.id,
		Folder:           c.id + "." + shortid.MustGenerate(),
		Slot:             c.slot,
		Announcements:    c,
		ConfigRepository: s.configRepository,
		Config:           s.cfg,
	})
	if err := opened.Open(); err != nil {
		closeStream(opened)
		return nil, err
	}
	s.mu.Lock()
	if s.running {
		c.stream = opened
		s.mu.Unlock()
		return opened, nil
	}
	s.mu.Unlock()
	closeStream(opened)
	return nil, errNotRunning
}

// close takes the stream down, unless the creator is back. That can take a
// while, and a creator who comes back meanwhile gets another stream.
func (c *channel) close() {
	s := c.service
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.isInUse() || !s.running {
		return
	}
	if opened := c.stream; opened != nil {
		c.stream = nil
		s.cleanUps.Go(func() { closeStream(opened) })
	}
	s.settle(c)
}

func closeStream(opened *stream.Service) {
	ctx, cancel := context.WithTimeout(context.Background(), closeLimit)
	defer cancel()
	opened.Close(ctx)
}

// stop ends everything at once, because the server is shutting down.
func (c *channel) stop(ctx context.Context) {
	c.slot.Stop()

	s := c.service
	s.mu.Lock()
	opened := c.stream
	c.stream = nil
	if c.closing != nil {
		c.closing.Stop()
	}
	s.mu.Unlock()
	if opened != nil {
		opened.Close(ctx)
	}
}

// describeVideo passes on what the software says about its video.
func (c *channel) describeVideo(details models.Broadcaster) {
	c.service.mu.Lock()
	current := c.stream
	c.service.mu.Unlock()
	if current != nil {
		current.BroadcasterSet(details)
	}
}

// Started implements stream.Announcements.
func (c *channel) Started() {
	s := c.service
	s.mu.Lock()
	defer s.mu.Unlock()
	c.onAir = true
	delete(s.refusals, c.id)
	if c.stream != nil {
		// That of the broadcast before, when the creator is back soon after it.
		_ = os.Remove(filepath.Join(c.stream.PicturesDirectory(), ThumbnailFile))
	}
}

// Playable implements stream.Announcements.
func (c *channel) Playable() {
	c.broadcastMu.Lock()
	defer c.broadcastMu.Unlock()

	s := c.service
	started := &broadcast{id: shortid.MustGenerate(), startedAt: time.Now().UTC(), audience: newAudience()}
	if owner, err := s.channels.ChannelByID(c.id); err == nil {
		started.title, started.category = owner.Title, owner.Category
	}

	s.mu.Lock()
	// There is no stream anymore when the server is stopping.
	if !c.onAir || c.broadcast != nil || c.stream == nil {
		s.mu.Unlock()
		return
	}
	c.broadcast = started
	playing, address := c.stream, c.address
	s.mu.Unlock()

	log.Infof("The channel %s is live.", c.handle)
	if err := s.repository.Start(models.Broadcast{
		ID: started.id, ChannelID: c.id, Title: started.title, Category: started.category, StartedAt: started.startedAt,
		IPAddress: address,
	}); err != nil {
		log.Errorln("unable to store a broadcast:", err)
	}
	stopTicking := utils.RunEvery(time.Minute, func() { c.tick(started) })
	stopSampling := utils.RunEvery(sampleInterval, func() {
		c.whileOn(started, func() { c.sample(started) })
	})
	stopPictures := s.pictures.start(playing, func() { c.thumbnailMade(started) })
	started.stopWork = func() {
		stopTicking()
		stopSampling()
		stopPictures()
	}
}

func (c *channel) thumbnailMade(current *broadcast) {
	c.service.mu.Lock()
	defer c.service.mu.Unlock()
	current.hasThumbnail = true
}

// Ending implements stream.Announcements.
func (c *channel) Ending() {}

// Ended implements stream.Announcements.
func (c *channel) Ended() {}

// Offline implements stream.Announcements.
func (c *channel) Offline() {
	c.broadcastMu.Lock()
	defer c.broadcastMu.Unlock()

	s := c.service
	s.mu.Lock()
	ended := c.broadcast
	c.broadcast = nil
	c.onAir = false
	if s.refusals[c.id].reason == RefusedAlreadyLive {
		delete(s.refusals, c.id)
	}
	s.settle(c)
	s.mu.Unlock()
	if ended == nil {
		return
	}

	log.Infof("The channel %s is not live anymore.", c.handle)
	ended.stopWork()
	if owner, err := s.channels.ChannelByID(c.id); err == nil {
		c.updateDescription(ended, owner)
	}
	if !ended.sampled {
		c.sample(ended)
	}
	_, peak := ended.audience.viewers(time.Now())
	if err := s.repository.End(ended.id, c.id, time.Now(), peak); err != nil {
		log.Errorln("unable to store the end of a broadcast:", err)
	}
}

// tick is called for every minute of a broadcast.
func (c *channel) tick(current *broadcast) {
	s := c.service
	owner, err := s.channels.ChannelByID(c.id)
	if errors.Is(err, models.ErrChannelNotFound) || (err == nil && owner.Suspended) {
		s.End(c.id)
		return
	}
	if err != nil {
		log.Errorln("unable to look up a channel that is live:", err)
	}
	if !c.whileOn(current, func() { c.updateDescription(current, owner) }) {
		return
	}
	if live, ok := s.LiveChannel(c.id); ok && !live.Reconnecting {
		s.activity.Streamed(c.accountID)
	}
}

// whileOn calls do with broadcastMu held. It returns false instead when the
// broadcast is over.
func (c *channel) whileOn(current *broadcast, do func()) bool {
	c.broadcastMu.Lock()
	defer c.broadcastMu.Unlock()
	c.service.mu.Lock()
	isOver := c.broadcast != current
	c.service.mu.Unlock()
	if isOver {
		return false
	}
	do()
	return true
}

// updateDescription stores a title or category that has changed. owner is nil
// when it could not be looked up. It needs broadcastMu, like sample.
func (c *channel) updateDescription(current *broadcast, owner *models.Channel) {
	if owner == nil {
		return
	}
	if current.title == owner.Title && idOf(current.category) == idOf(owner.Category) {
		return
	}
	if err := c.service.repository.Describe(current.id, owner.Title, owner.Category); err != nil {
		log.Errorln("unable to store the title of a broadcast:", err)
		return
	}
	current.title, current.category = owner.Title, owner.Category
}

func (c *channel) sample(current *broadcast) {
	current.sampled = true
	now := time.Now()
	viewers, peak := current.audience.viewers(now)
	if err := c.service.repository.AddSample(current.id, now, viewers, peak); err != nil {
		log.Errorln("unable to store the viewers of a broadcast:", err)
	}
}

func idOf(category *models.Category) string {
	if category == nil {
		return ""
	}
	return category.ID
}
