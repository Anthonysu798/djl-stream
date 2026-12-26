package pluginhost

import (
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
)

// The password of a private stream is about the server's own stream. The people
// who have a channel here did not ask for it, so their channels and the rest of
// the platform stay open. As everywhere in the gate, what is not listed here is
// closed.

// channelsPath has the channels in the API and in the video.
const channelsPath = "channels"

// platformPages are the pages of the platform, with what is below them.
var platformPages = []string{
	"browse", "category", "dashboard", "following", "forgot", "help", "legal",
	"level", "reset", "search", "settings", "signin", "signup", "verify",
}

// platformAPIs are the parts of the API that are about the platform, with what
// is below them. The channels are not among them: one of those is private.
var platformAPIs = []string{
	"account", "categories", channelsPath, "creator", "emoji", "platform", "search",
}

var channelPage = regexp.MustCompile(`^[A-Za-z0-9_]{3,25}$`)

func exemptPlatform(r *http.Request, _ string, _ AuthGateSettings) bool {
	address := r.URL.Path
	// Nobody gets past a rule with an address that means something else once it
	// is tidied up.
	if tidy := path.Clean(address); tidy != address && tidy+"/" != address {
		return false
	}
	parts := strings.Split(strings.Trim(address, "/"), "/")

	switch parts[0] {
	case "", "sitemap.xml":
		return len(parts) == 1
	case "media":
		return true
	case "hls":
		return len(parts) > 2 && parts[1] == channelsPath
	case "ws":
		// Without a channel it is the chat of the server's own stream.
		return len(parts) == 1 && r.URL.Query().Get("channel") != models.MainChannelID
	case "embed":
		return isChannelEmbed(address, r.URL.Query().Get("channel"))
	case "api":
		return isPlatformAPI(parts[1:])
	}
	if strings.HasPrefix(address, config.EmojiDir) || slices.Contains(platformPages, parts[0]) {
		return true
	}
	return len(parts) == 1 && isChannelHandle(parts[0])
}

// isChannelHandle reports whether a name can be that of somebody's channel. The
// handle of the server's own channel is reserved.
func isChannelHandle(name string) bool {
	return channelPage.MatchString(name) && !models.IsReservedHandle(name)
}

// isChannelEmbed reports whether an embed shows somebody's channel. Without one
// it shows the server's own stream.
func isChannelEmbed(address, channel string) bool {
	page := strings.TrimSuffix(address, "/")
	return (page == "/embed/video" || page == "/embed/chat/readonly") && isChannelHandle(channel)
}

func isPlatformAPI(parts []string) bool {
	if len(parts) == 0 || !slices.Contains(platformAPIs, parts[0]) {
		return false
	}
	isMain := parts[0] == channelsPath && len(parts) > 1 && strings.EqualFold(parts[1], models.MainChannelHandle)
	return !isMain
}
