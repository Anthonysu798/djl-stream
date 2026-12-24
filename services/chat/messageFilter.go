package chat

import (
	"encoding/json"
	"net/url"
	"strings"

	goaway "github.com/TwiN/go-away"
	"golang.org/x/net/html"

	"github.com/Anthonysu798/djl-stream/services/chat/events"
)

// ChatMessageFilter is a allow/deny chat message filter.
type ChatMessageFilter struct{}

// NewMessageFilter will return an instance of the chat message filter.
func NewMessageFilter() *ChatMessageFilter {
	return &ChatMessageFilter{}
}

// Allow will test if this message should be allowed to be sent.
func (*ChatMessageFilter) Allow(message string) bool {
	return !goaway.IsProfane(message)
}

// usesBlockedWord reports whether an inbound message has a word that the
// streamer has blocked for visitors.
func (c *Client) usesBlockedWord(data []byte) bool {
	filter := c.server.blockedWords.Load()
	if filter.Empty() || c.User.IsModerator() {
		return false
	}

	// Whatever has a body is checked. The type is left to the server's loop,
	// because the two could read a crafted message differently.
	var event events.UserMessageEvent
	if err := json.Unmarshal(data, &event); err != nil || event.Body == "" {
		return false
	}
	text, addresses := readableText(events.RenderAndSanitize(event.Body))
	return filter.Blocks(text) || filter.Blocks(addresses)
}

// UsesBlockedWord reports whether text that a visitor chose, such as a name,
// has a word that the streamer has blocked.
func (s *Service) UsesBlockedWord(text string) bool {
	return s != nil && s.blockedWords.Load().Blocks(text)
}

// readableText returns what people read in a rendered message, so that markup
// inside a word doesn't hide it. The addresses of links and the names of
// pictures come separately, because they are not part of the words around them.
func readableText(rendered string) (text, addresses string) {
	var visible, hidden strings.Builder
	tokenizer := html.NewTokenizer(strings.NewReader(rendered))
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return visible.String(), hidden.String()
		case html.TextToken:
			visible.Write(tokenizer.Text())
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			token := tokenizer.Token()
			switch token.Data {
			case "p", "pre", "br":
				// These start a line. Everything else that a message can have
				// leaves the letters around it next to each other.
				visible.WriteByte(' ')
			}
			for _, attribute := range token.Attr {
				switch attribute.Key {
				case "href":
					address, err := url.PathUnescape(attribute.Val)
					if err != nil {
						address = attribute.Val
					}
					hidden.WriteString(address + "\n")
				case "alt":
					hidden.WriteString(attribute.Val + "\n")
				}
			}
		}
	}
}
