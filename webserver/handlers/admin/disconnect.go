package admin

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/stream"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// endStreamLimit is how long a request to end the stream waits for the end.
const endStreamLimit = 15 * time.Second

// DisconnectInboundConnection will force-disconnect an inbound stream.
func (a *Admin) DisconnectInboundConnection(w http.ResponseWriter, r *http.Request) {
	if !a.stream.GetStatus().Online {
		webutils.WriteSimpleResponse(w, false, "no inbound stream connected")
		return
	}

	a.stream.Disconnect()
	webutils.WriteSimpleResponse(w, true, "inbound stream disconnected")
}

// EndStream takes the stream offline and keeps the broadcasting software from
// bringing it back by itself.
func (a *Admin) EndStream(w http.ResponseWriter, r *http.Request) {
	// The end is not abandoned when the browser goes away in the meantime.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), endStreamLimit)
	defer cancel()

	err := a.stream.End(ctx)
	switch {
	case errors.Is(err, stream.ErrNotLive):
		webutils.WriteSimpleResponse(w, false, "there is no stream to end")
	case err != nil:
		webutils.WriteSimpleResponse(w, false, "the stream is ending, but it takes longer than expected")
	default:
		webutils.WriteSimpleResponse(w, true, "the stream has ended")
	}
}

// ExternalEndStream is EndStream for an integration.
func (a *Admin) ExternalEndStream(_ models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	a.EndStream(w, r)
}

// AllowStream lets a stream that EndStream took offline come back.
func (a *Admin) AllowStream(w http.ResponseWriter, _ *http.Request) {
	a.stream.AllowAgain()
	webutils.WriteSimpleResponse(w, true, "the next broadcast goes live")
}
