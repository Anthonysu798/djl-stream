package utils

import (
	"fmt"
	"html"
	"math/rand/v2"
	"strings"
	"testing"

	html5 "golang.org/x/net/html"
)

// TestStripHTML tests the StripHTML function.
func TestStripHTML(t *testing.T) {
	requestedString := `<p><img src="img.png"/>Some text</p>`
	expectedResult := `Some text`

	result := StripHTML(requestedString)
	fmt.Println(result)

	if result != expectedResult {
		t.Errorf("Expected %s, got %s", expectedResult, result)
	}
}

// TestSafeString tests the TestSafeString function.
func TestSafeString(t *testing.T) {
	requestedString := `<p><img src="img.png"/>   Some text blah blah blah blah blah blahb albh</p>`
	expectedResult := `Some te`

	result := MakeSafeStringOfLength(requestedString, 10)
	fmt.Println(result)

	if result != expectedResult {
		t.Errorf("Expected %s, got %s", expectedResult, result)
	}
}

func TestMakeSafeStringDecodesEntitiesBeforeStrippingHTML(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: `&lt;img src=x onerror=alert(1)&gt;Alice`, want: "Alice"},
		{input: `&lt;b&gt;Alice&lt;/b&gt;`, want: "Alice"},
		{input: `Alice &amp; Bob`, want: "Alice & Bob"},
		{input: "N\x00ul;' \x01and\r\u0085 more", want: "Nul;' and more"},
		{input: "<\rscript>alert(1)<\x00/script>Alice", want: "Alice"},
		{input: "&lt;&#13;b&gt;&#1;Alice", want: "Alice"},
		{input: "&\x00lt;img src=x onerror=alert(1)&\x00gt;Alice", want: "Alice"},
		{input: "&&#1;lt;b&&#1;gt;Alice", want: "Alice"},
		// Everything after a script that is never closed belongs to it.
		{input: "<<b></b>script>alert(1)</script>Alice", want: ""},
		{input: "<<i>img src=x onerror=1>Alice", want: "Alice"},
		{input: "&lt;<b></b>script&gt;alert(1)</script>Alice", want: ""},
		{input: "<<!-- -->b>Alice", want: "Alice"},
		{input: "1 < 2 & 3 > 2", want: "1 < 2 & 3 > 2"},
		{input: "i <3 you", want: "i <3 you"},
		{input: "&am\x00p;lt;b&amp;g\x00t;Alice", want: "Alice"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if got := MakeSafeStringOfLength(test.input, 100); got != test.want {
				t.Fatalf("MakeSafeStringOfLength(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}

	// Whatever is put between the signs of a tag, none is left.
	for _, tag := range []string{"<img src=x onerror=alert(1)>", "&lt;img src=x onerror=alert(1)&gt;", "&amp;lt;img src=x onerror=alert(1)&amp;gt;"} {
		for _, control := range []string{"\x00", "\x01", "\r", "\x7f", "\u0085", "&#1;", "&#0;", "&#x85;"} {
			for at := range len(tag) + 1 {
				if got := MakeSafeStringOfLength(tag[:at]+control+tag[at:], 100); strings.Contains(got, "<img") {
					t.Errorf("%q at %d of %q becomes %q", control, at, tag, got)
				}
			}
		}
	}

	nested := `<img src=x onerror=alert(1)>`
	for range 10 {
		nested = html.EscapeString(nested)
	}
	if got := MakeSafeStringOfLength(nested, 100); strings.Contains(got, "<img") {
		t.Fatalf("deeply encoded HTML became active markup: %q", got)
	}
}

// TestSafeStringWhitespace tests the MakeSafeStringOfLength function with whitespace-only input.
func TestSafeStringWhitespace(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
		name     string
	}{
		{
			input:    "   ",
			expected: "",
			name:     "spaces only",
		},
		{
			input:    "\t\n\r",
			expected: "",
			name:     "tab, newline, carriage return",
		},
		{
			input:    " \t \n \r ",
			expected: "",
			name:     "mixed whitespace",
		},
		{
			input:    "",
			expected: "",
			name:     "empty string",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := MakeSafeStringOfLength(tc.input, 30)
			if result != tc.expected {
				t.Errorf("Expected '%s', got '%s'", tc.expected, result)
			}
		})
	}
}

// Any mix of pieces of tags leaves a text without one.
func TestMakeSafeStringLeavesNoTag(t *testing.T) {
	pieces := []string{"<", ">", "&lt;", "&gt;", "&amp;", "lt;", "gt;", "<b>", "</b>", "<!-- -->", "script", "img src=x", "/", "\x00", "&#1;", " ", "a", "é", "\"", "'"}
	random := rand.New(rand.NewPCG(1, 2))
	for range 50_000 {
		input := ""
		for range 2 + random.IntN(10) {
			input += pieces[random.IntN(len(pieces))]
		}
		got := MakeSafeStringOfLength(input, 200)
		tokens := html5.NewTokenizer(strings.NewReader(got))
		for kind := tokens.Next(); kind != html5.ErrorToken; kind = tokens.Next() {
			if kind != html5.TextToken {
				t.Fatalf("%q becomes %q, which has %s", input, got, tokens.Token())
			}
		}
	}
}
