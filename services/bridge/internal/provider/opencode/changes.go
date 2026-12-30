package opencode

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Change struct {
	Type      string `json:"type"`
	ProjectID string `json:"projectId"`
	SessionID string `json:"sessionId,omitempty"`
	RunID     string `json:"runId,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	State     string `json:"state,omitempty"`
	Revision  uint64 `json:"revision,omitempty"`
	Sequence  uint64 `json:"sequence"`
}

type observation struct {
	project   string
	instance  string
	previous  snapshot
	revisions map[string]uint64
	sequence  uint64
	emit      func(Change) error
}

func opaque(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return fmt.Sprintf("oc_%x", sum[:16])
}

func (o *observation) send(change Change) error {
	o.sequence++
	change.Sequence = o.sequence
	change.ProjectID = o.project
	return o.emit(change)
}

func (s status) state() string {
	for _, kind := range s.pending {
		if kind == "permission" {
			return "waiting_approval"
		}
	}
	if len(s.pending) > 0 {
		return "waiting_input"
	}
	if s.active {
		return "running"
	}
	if s.result != "" {
		return s.result
	}
	return "idle"
}

func (o *observation) reconcile(next snapshot) error {
	for _, id := range slices.Sorted(maps.Keys(o.previous)) {
		if _, ok := next[id]; !ok {
			delete(o.revisions, id)
			if err := o.send(Change{Type: "SessionUnavailable", SessionID: o.sessionID(id)}); err != nil {
				return err
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(next)) {
		old, known := o.previous[id]
		current := next[id]
		if !current.active && current.result == "" && (old.active || old.result == "unknown") {
			current.result = "unknown"
			next[id] = current
		}
		if err := o.update(id, known, old, current); err != nil {
			return err
		}
	}
	o.previous = next
	return nil
}

func (o *observation) sessionID(id string) string {
	return opaque(o.project, o.instance, id)
}

func (o *observation) update(id string, known bool, old, current status) error {
	if known && old.active == current.active && old.busy == current.busy && old.result == current.result && maps.Equal(old.pending, current.pending) {
		return nil
	}
	o.revisions[id]++
	change := Change{SessionID: o.sessionID(id), State: current.state(), Revision: o.revisions[id]}
	if current.busy > 0 {
		change.RunID = opaque(change.SessionID, strconv.FormatInt(current.busy, 10))
	}
	if !known {
		change.Type = "SessionDiscovered"
		if err := o.send(change); err != nil {
			return err
		}
	}
	if kind := transition(old, current); kind != "" {
		change.Type = kind
		if err := o.send(change); err != nil {
			return err
		}
	}
	return o.requestChanges(change, old.pending, current.pending)
}

func transition(old, current status) string {
	switch {
	case current.active && (!old.active || current.busy != old.busy):
		return "AgentStarted"
	case current.result == "unknown" && old.active:
		return "RunStateChanged"
	case current.result != "" && current.result != "unknown" && (old.active || current.busy != old.busy || current.result != old.result):
		return "RunFinished"
	default:
		return ""
	}
}

func (o *observation) requestChanges(change Change, old, current map[string]string) error {
	for _, id := range slices.Sorted(maps.Keys(old)) {
		if current[id] != old[id] {
			change.Type = "RequestResolved"
			change.RequestID = opaque(change.SessionID, old[id], id)
			if err := o.send(change); err != nil {
				return err
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(current)) {
		if old[id] != current[id] {
			change.Type = "QuestionOpened"
			if current[id] == "permission" {
				change.Type = "PermissionOpened"
			}
			change.RequestID = opaque(change.SessionID, current[id], id)
			if err := o.send(change); err != nil {
				return err
			}
		}
	}
	return nil
}
