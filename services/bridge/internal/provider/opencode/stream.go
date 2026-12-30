package opencode

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"sync/atomic"
	"time"
)

var errGap = errors.New("OpenCode event stream interrupted")

type stream struct {
	ctx   context.Context
	stop  context.CancelCauseFunc
	ready chan struct{}
	dirty chan struct{}
	done  chan struct{}
	scope atomic.Pointer[snapshot]
	last  map[string]cursor
}

type cursor struct {
	seq int64
	id  string
}

type event struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Durable *struct {
		Aggregate string `json:"aggregateID"`
		Seq       *int64 `json:"seq"`
	} `json:"durable"`
	Data struct {
		Session string `json:"sessionID"`
		Form    struct {
			Session string `json:"sessionID"`
		} `json:"form"`
	} `json:"data"`
}

func (c *Client) subscribe(parent context.Context) (*stream, error) {
	ctx, stop := context.WithCancelCause(parent)
	s := &stream{ctx: ctx, stop: stop, ready: make(chan struct{}), dirty: make(chan struct{}, 1),
		done: make(chan struct{}), last: make(map[string]cursor)}
	go func() {
		defer close(s.done)
		stop(c.receive(s))
	}()
	select {
	case <-s.ready:
		return s, nil
	case <-s.done:
		return nil, context.Cause(ctx)
	case <-time.After(10 * time.Second):
		s.close()
		return nil, errGap
	case <-parent.Done():
		s.close()
		return nil, parent.Err()
	}
}

func (s *stream) close() {
	s.stop(context.Canceled)
	<-s.done
}

func (c *Client) receive(s *stream) error {
	req, err := http.NewRequestWithContext(s.ctx, http.MethodGet, c.base+"/api/event", nil)
	if err != nil {
		return ErrResponse
	}
	req.Header.Set("Accept", "text/event-stream")
	if c.password != "" {
		req.SetBasicAuth("opencode", c.password)
	}
	client := http.Client{Transport: c.http.Transport, CheckRedirect: c.http.CheckRedirect}
	resp, err := client.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return ErrAuthentication
	}
	if resp.StatusCode != 200 {
		return ErrUnavailable
	}
	kind, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || kind != "text/event-stream" {
		return ErrResponse
	}
	defer context.AfterFunc(s.ctx, func() { resp.Body.Close() })()
	return s.read(resp.Body)
}

func (s *stream) read(body io.Reader) error {
	const maxFrame = 1 << 20
	lines := bufio.NewScanner(body)
	lines.Buffer(make([]byte, 4096), maxFrame)
	timer := time.AfterFunc(45*time.Second, func() { s.stop(errGap) })
	defer timer.Stop()
	var data bytes.Buffer
	for lines.Scan() {
		line := lines.Bytes()
		if len(line) == 0 {
			if data.Len() > 0 {
				if err := s.accept(data.Bytes()); err != nil {
					return err
				}
				data.Reset()
			}
			timer.Reset(45 * time.Second)
		} else if field, ok := bytes.CutPrefix(line, []byte("data:")); ok {
			if data.Len()+len(field)+1 > maxFrame {
				return errGap
			}
			data.Write(field)
			data.WriteByte('\n')
		}
	}
	return errGap
}

func (s *stream) accept(data []byte) error {
	var e event
	if json.Unmarshal(data, &e) != nil || e.ID == "" || len(e.ID) > 256 || e.Type == "" {
		return errGap
	}
	select {
	case <-s.ready:
		if e.Type == "server.connected" {
			return errGap
		}
	default:
		if e.Type != "server.connected" {
			return errGap
		}
		close(s.ready)
		return nil
	}
	return s.track(e)
}

func (s *stream) track(e event) error {
	id := e.Data.Session
	if e.Type == "form.created" {
		id = e.Data.Form.Session
	}
	if len(id) > 256 {
		return errGap
	}
	if scope := s.scope.Load(); scope != nil {
		if _, known := (*scope)[id]; !known && !membership(e.Type) {
			return nil
		}
	}
	if d := e.Durable; d != nil && id != "" && d.Aggregate == id {
		duplicate, err := s.advance(e, id)
		if err != nil || duplicate {
			return err
		}
	}
	if relevant(e.Type) {
		select {
		case s.dirty <- struct{}{}:
		default:
		}
	}
	return nil
}

func membership(kind string) bool {
	switch kind {
	case "session.created", "session.moved", "session.unarchived", "session.archived", "session.deleted":
		return true
	}
	return false
}

func relevant(kind string) bool {
	switch kind {
	case "session.execution.started", "session.execution.succeeded", "session.execution.failed", "session.execution.interrupted",
		"form.created", "form.replied", "form.cancelled", "permission.asked", "permission.replied":
		return true
	}
	return membership(kind)
}

func (s *stream) advance(e event, id string) (bool, error) {
	seq := e.Durable.Seq
	if seq == nil || *seq < 0 {
		return false, errGap
	}
	if prev, ok := s.last[id]; ok {
		if *seq < prev.seq || (*seq == prev.seq && e.ID == prev.id) {
			return true, nil
		}
		if *seq != prev.seq+1 {
			return false, errGap
		}
	}
	s.last[id] = cursor{*seq, e.ID}
	if len(s.last) > 1024 {
		return false, errGap
	}
	return false, nil
}
