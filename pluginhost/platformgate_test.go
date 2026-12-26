package pluginhost

import (
	"net/http/httptest"
	"testing"
)

func TestPrivateStreamLeavesThePlatformOpen(t *testing.T) {
	open := []string{
		"/", "/browse", "/browse/", "/category/music/", "/search/?q=x", "/signin/", "/signup", "/settings/security/",
		"/dashboard/", "/help/going-live/", "/legal/terms/", "/sitemap.xml",
		"/somebody", "/Some_body9/", "/media/avatars/a.webp", "/media/channels/abc/thumbnail.jpg",
		"/hls/channels/abc/stream.m3u8", "/hls/channels/abc/0/stream-1.ts", "/ws?channel=abc&accessToken=x",
		"/api/platform", "/api/account/session", "/api/channels", "/api/channels/", "/api/channels/somebody",
		"/api/channels/somebody/chat", "/api/channels/mainly", "/api/categories", "/api/search?q=x", "/api/creator/status",
		"/api/emoji", "/img/emoji/a.png",
		"/embed/video/?channel=somebody", "/embed/chat/readonly?channel=somebody",
	}
	for _, address := range open {
		if !exemptPlatform(httptest.NewRequest("GET", address, nil), "", AuthGateSettings{}) {
			t.Errorf("%s is closed", address)
		}
	}

	closed := []string{
		"/main", "/main/", "/Main", "/MAIN/", "/index.html", "/embed/video/", "/embed/chat/readonly/",
		"/hls/stream.m3u8", "/hls/0/stream.m3u8", "/hls/channels", "/hls/channels/", "/hls/channels/../stream.m3u8",
		"/hls//stream.m3u8", "/ws", "/ws?channel=", "/ws?channel=&channel=abc", "/ws/x?channel=abc",
		"/api/status", "/api/config", "/api/chat", "/api/chat/register", "/api/followers", "/api/yp", "/api",
		"/api/channels/main", "/api/channels/main/", "/api/channels/MAIN/chat", "/api/channels/%6dain", "/api/channels/x/../main",
		"/api/channels//main", "/api/platform/../status", "/api/platforms",
		"/thumbnail.jpg", "/preview.gif", "/plugins/x/", "/customjavascript", "/federation/user/x/outbox",
		"/channel/", "/404", "/ab", "/a.b.c",
	}
	for _, address := range closed {
		if exemptPlatform(httptest.NewRequest("GET", address, nil), "", AuthGateSettings{}) {
			t.Errorf("%s is open", address)
		}
	}
}
