package opencode

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"agent-bridge/internal/config"
	"agent-bridge/internal/projects"
)

func approved(t *testing.T, dir string) (projects.Catalog, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "config.json")
	cfg := config.Projects{Version: 1, MachineID: "fixture", Roots: []config.Root{
		{Path: filepath.Dir(dir), Projects: []config.Mapping{{Path: filepath.Base(dir)}}},
	}}
	data, err := json.Marshal(cfg)
	if err != nil || os.WriteFile(file, data, 0600) != nil {
		t.Fatal("cannot write project configuration")
	}
	catalog := projects.Catalog{ConfigPath: file}
	list, err := catalog.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("expected one approved project, got %d, err=%v", len(list), err)
	}
	return catalog, list[0].ID
}

func discoveryClient(t *testing.T, dir string, pages ...string) *Client {
	t.Helper()
	path := "/api/session?archived=false&directory=" + url.QueryEscape(dir) + "&limit=1&order=desc&parentID=null"
	replies := []reply{
		{"/api/info", 200, fixture(t, "info")},
		{path, 200, strings.ReplaceAll(fixture(t, "first"), "/example/Store API", dir)},
	}
	cursors := []string{"page%2B2%2F%3D", "page-3"}
	for i, body := range pages {
		next := strings.Replace(path, "&directory", "&cursor="+cursors[i]+"&directory", 1)
		replies = append(replies, reply{next, 200, strings.ReplaceAll(body, "/example/Store API", dir)})
	}
	return mockClient(t, replies...)
}

func TestDiscoveryPaginatesByID(t *testing.T) {
	dir := t.TempDir()
	c := discoveryClient(t, dir, fixture(t, "second"), fixture(t, "end"))
	catalog, id := approved(t, dir)
	list, err := c.Discover(t.Context(), catalog, id)
	if err != nil || list.Pages != 3 || list.Server.Version != "2.3.2" || len(list.Sessions) != 2 {
		t.Fatalf("expected three pages from 2.3.2, err=%v", err)
	}
	a, b := list.Sessions[0], list.Sessions[1]
	if a.ID != "ses_first" || b.ID != "ses_second" || a.Title != b.Title {
		t.Fatal("same-title sessions must remain distinct")
	}
}

func TestDiscoveryRejectsPartialResults(t *testing.T) {
	second := fixture(t, "second")
	for _, tc := range []struct {
		name, body string
		want       error
	}{
		{"wrong project", fixture(t, "other"), ErrAmbiguous},
		{"duplicate", fixture(t, "first"), ErrAmbiguous},
		{"child", strings.Replace(second, `"title"`, `"parentID":"ses_parent","title"`, 1), ErrAmbiguous},
		{"missing ID", strings.Replace(second, "ses_second", "", 1), ErrAmbiguous},
		{"repeat cursor", strings.Replace(fixture(t, "first"), "ses_first", "ses_second", 1), ErrResponse},
		{"missing data", `{"cursor":{}}`, ErrResponse},
		{"missing cursor", `{"data":[]}`, ErrResponse},
		{"empty continuation", `{"data":[],"cursor":{"next":"more"}}`, ErrResponse},
		{"oversize", strings.Repeat("x", 1<<20+1), ErrResponse},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			catalog, id := approved(t, dir)
			list, err := discoveryClient(t, dir, tc.body).Discover(t.Context(), catalog, id)
			if !errors.Is(err, tc.want) || len(list.Sessions) != 0 {
				t.Fatalf("expected no partial results with %v, got %v", tc.want, err)
			}
		})
	}
}

func TestRejectUnresolvedProjectBeforeProbe(t *testing.T) {
	c := mockClient(t)
	dir := t.TempDir()
	catalog, id := approved(t, dir)
	for _, raw := range []string{".", dir, "prj_missing"} {
		if _, err := c.Discover(t.Context(), catalog, raw); err != projects.ErrUnavailable {
			t.Fatal("unresolved project reached provider")
		}
	}
	revoke(t, catalog)
	if _, err := c.Discover(t.Context(), catalog, id); err != projects.ErrUnavailable {
		t.Fatal("revoked root reached provider")
	}
}

func revoke(t *testing.T, catalog projects.Catalog) {
	t.Helper()
	if err := os.WriteFile(catalog.ConfigPath, []byte(`{"version":1,"machineId":"fixture","roots":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestRevokeDuringPagination(t *testing.T) {
	dir := t.TempDir()
	catalog, id := approved(t, dir)
	c := discoveryClient(t, dir)
	transport := c.http.Transport
	c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		resp, err := transport.RoundTrip(req)
		if req.URL.Path == "/api/session" {
			revoke(t, catalog)
		}
		return resp, err
	})
	list, err := c.Discover(t.Context(), catalog, id)
	if err != projects.ErrUnavailable || len(list.Sessions) != 0 {
		t.Fatal("revocation did not discard the first page")
	}
}

func TestReplaceBeforeOpenCodeProbe(t *testing.T) {
	dir := t.TempDir()
	catalog, id := approved(t, dir)
	if os.Rename(dir, dir+"-old") != nil || os.Mkdir(dir, 0700) != nil {
		t.Fatal("cannot replace fixture directory")
	}
	if _, err := mockClient(t).Discover(t.Context(), catalog, id); err != projects.ErrUnavailable {
		t.Fatal("replacement reached OpenCode")
	}
}
