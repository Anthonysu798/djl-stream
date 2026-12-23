package apmodels

import (
	"net/url"
	"strings"

	"code.superseriousbusiness.org/activity/streams"
	"code.superseriousbusiness.org/activity/streams/vocab"
)

// HashtagLink is where a hashtag leads when it is opened outside of a fediverse
// app, which shows its own page for the tag: the server that used it.
func HashtagLink(serverURL string, name string) string {
	return strings.TrimSuffix(serverURL, "/") + "/#" + url.PathEscape(name)
}

// MakeHashtag will create and return a mastodon toot hashtag object with the provided name.
func MakeHashtag(serverURL string, name string) vocab.TootHashtag {
	u, _ := url.Parse(HashtagLink(serverURL, name))

	hashtag := streams.NewTootHashtag()
	hashtagName := streams.NewActivityStreamsNameProperty()
	hashtagName.AppendXMLSchemaString("#" + name)
	hashtag.SetActivityStreamsName(hashtagName)

	hashtagHref := streams.NewActivityStreamsHrefProperty()
	hashtagHref.Set(u)
	hashtag.SetActivityStreamsHref(hashtagHref)

	return hashtag
}
