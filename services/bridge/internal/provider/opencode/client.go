package opencode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"regexp"
	"time"
)

var (
	ErrAuthentication = errors.New("OpenCode needs local credentials")
	ErrUnsupported    = errors.New("unsupported OpenCode generation")
	ErrResponse       = errors.New("invalid OpenCode response")
	ErrUnavailable    = errors.New("OpenCode unavailable")
	versionPattern    = regexp.MustCompile(`^([0-9]+)\.[0-9]+\.[0-9]+([-+][a-zA-Z0-9.+-]+)?$`)
)

type Client struct {
	base     string
	password string
	http     *http.Client
}

func NewClient(port uint16, password string) (*Client, error) {
	if port == 0 {
		return nil, ErrUnavailable
	}
	return &Client{
		base:     fmt.Sprintf("http://127.0.0.1:%d", port),
		password: password,
		http: &http.Client{
			Transport:     &http.Transport{MaxIdleConnsPerHost: 1, IdleConnTimeout: 15 * time.Second},
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (c *Client) Close() {
	c.http.CloseIdleConnections()
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return nil, ErrResponse
	}
	req.Header.Set("Accept", "application/json")
	if c.password != "" {
		req.SetBasicAuth("opencode", c.password)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrUnavailable
	}
	defer resp.Body.Close()
	return readJSON(resp)
}

var errMissingRoute = errors.New("OpenCode route unavailable")

func readJSON(resp *http.Response) ([]byte, error) {
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, ErrAuthentication
	case http.StatusNotFound:
		return nil, errMissingRoute
	case http.StatusOK:
	default:
		return nil, ErrUnavailable
	}
	kind, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || kind != "application/json" {
		return nil, ErrResponse
	}
	const maxBytes = 1 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(body) > maxBytes {
		return nil, ErrResponse
	}
	return body, nil
}

type ServerInfo struct {
	Version string `json:"version"`
	PID     int    `json:"pid"`
}

func (c *Client) Probe(ctx context.Context) (ServerInfo, error) {
	body, err := c.get(ctx, "/api/info")
	if errors.Is(err, errMissingRoute) || errors.Is(err, ErrResponse) {
		return c.legacyHealth(ctx)
	}
	if err != nil {
		return ServerInfo{}, err
	}
	var info ServerInfo
	if json.Unmarshal(body, &info) != nil || info.PID <= 0 || !versionPattern.MatchString(info.Version) {
		return ServerInfo{}, ErrResponse
	}
	if info.Version[0:2] != "2." {
		return ServerInfo{}, ErrUnsupported
	}
	return info, nil
}

func (c *Client) legacyHealth(ctx context.Context) (ServerInfo, error) {
	body, err := c.get(ctx, "/global/health")
	if err != nil {
		return ServerInfo{}, err
	}
	var health struct {
		Version string `json:"version"`
		Healthy bool   `json:"healthy"`
	}
	if json.Unmarshal(body, &health) != nil || !health.Healthy || !versionPattern.MatchString(health.Version) {
		return ServerInfo{}, ErrResponse
	}
	if health.Version[0:2] != "1." {
		return ServerInfo{}, ErrUnsupported
	}
	return ServerInfo{Version: health.Version}, nil
}
