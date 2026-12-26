package indieauth

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// TestMain lets the client reach the test servers. The settings are read once.
func TestMain(m *testing.M) {
	for _, name := range []string{"DJL_STREAM_ALLOW_INTERNAL_FEDERATION", "DJL_STREAM_INSECURE_SKIP_VERIFY"} {
		if err := os.Setenv(name, "true"); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

func TestAuthEndpointIsReadFromTheStartOfThePage(t *testing.T) {
	const link = `<link rel="authorization_endpoint" href="/auth">`
	padding := strings.Repeat("<p>a</p>", maxProfilePageBytes/8)

	for name, test := range map[string]struct {
		page  string
		found bool
	}{
		"large page": {"<html><head>" + link + "</head><body>" + padding + "</body></html>", true},
		"too late":   {"<html><body>" + padding + link + "</body></html>", false},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(test.page))
			}))
			defer server.Close()

			endpoint, err := getAuthEndpointFromURL(server.URL)
			if test.found && (err != nil || endpoint.String() != server.URL+"/auth") {
				t.Errorf("endpoint = %v, %v", endpoint, err)
			}
			if !test.found && err == nil {
				t.Errorf("read past the limit to find %v", endpoint)
			}
		})
	}
}

func TestProfileAddress(t *testing.T) {
	for address, valid := range map[string]bool{
		"https://example.org":                true,
		"https://example.org/":               true,
		"https://example.org:8443/me?x=y":    true,
		"https://example.org?x=y":            true,
		"https://b\u00fccher.example/me":     true,
		"https://[2001:db8::1]/me":           true,
		"http://example.org/":                false,
		"https://user@example.org/":          false,
		"https://user:password@example.org/": false,
		"https://example.org/#me":            false,
		"https:///me":                        false,
	} {
		if profileAddress.MatchString(address) != valid {
			t.Errorf("%s: want valid = %v", address, valid)
		}
	}
	if _, err := getAuthEndpointFromURL("https://user:password@127.0.0.1/"); err == nil || !strings.Contains(err.Error(), "user name") {
		t.Errorf("a password in the address: %v", err)
	}
}
