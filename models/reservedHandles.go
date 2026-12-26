package models

import "strings"

// reservedHandles can't be usernames, because the address of a channel is the
// username and these are addresses of something else, or would look official.
var reservedHandles = handleSet(`
	404 about abuse account accounts admin admins administrator api app apps
		assets auth ban banned blog bot browse categories category channel
		channels chat clips contact copyright creator creators customjavascript
		dashboard debug dev developers directory discover djl djl-stream djl_stream
		djlstream download embed everyone explore favicon federation feed following
		followers forgot forum help hls home host img index jobs legal level levels
		live login logo logout main manifest me media mod moderation moderator
		moderators nodeinfo notifications null official operator owner password
		payments plugins press preview privacy private profile public register
		report reset robots root rules search security server settings shop signin
		signout signup sitemap staff static status store stream streams studio
		styles subscriptions support sw system team terms thumbnail trust undefined
		upgrade user username users verify video videos wallet watch web webhook
		webhooks well-known ws www _next`)

func handleSet(handles string) map[string]struct{} {
	set := map[string]struct{}{}
	for _, handle := range strings.Fields(handles) {
		set[handle] = struct{}{}
	}
	return set
}

// IsReservedHandle reports whether nobody can have this username.
func IsReservedHandle(handle string) bool {
	_, reserved := reservedHandles[strings.ToLower(handle)]
	return reserved
}
