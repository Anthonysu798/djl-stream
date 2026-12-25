package events

import (
	"bytes"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/teris-io/shortid"
	"github.com/yuin/goldmark"
	emoji "github.com/yuin/goldmark-emoji"
	emojiAst "github.com/yuin/goldmark-emoji/ast"
	emojiDef "github.com/yuin/goldmark-emoji/definition"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
	"mvdan.cc/xurls/v2"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// EventPayload is a generic key/value map for sending out to chat clients.
type EventPayload map[string]interface{}

// Shared JSON payload keys used when building outbound chat event payloads.
const (
	payloadKeyType      = "type"
	payloadKeyUser      = "user"
	payloadKeyTimestamp = "timestamp"
	payloadKeyBody      = "body"
)

// OutboundEvent represents an event that is sent out to all listeners of the chat server.
type OutboundEvent interface {
	GetBroadcastPayload() EventPayload
	GetMessageType() models.EventType
}

// Event is any kind of event.  A type is required to be specified.
type Event struct {
	Timestamp time.Time        `json:"timestamp"`
	Type      models.EventType `json:"type,omitempty"`
	ID        string           `json:"id"`
	// ChannelID is whose chat this happened in, models.MainChannelID for the
	// server's own. Clients can't set it.
	ChannelID string `json:"-"`
}

// UserEvent is an event with an associated user.
type UserEvent struct {
	User     *models.User `json:"user"`
	HiddenAt *time.Time   `json:"hiddenAt,omitempty"`
	ClientID uint         `json:"clientId,omitempty"`
}

// MessageEvent is an event that has a message body.
type MessageEvent struct {
	OutboundEvent `json:"-"`
	Body          string `json:"body"`
	RawBody       string `json:"-"`
}

// SystemActionEvent is an event that represents an action that took place, not a chat message.
type SystemActionEvent struct {
	Event
	MessageEvent
}

// SetDefaults will set default properties of all inbound events.
func (e *Event) SetDefaults() {
	e.ID = shortid.MustGenerate()
	e.Timestamp = time.Now()
}

// SetDefaults will set default properties of all inbound events.
func (e *UserMessageEvent) SetDefaults() {
	e.ID = shortid.MustGenerate()
	e.Timestamp = time.Now()
	e.RenderAndSanitizeMessageBody()
}

// implements the emojiDef.Emojis interface but uses case-insensitive search.
// the .children field isn't currently used, but could be used in a future
// implementation of say, emoji packs where a child represents a pack.
type emojis struct {
	list     []emojiDef.Emoji
	names    map[string]*emojiDef.Emoji
	children []emojiDef.Emojis
}

// return a new Emojis set.
func newEmojis(emotes ...emojiDef.Emoji) emojiDef.Emojis {
	self := &emojis{
		list:     emotes,
		names:    map[string]*emojiDef.Emoji{},
		children: []emojiDef.Emojis{},
	}

	for i := range self.list {
		emoji := &self.list[i]
		for _, s := range emoji.ShortNames {
			self.names[s] = emoji
		}
	}

	return self
}

func (e *emojis) Get(shortName string) (*emojiDef.Emoji, bool) {
	v, ok := e.names[strings.ToLower(shortName)]
	if ok {
		return v, ok
	}

	for _, child := range e.children {
		v, ok := child.Get(shortName)
		if ok {
			return v, ok
		}
	}

	return nil, false
}

func (e *emojis) Add(emotes emojiDef.Emojis) {
	e.children = append(e.children, emotes)
}

func (e *emojis) Clone() emojiDef.Emojis {
	clone := &emojis{
		list:     e.list,
		names:    e.names,
		children: make([]emojiDef.Emojis, len(e.children)),
	}

	copy(clone.children, e.children)

	return clone
}

var (
	emojiMu           sync.Mutex
	emojiList         []generated.Emoji
	emojiDefs         = newEmojis()
	emojiHTML         = make(map[string]string)
	emojiHTMLFormat   = `<img src="{{ .Url }}" class="emoji" alt=":{{ .Name }}:" title=":{{ .Name }}:">`
	emojiHTMLTemplate = template.Must(template.New("emojiHTML").Parse(emojiHTMLFormat))
)

// customEmoji returns the custom emoji and their HTML. Neither changes later, so
// that messages can be rendered at the same time without a lock.
func customEmoji() (emojiDef.Emojis, map[string]string) {
	emojiMu.Lock()
	defer emojiMu.Unlock()

	list := datastore.GetEmojiList()
	if list == nil || slices.EqualFunc(list, emojiList, func(a, b generated.Emoji) bool {
		return *a.Name == *b.Name && *a.Url == *b.Url
	}) {
		return emojiDefs, emojiHTML
	}

	images := make(map[string]string, len(list))
	definitions := make([]emojiDef.Emoji, 0, len(list))
	for _, emoji := range list {
		var buf bytes.Buffer
		if err := emojiHTMLTemplate.Execute(&buf, emoji); err != nil {
			return emojiDefs, emojiHTML
		}
		name := strings.ToLower(*emoji.Name)
		images[name] = buf.String()
		definitions = append(definitions, emojiDef.NewEmoji(*emoji.Name, nil, name))
	}
	emojiList, emojiDefs, emojiHTML = list, newEmojis(definitions...), images
	return emojiDefs, emojiHTML
}

// RenderAndSanitizeMessageBody will turn markdown into HTML, sanitize raw user-supplied HTML and standardize
// the message into something safe and renderable for clients.
func (m *MessageEvent) RenderAndSanitizeMessageBody() {
	m.RawBody = m.Body

	// Set the new, sanitized and rendered message body
	m.Body = RenderAndSanitize(m.RawBody)
}

// Empty will return if this message's contents is empty.
func (m *MessageEvent) Empty() bool {
	return m.Body == ""
}

// RenderBody will render the markdown of a message that the server, a plugin or
// an integration sends. It keeps more formatting than a visitor's message, but
// nothing that a browser would run.
func (m *MessageEvent) RenderBody() {
	m.RawBody = m.Body
	m.Body = sanitizeServerMessage(RenderMarkdown(m.RawBody))
}

var _markdownPunctuation = regexp.MustCompile("[!-/:-@\\[-`{-~]")

// EscapeMarkdown makes text show up as it was written when it is put into a
// message that is rendered, such as a name that a visitor chose.
func EscapeMarkdown(text string) string {
	return _markdownPunctuation.ReplaceAllString(strings.Join(strings.Fields(text), " "), `\$0`)
}

// RenderAndSanitize will turn markdown into HTML, sanitize raw user-supplied HTML and standardize
// the message into something safe and renderable for clients.
func RenderAndSanitize(raw string) string {
	rendered := RenderMarkdown(raw)
	safe := sanitize(rendered)

	// Set the new, sanitized and rendered message body
	return strings.TrimSpace(safe)
}

// RenderMarkdown will return HTML rendered from the string body of a chat message.
func RenderMarkdown(raw string) string {
	definitions, images := customEmoji()

	markdown := goldmark.New(
		goldmark.WithRendererOptions(
			html.WithUnsafe(),
		),
		goldmark.WithExtensions(
			extension.NewLinkify(
				extension.WithLinkifyAllowedProtocols([][]byte{
					[]byte("http:"),
					[]byte("https:"),
				}),
				extension.WithLinkifyURLRegexp(
					xurls.Strict(),
				),
			),
			emoji.New(
				emoji.WithEmojis(
					definitions,
				),
				emoji.WithRenderingMethod(emoji.Func),
				emoji.WithRendererFunc(func(w util.BufWriter, source []byte, n *emojiAst.Emoji, config *emoji.RendererConfig) {
					baseName := n.Value.ShortNames[0]
					_, _ = w.WriteString(images[baseName])
				}),
			),
		),
	)

	trimmed := strings.TrimSpace(raw)
	var buf bytes.Buffer
	if err := markdown.Convert([]byte(trimmed), &buf); err != nil {
		log.Debugln(err)
	}

	return buf.String()
}

var (
	_sanitizeReSrcMatch    = regexp.MustCompile(`(?i)^/img/emoji/[^\.%]*.[A-Z]*$`)
	_sanitizeReClassMatch  = regexp.MustCompile(`(?i)^(emoji)[A-Z_]*?$`)
	_sanitizeNonEmptyMatch = regexp.MustCompile(`^.+$`)
)

func sanitize(raw string) string {
	return messagePolicy().Sanitize(raw)
}

// sanitizeServerMessage also allows pictures, lists, headings, tables and
// styled text, which integrations use in their messages.
func sanitizeServerMessage(raw string) string {
	p := messagePolicy()

	p.AllowElements("b", "i", "u", "s", "del", "small", "sub", "sup", "hr", "blockquote", "div", "span")
	p.AllowElements("h1", "h2", "h3", "h4", "h5", "h6")
	p.AllowLists()
	p.AllowTables()
	p.AllowImages()

	p.AllowAttrs("class").Matching(bluemonday.SpaceSeparatedTokens).Globally()
	// Not position, which could cover the page with a message.
	p.AllowStyles("color", "background-color", "font-style", "font-weight", "text-align", "text-decoration").Globally()
	p.AllowStyles("font-size").MatchingHandler(isModestFontSize).Globally()

	return p.Sanitize(raw)
}

var _absoluteFontSize = regexp.MustCompile(`^(\d{1,4}(?:\.\d{1,4})?)(px|pt|rem)$`)

// isModestFontSize allows sizes up to twice that of the page's text. Sizes that
// are relative to the surrounding text are out, as they multiply when nested.
func isModestFontSize(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "xx-small", "x-small", "small", "medium", "large", "x-large":
		return true
	}
	parts := _absoluteFontSize.FindStringSubmatch(value)
	if parts == nil {
		return false
	}
	size, err := strconv.ParseFloat(parts[1], 64)
	return err == nil && size <= map[string]float64{"px": 32, "pt": 24, "rem": 2}[parts[2]]
}

func messagePolicy() *bluemonday.Policy {
	p := bluemonday.StrictPolicy()

	// Require URLs to be parseable by net/url.Parse
	p.AllowStandardURLs()
	p.RequireParseableURLs(true)

	// Allow links
	p.AllowAttrs("href").OnElements("a")

	// Force all URLs to have "noreferrer" in their rel attribute.
	p.RequireNoReferrerOnLinks(true)

	// Links will get target="_blank" added to them.
	p.AddTargetBlankToFullyQualifiedLinks(true)

	// Allow breaks
	p.AllowElements("br")

	p.AllowElements("p")

	// Allow img tags from the the local emoji directory only
	p.AllowAttrs("src").Matching(_sanitizeReSrcMatch).OnElements("img")
	p.AllowAttrs("alt", "title").Matching(_sanitizeNonEmptyMatch).OnElements("img")
	p.AllowAttrs("class").Matching(_sanitizeReClassMatch).OnElements("img")

	// Allow bold
	p.AllowElements("strong")

	// Allow emphasis
	p.AllowElements("em")

	// Allow code blocks
	p.AllowElements("code")
	p.AllowElements("pre")

	return p
}
