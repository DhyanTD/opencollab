package opencode

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenCodeObservation(t *testing.T) {
	if os.Getenv("OPENCONNECT_TEST_OPENCODE") != "1" {
		t.Skip("run pnpm test:opencode for disposable server tests")
	}
	for _, owner := range []string{"configured", "bridge-owned"} {
		t.Run(owner, func(t *testing.T) {
			home, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal("missing disposable profile")
			}
			server := startDisposable(t, home)
			project := filepath.Join(home, "approved", "Store API")
			ids := seedSessions(t, server.connect(t), project, filepath.Join(home, "Admin web"))
			for id := range ids {
				checkReconnect(t, server, project, id)
				break
			}
			if owner == "configured" {
				server.connect(t).Close()
			} else {
				server.close()
			}
			t.Logf("ownership=%s sessions=2 formOpened=1 gaps=1 current=2", owner)
		})
	}
}

func createTestForm(ctx context.Context, c *Client, id string) error {
	body := strings.NewReader(`{"title":"Review","fields":[{"key":"choice","type":"string","title":"Choice"}]}`)
	path := c.base + "/api/session/" + url.PathEscape(id) + "/form"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, path, body)
	if err != nil {
		return ErrResponse
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("opencode", c.password)
	resp, err := c.http.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return errors.New("disposable form setup failed")
	}
	return nil
}

func interruptible(c *Client) <-chan io.Closer {
	streams := make(chan io.Closer, 4)
	transport := c.http.Transport
	c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		resp, err := transport.RoundTrip(req)
		if err == nil && req.URL.Path == "/api/event" {
			streams <- resp.Body
		}
		return resp, err
	})
	return streams
}

func checkReconnect(t *testing.T, server *disposableServer, project, id string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	catalog, projectID := approved(t, project)
	observer, setup := server.connect(t), server.connect(t)
	defer observer.http.Transport.(*http.Transport).CloseIdleConnections()
	streams := interruptible(observer)
	count := map[string]int{}
	err := observer.Observe(ctx, catalog, projectID, "disposable", func(e Change) error {
		count[e.Type]++
		switch e.Type {
		case "ObservationCurrent":
			if count[e.Type] == 1 {
				return createTestForm(ctx, setup, id)
			}
			cancel()
		case "QuestionOpened":
			if e.SessionID != opaque(projectID, "disposable", id) {
				return ErrAmbiguous
			}
			(<-streams).Close()
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) || count["ObservationCurrent"] != 2 || count["SessionDiscovered"] != 2 ||
		count["ObservationStale"] != 1 || count["QuestionOpened"] != 1 || count["RequestResolved"] != 0 {
		t.Fatalf("reconnect failed: %v, counts=%v", err, count)
	}
}
