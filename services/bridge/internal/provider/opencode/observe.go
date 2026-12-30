package opencode

import (
	"context"
	"errors"
	"strings"
	"time"

	"agent-bridge/internal/projects"
	"agent-bridge/internal/protocol"
)

func (c *Client) Observe(ctx context.Context, catalog projects.Catalog, project, instance string, emit func(Change) error) error {
	if emit == nil || strings.TrimSpace(instance) == "" || len(instance) > 128 || strings.ContainsRune(instance, 0) {
		return ErrResponse
	}
	bound, err := catalog.Resolve(project)
	if err != nil {
		return err
	}
	o := &observation{project: project, instance: instance, revisions: make(map[string]uint64), emit: emit}
	for attempt := range 4 {
		err = c.follow(ctx, bound, o)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if sendErr := o.send(Change{Type: "ObservationStale"}); sendErr != nil {
			return sendErr
		}
		if attempt == 3 || !transient(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(protocol.RetryDelay(attempt)):
		}
	}
	return err
}

func transient(err error) bool {
	return errors.Is(err, errGap) || errors.Is(err, ErrUnavailable) || errors.Is(err, context.DeadlineExceeded)
}

func (c *Client) follow(ctx context.Context, bound projects.Binding, o *observation) error {
	if _, err := bound.Directory(); err != nil {
		return err
	}
	info, err := c.Probe(ctx)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(info.Version, "2.") {
		return ErrUnsupported
	}
	s, err := c.subscribe(ctx)
	if err != nil {
		return err
	}
	defer s.close()
	if err := c.refresh(s, bound, info, o); err != nil {
		return err
	}
	if err := o.send(Change{Type: "ObservationCurrent"}); err != nil {
		return err
	}
	return c.monitor(s, bound, info, o)
}

func (c *Client) monitor(s *stream, bound projects.Binding, info ServerInfo, o *observation) error {
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return context.Cause(s.ctx)
		case <-s.dirty:
		case <-tick.C:
		}
		if err := c.refresh(s, bound, info, o); err != nil {
			return err
		}
	}
}

func (c *Client) refresh(s *stream, bound projects.Binding, info ServerInfo, o *observation) error {
	for range 8 {
		select {
		case <-s.ctx.Done():
			return context.Cause(s.ctx)
		case <-time.After(20 * time.Millisecond):
		}
		s.changed()
		next, err := c.snapshot(s.ctx, bound, info)
		if cause := context.Cause(s.ctx); cause != nil {
			return cause
		}
		if err != nil {
			return err
		}
		if s.changed() {
			continue
		}
		if err := o.reconcile(next); err != nil {
			return err
		}
		s.scope.Store(&next)
		return nil
	}
	return errGap
}

func (s *stream) changed() bool {
	select {
	case <-s.dirty:
		return true
	default:
		return false
	}
}
