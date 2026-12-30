package opencode

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type reply struct {
	path   string
	status int
	body   string
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func mockClient(t *testing.T, replies ...reply) *Client {
	t.Helper()
	client, err := NewClient(1234, "fixture-secret")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if len(replies) != 0 {
			t.Errorf("%d missing requests", len(replies))
		}
	})
	client.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		user, pass, ok := req.BasicAuth()
		if !ok || user != "opencode" || pass != "fixture-secret" {
			t.Fatal("invalid credentials")
		}
		if req.Method != "GET" || req.URL.Host != "127.0.0.1:1234" || len(replies) == 0 {
			t.Fatal("unexpected request")
		}
		next := replies[0]
		replies = replies[1:]
		if req.URL.RequestURI() != next.path {
			t.Fatalf("unexpected request for %s", req.URL.Path)
		}
		return response(next), nil
	})
	return client
}

func response(next reply) *http.Response {
	headers := http.Header{}
	headers.Set("Content-Type", "application/json; charset=utf-8")
	if strings.HasPrefix(next.body, "<") {
		headers.Set("Content-Type", "text/html")
	}
	if next.status == 302 {
		headers.Set("Location", "http://127.0.0.1:5678/untrusted")
	}
	return &http.Response{StatusCode: next.status, Header: headers, Body: io.NopCloser(strings.NewReader(next.body))}
}

func TestProbeRejectsInvalidResponses(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"credentials", 401, "fixture-secret", ErrAuthentication},
		{"forbidden", 403, "", ErrAuthentication},
		{"redirect", 302, "", ErrUnavailable},
		{"bad version", 200, `{"version":"local/path","pid":5}`, ErrResponse},
		{"future", 200, `{"version":"3.0.0","pid":5}`, ErrUnsupported},
		{"missing PID", 200, `{"version":"2.3.2"}`, ErrResponse},
		{"trailing data", 200, `{"version":"2.3.2","pid":5} {}`, ErrResponse},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := mockClient(t, reply{"/api/info", tc.status, tc.body})
			if _, err := client.Probe(t.Context()); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestLegacyDetectionWithoutListing(t *testing.T) {
	c := mockClient(t, reply{"/api/info", 404, ""}, reply{"/global/health", 200, `{"healthy":true,"version":"1.2.3"}`})
	catalog, id := approved(t, t.TempDir())
	list, err := c.Discover(t.Context(), catalog, id)
	if !errors.Is(err, ErrUnsupported) || list.Server.Version != "1.2.3" {
		t.Fatal("expected generation 1 detection only")
	}
}

func TestHTMLIsNotHealth(t *testing.T) {
	c := mockClient(t, reply{"/api/info", 200, "<html>"}, reply{"/global/health", 200, "<html>"})
	if _, err := c.Probe(t.Context()); !errors.Is(err, ErrResponse) {
		t.Fatal("HTML was accepted")
	}
}

func TestNetworkErrorsStayLocal(t *testing.T) {
	c, err := NewClient(1234, "")
	if err != nil {
		t.Fatal(err)
	}
	c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Authorization") != "" {
			t.Fatal("unexpected authentication header")
		}
		return nil, errors.New("private address")
	})
	if _, err := c.Probe(t.Context()); err != ErrUnavailable {
		t.Fatal("unexpected network error")
	}
}
