package protocol

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"regexp"
	"time"
)

type Start struct {
	Version    int    `json:"version"`
	Type       string `json:"type"`
	EventID    string `json:"eventId"`
	MachineID  string `json:"machineId"`
	ProjectID  string `json:"projectId"`
	SessionID  string `json:"sessionId"`
	RunID      string `json:"runId"`
	StreamID   string `json:"streamId"`
	Sequence   int64  `json:"sequence"`
	OccurredAt string `json:"occurredAt"`
	Payload    struct {
		State string `json:"state"`
	} `json:"payload"`
}

var id = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func (s Start) valid() bool {
	if s.Version != 1 || s.Type != "AgentStarted" || s.Payload.State != "running" {
		return false
	}
	for _, value := range []string{s.EventID, s.MachineID, s.ProjectID, s.SessionID, s.RunID, s.StreamID} {
		if !id.MatchString(value) {
			return false
		}
	}
	const layout = "2006-01-02T15:04:05Z"
	stamp, err := time.Parse(layout, s.OccurredAt)
	return err == nil && stamp.Format(layout) == s.OccurredAt && s.Sequence > 0 && s.Sequence <= 1<<53-1
}

type ack struct {
	Version  int    `json:"version"`
	Type     string `json:"type"`
	EventID  string `json:"eventId"`
	StreamID string `json:"streamId"`
	Through  int64  `json:"through"`
}

var ErrRetry = errors.New("temporary connection failure")

func RetryDelay(attempt int) time.Duration {
	limit := (250 * time.Millisecond) << attempt
	return limit/2 + rand.N(limit/2)
}

func Deliver(frame []byte, exchange func(string, []byte) ([]byte, error)) error {
	var event Start
	if json.Unmarshal(frame, &event) != nil || !event.valid() {
		return errors.New("invalid start event")
	}
	var reply []byte
	for attempt := range 4 {
		var err error
		reply, err = exchange(event.MachineID, frame)
		if err == nil {
			break
		}
		if attempt == 3 || !errors.Is(err, ErrRetry) {
			return err
		}
		time.Sleep(RetryDelay(attempt))
	}
	var got ack
	expected := ack{1, "Ack", event.EventID, event.StreamID, event.Sequence}
	if json.Unmarshal(reply, &got) != nil || got != expected {
		return errors.New("invalid acknowledgement")
	}
	return nil
}
