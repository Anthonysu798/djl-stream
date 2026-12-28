package channels

import (
	"math"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/channelrepository"
)

// Export is everything about a channel and its owner that is stored here, for the
// copy that people can get of their own data.
type Export struct {
	channelrepository.Export
	Moderators []channelrepository.Person
	Bans       []channelrepository.Person
}

// Export only answers the owner, so it has no check of who asks.
func (s *Service) Export(channel *models.Channel) (Export, error) {
	elsewhere, err := s.repository.Export(channel.AccountID)
	if err != nil {
		return Export{}, err
	}
	moderators, err := s.repository.Moderators(channel.ID)
	if err != nil {
		return Export{}, err
	}
	bans, _, err := s.repository.Bans(channel.ID, time.Now(), 0, math.MaxInt32)
	return Export{Export: elsewhere, Moderators: moderators, Bans: bans}, err
}
