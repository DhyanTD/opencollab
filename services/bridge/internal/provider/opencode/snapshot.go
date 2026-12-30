package opencode

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"agent-bridge/internal/projects"
)

type snapshot map[string]status

type status struct {
	active  bool
	busy    int64
	result  string
	pending map[string]string
}

func (c *Client) snapshot(ctx context.Context, bound projects.Binding, server ServerInfo) (snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	list, err := c.list(ctx, server, bound)
	if err != nil {
		return nil, err
	}
	active, err := c.active(ctx)
	if err != nil {
		return nil, err
	}
	out := make(snapshot, len(list.Sessions))
	for _, session := range list.Sessions {
		current, err := c.sessionStatus(ctx, bound, session, active[session.ID].Type)
		if err != nil {
			return nil, err
		}
		out[session.ID] = current
	}
	if _, err := bound.Directory(); err != nil {
		return nil, err
	}
	return out, nil
}

type activity struct {
	Type string `json:"type"`
}

func (c *Client) active(ctx context.Context) (map[string]activity, error) {
	body, err := c.get(ctx, "/api/session/active")
	if err != nil {
		return nil, err
	}
	var result struct {
		Data map[string]activity `json:"data"`
	}
	if json.Unmarshal(body, &result) != nil || result.Data == nil {
		return nil, ErrResponse
	}
	for _, item := range result.Data {
		if item.Type != "running" {
			return nil, ErrResponse
		}
	}
	return result.Data, nil
}

func (c *Client) sessionStatus(ctx context.Context, bound projects.Binding, s Session, active string) (status, error) {
	if s.ID == "." || s.ID == ".." || strings.ContainsAny(s.ID, `/\`) || len(s.ID) > 256 {
		return status{}, ErrAmbiguous
	}
	current := status{active: active == "running", busy: s.Time.Busy, pending: make(map[string]string)}
	if !current.active {
		switch s.Outcome {
		case "succeeded":
			current.result = "completed"
		case "failed":
			current.result = "failed"
		case "interrupted":
			current.result = "stopped"
		case "":
		default:
			return status{}, ErrResponse
		}
	}
	for _, kind := range []string{"form", "permission"} {
		if _, err := bound.Directory(); err != nil {
			return status{}, err
		}
		if err := c.requests(ctx, s.ID, kind, current.pending); err != nil {
			return status{}, err
		}
	}
	return current, nil
}

func (c *Client) requests(ctx context.Context, session, kind string, pending map[string]string) error {
	body, err := c.get(ctx, "/api/session/"+url.PathEscape(session)+"/"+kind)
	if err != nil {
		return err
	}
	var result struct {
		Data []struct {
			ID        string `json:"id"`
			SessionID string `json:"sessionID"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &result) != nil || result.Data == nil || len(result.Data) > 128 {
		return ErrResponse
	}
	for _, request := range result.Data {
		if request.SessionID != session || strings.TrimSpace(request.ID) == "" || len(request.ID) > 256 {
			return ErrAmbiguous
		}
		if pending[request.ID] != "" {
			return ErrAmbiguous
		}
		pending[request.ID] = kind
	}
	return nil
}
