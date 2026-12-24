package chat

import (
	"encoding/json"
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
	return filter.Blocks(visibleText(events.RenderAndSanitize(event.Body)))
}

// visibleText returns what people read in a rendered message, so that markup
// inside a word doesn't hide it. The targets of links and names of emoji count.
func visibleText(rendered string) string {
	var text strings.Builder
	tokenizer := html.NewTokenizer(strings.NewReader(rendered))
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return text.String()
		case html.TextToken:
			text.Write(tokenizer.Text())
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			token := tokenizer.Token()
			switch token.Data {
			case "strong", "em", "code":
				continue
			}
			text.WriteByte(' ')
			for _, attribute := range token.Attr {
				if attribute.Key == "href" || attribute.Key == "alt" {
					text.WriteString(attribute.Val + " ")
				}
			}
		}
	}
}
