package opencode

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrAmbiguous = errors.New("ambiguous OpenCode session or project")

type Session struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	ParentID string `json:"parentID"`
	Location struct {
		Directory string `json:"directory"`
	} `json:"location"`
}

type page struct {
	Data   []Session `json:"data"`
	Cursor *struct {
		Next string `json:"next"`
	} `json:"cursor"`
}

type Listing struct {
	Server   ServerInfo
	Sessions []Session
	Pages    int
}

func (c *Client) Discover(ctx context.Context, directory string) (Listing, error) {
	canonical, err := filepath.EvalSymlinks(directory)
	if err != nil || !filepath.IsAbs(directory) || directory != canonical {
		return Listing{}, ErrAmbiguous
	}
	stat, err := os.Stat(directory)
	if err != nil || !stat.IsDir() {
		return Listing{}, ErrAmbiguous
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	server, err := c.Probe(ctx)
	if err != nil {
		return Listing{}, err
	}
	if !strings.HasPrefix(server.Version, "2.") {
		return Listing{Server: server}, ErrUnsupported
	}
	return c.list(ctx, server, directory)
}

func (c *Client) list(ctx context.Context, server ServerInfo, directory string) (Listing, error) {
	list := Listing{Server: server}
	ids := make(map[string]bool)
	cursors := make(map[string]bool)
	cursor := ""
	for list.Pages < 256 {
		p, err := c.readPage(ctx, directory, cursor)
		if err != nil {
			return Listing{}, err
		}
		for _, s := range p.Data {
			if strings.TrimSpace(s.ID) == "" || ids[s.ID] || s.ParentID != "" || s.Location.Directory != directory {
				return Listing{}, ErrAmbiguous
			}
			ids[s.ID] = true
			list.Sessions = append(list.Sessions, s)
		}
		list.Pages++
		cursor = p.Cursor.Next
		if cursor == "" {
			return list, nil
		}
		if cursors[cursor] || len(p.Data) == 0 {
			return Listing{}, ErrResponse
		}
		cursors[cursor] = true
	}
	return Listing{}, ErrResponse
}

func (c *Client) readPage(ctx context.Context, directory, cursor string) (page, error) {
	query := url.Values{
		"directory": {directory}, "parentID": {"null"}, "archived": {"false"},
		"limit": {"1"}, "order": {"desc"},
	}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	body, err := c.get(ctx, "/api/session?"+query.Encode())
	if err != nil {
		return page{}, err
	}
	var p page
	if json.Unmarshal(body, &p) != nil || p.Data == nil || p.Cursor == nil || len(p.Data) > 1 {
		return page{}, ErrResponse
	}
	return p, nil
}
