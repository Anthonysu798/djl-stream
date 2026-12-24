package chat

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/utils"
)

// Test a bunch of arbitrary markup and markdown to make sure we get sanitized
// and fully rendered HTML out of it.
func TestRenderAndSanitize(t *testing.T) {
	messageContent := `
Test one two three!  I go to http://yahoo.com and search for _sports_ and **answers**.
Here is an iframe<iframe src="http://yahoo.com"></iframe>
## blah blah blah
[test link](https://github.com/Anthonysu798/djl-stream)
<img class="emoji" src="/img/emoji/bananadance.gif">`

	expected := `<p>Test one two three!  I go to <a href="http://yahoo.com" rel="nofollow noreferrer noopener" target="_blank">http://yahoo.com</a> and search for <em>sports</em> and <strong>answers</strong>.
Here is an iframe</p>
blah blah blah
<p><a href="https://github.com/Anthonysu798/djl-stream" rel="nofollow noreferrer noopener" target="_blank">test link</a>
<img class="emoji" src="/img/emoji/bananadance.gif"></p>`

	result := events.RenderAndSanitize(messageContent)
	if result != expected {
		t.Errorf("message rendering/sanitation does not match expected.  Got\n%s, \n\n want:\n%s", result, expected)
	}
}

// Test to make sure we block remote images in chat messages.
func TestBlockRemoteImages(t *testing.T) {
	messageContent := `<img src="https://via.placeholder.com/img/emoji/350x150"> test ![](https://via.placeholder.com/img/emoji/350x150)`
	expected := `<p> test </p>`
	result := events.RenderAndSanitize(messageContent)

	if result != expected {
		t.Errorf("message rendering/sanitation does not match expected.  Got\n%s, \n\n want:\n%s", result, expected)
	}
}

// Test to make sure emoji images are allowed in chat messages.
func TestAllowEmojiImages(t *testing.T) {
	messageContent := `<img alt=":beerparrot:" title=":beerparrot:" src="/img/emoji/beerparrot.gif"> test ![](/img/emoji/beerparrot.gif)`
	expected := `<p><img alt=":beerparrot:" title=":beerparrot:" src="/img/emoji/beerparrot.gif"> test <img src="/img/emoji/beerparrot.gif"></p>`
	result := events.RenderAndSanitize(messageContent)

	if result != expected {
		t.Errorf("message rendering/sanitation does not match expected.  Got\n%s, \n\n want:\n%s", result, expected)
	}
}

// Test to verify we can pass raw html and render markdown.
func TestAllowHTML(t *testing.T) {
	messageContent := `<img src="/img/emoji/beerparrot.gif"><ul><li>**test thing**</li></ul>`
	expected := "<p><img src=\"/img/emoji/beerparrot.gif\"><ul><li><strong>test thing</strong></li></ul></p>\n"
	result := events.RenderMarkdown(messageContent)

	if result != expected {
		t.Errorf("message rendering does not match expected.  Got\n%s, \n\n want:\n%s", result, expected)
	}
}

// Messages from the server, plugins and integrations keep the formatting they
// use, and nothing that a browser would run.
func TestServerMessagesAreSanitized(t *testing.T) {
	tests := map[string]struct{ body, want string }{
		"markdown":        {"**Hi** _there_", "<p><strong>Hi</strong> <em>there</em></p>\n"},
		"emoji":           {`<img class="emoji" src="/img/emoji/bananadance.gif">`, `<img class="emoji" src="/img/emoji/bananadance.gif">`},
		"picture":         {`<img src="https://example.com/cat.gif" width="200">`, `<img src="https://example.com/cat.gif" width="200">`},
		"list":            {"- one\n- two", "<ul>\n<li>one</li>\n<li>two</li>\n</ul>\n"},
		"class and style": {`<div class="note" style="color: red">x</div>`, `<div class="note" style="color: red">x</div>`},
		"link":            {"[docs](https://example.com/)", `<p><a href="https://example.com/" rel="nofollow noreferrer noopener" target="_blank">docs</a></p>` + "\n"},
		"link to a page":  {"[docs](/plugins/x/)", `<p><a href="/plugins/x/" rel="nofollow noreferrer">docs</a></p>` + "\n"},
		"script":          {`<div>a<script>alert(1)</script></div>`, `<div>a</div>`},
		"event handler":   {`<div>a<img src="/x.png" onerror="alert(1)"></div>`, `<div>a<img src="/x.png"></div>`},
		"script link":     {`<div><a href="javascript:alert(1)">a</a></div>`, `<div>a</div>`},
		"markdown script": {"[a](javascript:alert(1))", "<p>a</p>\n"},
		"svg":             {`<div>a<svg onload="alert(1)"></svg></div>`, `<div>a</div>`},
		"iframe":          {`<div>a<iframe srcdoc="x"></iframe></div>`, `<div>a</div>`},
		"form":            {`<div>a<form action="/x"><input name="password"></form></div>`, `<div>a</div>`},
		"covering style":  {`<div style="position:fixed;inset:0;color:red">a</div>`, `<div style="color: red">a</div>`},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			message := events.SystemMessageEvent{MessageEvent: events.MessageEvent{Body: test.body}}
			message.RenderBody()
			if message.Body != test.want {
				t.Errorf("body = %q, want %q", message.Body, test.want)
			}
		})
	}
}

func TestFediverseMessagesAreSanitized(t *testing.T) {
	message := events.FediverseEngagementEvent{
		MessageEvent: events.MessageEvent{Body: `Alice <b>followed</b><img src=x onerror=alert(1)> & shared`},
		Link:         "javascript:alert(1)",
	}
	message.SetDefaults()

	if want := `Alice followed &amp; shared`; message.Body != want {
		t.Errorf("body = %q, want %q", message.Body, want)
	}
	if message.Link != "" {
		t.Errorf("link = %q, want none", message.Link)
	}
	if message.ID == "" || message.Timestamp.IsZero() {
		t.Error("the message has no ID or time")
	}

	message.Link = "https://example.com/@alice"
	message.SetDefaults()
	if message.Link != "https://example.com/@alice" {
		t.Errorf("link = %q", message.Link)
	}
}

func TestSendSystemActionRendersTrustedHTML(t *testing.T) {
	client := &Client{send: make(chan []byte, 1)}
	service := &Service{clients: map[uint]*Client{1: client}}

	if err := service.SendSystemAction(`<span class="trusted" style="color:red">Status</span>`, true); err != nil {
		t.Fatal(err)
	}

	var payload struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(<-client.send, &payload); err != nil {
		t.Fatal(err)
	}

	const want = "<p><span class=\"trusted\" style=\"color: red\">Status</span></p>\n"
	if payload.Body != want {
		t.Fatalf("action body = %q, want %q", payload.Body, want)
	}
}

func TestSendSystemActionDoesNotReactivateSanitizedDisplayName(t *testing.T) {
	client := &Client{send: make(chan []byte, 1)}
	service := &Service{clients: map[uint]*Client{1: client}}
	displayName := utils.MakeSafeStringOfLength(`&lt;img src=x onerror=alert(1)&gt;Alice`, config.MaxChatDisplayNameLength)

	if err := service.SendSystemAction(fmt.Sprintf("**%s** has been removed from chat.", displayName), true); err != nil {
		t.Fatal(err)
	}

	var payload struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(<-client.send, &payload); err != nil {
		t.Fatal(err)
	}

	const want = "<p><strong>Alice</strong> has been removed from chat.</p>\n"
	if payload.Body != want {
		t.Fatalf("action body = %q, want %q", payload.Body, want)
	}
}
