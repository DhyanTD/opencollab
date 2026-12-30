package transport

import (
	"encoding/json"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"agent-bridge/internal/protocol"
	"github.com/gorilla/websocket"
)

func TestThreeMissedHeartbeats(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		count := 0
		_, err := waitForAck("g_1", make(chan response), func(beat frame) error {
			count++
			if time.Since(start) != time.Duration(count)*15*time.Second || beat.Generation != "g_1" || beat.Type != "Heartbeat" || beat.Sequence != count {
				t.Fatalf("unexpected heartbeat %d", count)
			}
			return nil
		})
		if !errors.Is(err, protocol.ErrRetry) || count != 2 || time.Since(start) != 45*time.Second {
			t.Fatalf("wrong expiration after %v, beats %d", time.Since(start), count)
		}
	})
}

func TestHeartbeatDoesNotExtendAckBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		replies := make(chan response, 1)
		_, err := waitForAck("g_1", replies, func(beat frame) error {
			data, err := json.Marshal(beat)
			replies <- response{data, err}
			return nil
		})
		if !errors.Is(err, protocol.ErrRetry) || time.Since(start) != time.Minute {
			t.Fatal("acknowledgement deadline not enforced")
		}
	})
}

func TestDelayedAndInvalidResponses(t *testing.T) {
	h := heartbeat{generation: "current", sent: 2, confirmed: 1}
	for _, body := range []string{
		`{"type":"Ack","version":1,"generation":"old"}`,
		`{"type":"Ack","version":2,"generation":"current"}`,
		`{"type":"Conflict","version":1,"generation":"current"}`,
		`{"type":"Heartbeat","version":1,"generation":"current","sequence":1}`,
		`{"type":"Heartbeat","version":1,"generation":"current","sequence":3}`,
		`{"type":"Heartbeat","version":1,"generation":"old","sequence":2}`,
	} {
		if done, err := h.receive([]byte(body)); done || err == nil || errors.Is(err, protocol.ErrRetry) {
			t.Fatal("expected permanent failure")
		}
	}
}

func TestCloseCodes(t *testing.T) {
	for code, retry := range map[int]bool{4001: true, 4002: false, 4003: false, 4004: false, 4005: true, 1006: true, 1008: false} {
		err := connectionError(&websocket.CloseError{Code: code})
		if errors.Is(err, protocol.ErrRetry) != retry {
			t.Errorf("incorrect retry for %d", code)
		}
	}
}
