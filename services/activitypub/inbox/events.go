package inbox

import (
	"context"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/dispatcher"
)

func (s *Service) publishFediverseEvent(ctx context.Context, eventType models.EventType, payload any) {
	if s.events == nil {
		return
	}

	s.events.Publish(ctx, dispatcher.Event{Type: eventType, Payload: payload})
}
