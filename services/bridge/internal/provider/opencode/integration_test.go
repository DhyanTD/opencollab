package opencode

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOpenCodeDiscovery(t *testing.T) {
	if os.Getenv("OPENCONNECT_TEST_OPENCODE") != "1" {
		t.Skip("run pnpm test:opencode for disposable server tests")
	}
	for _, ownership := range []string{"configured", "bridge-owned"} {
		t.Run(ownership, func(t *testing.T) {
			home, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal("missing disposable profile")
			}
			project := filepath.Join(home, "approved", "Store API")
			other := filepath.Join(home, "Admin web")
			server := startDisposable(t, home)
			ids := seedSessions(t, server.connect(t), project, other)
			before := verifyDiscovery(t, server, project, ids, ownership)
			if ownership == "configured" {
				server.close()
			}
			restarted := startDisposable(t, home)
			after := verifyDiscovery(t, restarted, project, ids, ownership)
			if before.Server.Version != after.Server.Version {
				t.Fatal("version changed on restart")
			}
			t.Logf("ownership=%s platform=%s/%s version=%s sessions=2 pages=%d/%d excluded=1 stable=true",
				ownership, runtime.GOOS, runtime.GOARCH, after.Server.Version, before.Pages, after.Pages)
		})
	}
}

func seedSessions(t *testing.T, client *Client, project, other string) map[string]bool {
	t.Helper()
	defer client.Close()
	for _, dir := range []string{project, other} {
		if os.MkdirAll(dir, 0700) != nil {
			t.Fatal("cannot create disposable project")
		}
	}
	first := createEmpty(t, client, project)
	second := createEmpty(t, client, project)
	excluded := createEmpty(t, client, other)
	if first == second || first == excluded || second == excluded {
		t.Fatal("expected three distinct native IDs")
	}
	return map[string]bool{first: true, second: true}
}

func createEmpty(t *testing.T, client *Client, project string) string {
	t.Helper()
	payload, err := json.Marshal(struct {
		Title    string            `json:"title"`
		Location map[string]string `json:"location"`
	}{"Review", map[string]string{"directory": project}})
	if err != nil {
		t.Fatal("invalid fixture")
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, client.base+"/api/session", bytes.NewReader(payload))
	if err != nil {
		t.Fatal("invalid creation request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("opencode", client.password)
	resp, err := client.http.Do(req)
	if err != nil {
		t.Fatal("disposable creation failed")
	}
	defer resp.Body.Close()
	body, err := readJSON(resp)
	var created struct {
		Data Session `json:"data"`
	}
	if err != nil || json.Unmarshal(body, &created) != nil || created.Data.ID == "" || created.Data.Location.Directory != project {
		t.Fatalf("invalid creation receipt (HTTP %d)", resp.StatusCode)
	}
	return created.Data.ID
}

func verifyDiscovery(t *testing.T, server *disposableServer, project string, ids map[string]bool, ownership string) Listing {
	t.Helper()
	observer := server.connect(t)
	catalog, id := approved(t, project)
	list, err := observer.Discover(t.Context(), catalog, id)
	observer.Close()
	if err != nil {
		t.Fatal(err)
	}
	if list.Pages < 2 || len(list.Sessions) != 2 {
		t.Fatalf("expected two distinct sessions across pages, got %d sessions and %d pages", len(list.Sessions), list.Pages)
	}
	for _, session := range list.Sessions {
		if !ids[session.ID] || session.Title != "Review" {
			t.Fatal("unexpected session or title")
		}
	}
	if ownership == "configured" {
		server.connect(t).Close()
	} else {
		server.close()
	}
	return list
}
