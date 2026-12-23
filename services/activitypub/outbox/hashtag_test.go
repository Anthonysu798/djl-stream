package outbox

import (
	"slices"
	"testing"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
)

func TestLinkHashtags(t *testing.T) {
	const serverURL = "https://stream.example"
	link := func(tag string) string {
		return `<a class="hashtag" href="https://stream.example/#` + tag + `">#` + tag + `</a>`
	}

	tests := map[string]struct {
		content string
		want    string
	}{
		"no hashtag":           {"<p>Hello</p>", "<p>Hello</p>"},
		"one hashtag":          {"<p>Hello #music</p>", "<p>Hello " + link("music") + "</p>"},
		"repeated hashtag":     {"<p>#go #go</p>", "<p>" + link("go") + " " + link("go") + "</p>"},
		"one starts the other": {"<p>#golang #go</p>", "<p>" + link("golang") + " " + link("go") + "</p>"},
		"fragment in a link": {
			`<p>#docs <a href="https://example.com/#docs">https://example.com/#docs</a></p>`,
			"<p>" + link("docs") + ` <a href="https://example.com/#docs">https://example.com/#docs</a></p>`,
		},
		"attribute": {`<p style="color:#fff">#fff</p>`, `<p style="color:#fff">` + link("fff") + "</p>"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := linkHashtags(serverURL, test.content); got != test.want {
				t.Errorf("linkHashtags() = %q, want %q", got, test.want)
			}
		})
	}
}

type tagConfig struct {
	configrepository.ConfigRepository
	tags []string
}

func (c tagConfig) GetServerURL() string            { return "https://stream.example" }
func (c tagConfig) GetServerMetadataTags() []string { return c.tags }

func TestGoLiveHashtagsIncludeProjectTagOnce(t *testing.T) {
	tests := map[string]struct {
		tags []string
		want []string
	}{
		"added when missing":  {[]string{"music"}, []string{"#music", "#djlstream"}},
		"kept when present":   {[]string{"djlstream", "music"}, []string{"#djlstream", "#music"}},
		"other spelling":      {[]string{"DJL Stream"}, []string{"#DJLStream"}},
		"no tags on a server": {nil, []string{"#djlstream"}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			service := &Service{configRepository: tagConfig{tags: test.tags}}
			tagProp, _ := service.goLiveHashtags()

			names := []string{}
			for iter := tagProp.Begin(); iter != tagProp.End(); iter = iter.Next() {
				names = append(names, iter.GetTootHashtag().GetActivityStreamsName().At(0).GetXMLSchemaString())
			}
			if !slices.Equal(names, test.want) {
				t.Errorf("hashtags = %v, want %v", names, test.want)
			}
		})
	}
}
