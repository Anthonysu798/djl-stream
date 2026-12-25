package utils

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOperatorClient(t *testing.T) {
	var reached []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = append(reached, r.Host+r.URL.Path)
		switch r.URL.Path {
		case "/here":
			http.Redirect(w, r, "/there", http.StatusTemporaryRedirect)
		case "/away":
			http.Redirect(w, r, strings.Replace("http://"+r.Host, "127.0.0.1", "localhost", 1)+"/internal", http.StatusTemporaryRedirect)
		}
	}))
	defer server.Close()
	post := func(address string) (int, error) {
		response, err := GetOperatorHTTPClient(20*time.Second).Post(address, "application/json", strings.NewReader("{}")) //nolint:noctx // a test
		if err != nil {
			return 0, err
		}
		return response.StatusCode, response.Body.Close()
	}

	if status, err := post(server.URL + "/here"); status != http.StatusOK || err != nil {
		t.Errorf("a redirect on the same host: %d, %v", status, err)
	}
	if status, err := post(server.URL + "/away"); status != http.StatusTemporaryRedirect || err != nil {
		t.Errorf("a redirect to another host: %d, %v", status, err)
	}
	if last := reached[len(reached)-1]; !strings.HasSuffix(last, "/away") {
		t.Errorf("went on to %s", last)
	}
	for _, address := range []string{"http://169.254.169.254/latest/meta-data/", "http://[fd00:ec2::254]/", "http://[::ffff:169.254.169.254]/"} {
		if _, err := post(address); !errors.Is(err, ErrLinkLocal) {
			t.Errorf("%s: %v", address, err)
		}
	}
}
