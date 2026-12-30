package opencode

import (
	"errors"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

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
	list, err := c.Discover(t.Context(), dir)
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
			list, err := discoveryClient(t, dir, tc.body).Discover(t.Context(), dir)
			if !errors.Is(err, tc.want) || len(list.Sessions) != 0 {
				t.Fatalf("expected no partial results with %v, got %v", tc.want, err)
			}
		})
	}
}

func TestRejectUnresolvedProjectBeforeProbe(t *testing.T) {
	c := mockClient(t)
	for _, dir := range []string{".", filepath.Join(t.TempDir(), "missing")} {
		if _, err := c.Discover(t.Context(), dir); err != ErrAmbiguous {
			t.Fatal("unresolved project reached provider")
		}
	}
}
