package apmodels

import "testing"

func TestHashtagLink(t *testing.T) {
	tests := map[string]struct {
		serverURL string
		tag       string
		want      string
	}{
		"plain":                   {"https://stream.example", "music", "https://stream.example/#music"},
		"trailing slash":          {"https://stream.example/", "music", "https://stream.example/#music"},
		"port":                    {"https://stream.example:8443", "music", "https://stream.example:8443/#music"},
		"no server URL":           {"", "music", "/#music"},
		"space":                   {"https://stream.example", "live music", "https://stream.example/#live%20music"},
		"non-latin":               {"https://stream.example", "音楽", "https://stream.example/#%E9%9F%B3%E6%A5%BD"},
		"markup and percent sign": {"https://stream.example", `"><b>100%`, "https://stream.example/#%22%3E%3Cb%3E100%25"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := HashtagLink(test.serverURL, test.tag); got != test.want {
				t.Errorf("HashtagLink() = %q, want %q", got, test.want)
			}

			hashtag := MakeHashtag(test.serverURL, test.tag)
			if got := hashtag.GetActivityStreamsName().At(0).GetXMLSchemaString(); got != "#"+test.tag {
				t.Errorf("hashtag name = %q, want %q", got, "#"+test.tag)
			}

			// The href has to survive serialization, which panics on a nil URL.
			payload, err := Serialize(hashtag)
			if err != nil {
				t.Fatal(err)
			}
			if len(payload) == 0 {
				t.Error("hashtag serialized to nothing")
			}
			if got := hashtag.GetActivityStreamsHref().Get().String(); got != test.want {
				t.Errorf("hashtag href = %q, want %q", got, test.want)
			}
		})
	}
}
