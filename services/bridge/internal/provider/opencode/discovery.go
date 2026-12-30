package opencode

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"agent-bridge/internal/projects"
)

var ErrAmbiguous = errors.New("ambiguous OpenCode session or project")

type Session struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Outcome string `json:"outcome"`
	Time    struct {
		Busy int64 `json:"busy"`
		Idle int64 `json:"idle"`
	} `json:"time"`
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

func (c *Client) Discover(ctx context.Context, catalog projects.Catalog, id string) (Listing, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	bound, err := catalog.Resolve(id)
	if err != nil {
		return Listing{}, err
	}
	server, err := c.Probe(ctx)
	if err != nil {
		return Listing{}, err
	}
	if !strings.HasPrefix(server.Version, "2.") {
		return Listing{Server: server}, ErrUnsupported
	}
	return c.list(ctx, server, bound)
}

func (c *Client) list(ctx context.Context, server ServerInfo, bound projects.Binding) (Listing, error) {
	list := Listing{Server: server}
	ids, cursors := make(map[string]bool), make(map[string]bool)
	cursor := ""
	for list.Pages < 256 {
		directory, err := bound.Directory()
		if err != nil {
			return Listing{}, err
		}
		p, err := c.readPage(ctx, directory, cursor)
		if err != nil {
			return Listing{}, err
		}
		if err := list.appendPage(p, ids, directory); err != nil {
			return Listing{}, err
		}
		cursor = p.Cursor.Next
		if cursor == "" {
			if _, err := bound.Directory(); err != nil {
				return Listing{}, err
			}
			return list, nil
		}
		if cursors[cursor] || len(p.Data) == 0 {
			return Listing{}, ErrResponse
		}
		cursors[cursor] = true
	}
	return Listing{}, ErrResponse
}

func (list *Listing) appendPage(p page, ids map[string]bool, directory string) error {
	for _, s := range p.Data {
		if strings.TrimSpace(s.ID) == "" || ids[s.ID] || s.ParentID != "" || s.Location.Directory != directory {
			return ErrAmbiguous
		}
		ids[s.ID] = true
		list.Sessions = append(list.Sessions, s)
	}
	list.Pages++
	return nil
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
