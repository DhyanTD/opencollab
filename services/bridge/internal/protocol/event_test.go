package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

type sample struct {
	Name  string
	Patch map[string]json.RawMessage
	Omit  string
	Valid bool
}

func fixture(t *testing.T, file string) []byte {
	t.Helper()
	body, err := os.ReadFile("../../../../packages/event-schema/fixtures/v1/" + file)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestFixtures(t *testing.T) {
	var cases []sample
	var original map[string]json.RawMessage
	if err := json.Unmarshal(fixture(t, "cases.json"), &cases); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(fixture(t, "started.json"), &original); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			fields := maps.Clone(original)
			maps.Copy(fields, c.Patch)
			delete(fields, c.Omit)
			frame, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			var event Start
			valid := json.Unmarshal(frame, &event) == nil && event.valid()
			if valid != c.Valid {
				t.Errorf("valid = %t, want %t", valid, c.Valid)
			}
		})
	}
}

func TestReplay(t *testing.T) {
	frame := fixture(t, "started.json")
	calls := 0
	err := Deliver(frame, func(machine string, body []byte) ([]byte, error) {
		calls++
		if machine != "m_1" || !bytes.Equal(body, frame) {
			t.Fatal("event changed")
		}
		if calls == 1 {
			return nil, ErrRetry
		}
		return []byte(`{"version":1,"type":"Ack","eventId":"evt_1","streamId":"A_1","through":1}`), nil
	})
	if err != nil || calls != 2 {
		t.Fatalf("calls = %d, error = %v", calls, err)
	}
}

func TestRejectMalformed(t *testing.T) {
	err := Deliver(fixture(t, "malformed.txt"), func(string, []byte) ([]byte, error) {
		t.Fatal("malformed input sent")
		return nil, nil
	})
	if err == nil {
		t.Fatal("accepted malformed event")
	}
}

func TestRetryBudget(t *testing.T) {
	frame := fixture(t, "started.json")
	synctest.Test(t, func(t *testing.T) {
		var attempts []time.Time
		err := Deliver(frame, func(string, []byte) ([]byte, error) {
			attempts = append(attempts, time.Now())
			return nil, ErrRetry
		})
		if len(attempts) != 4 || !errors.Is(err, ErrRetry) {
			t.Fatal("expected four attempts")
		}
		for i, limit := range []time.Duration{250 * time.Millisecond, 500 * time.Millisecond, time.Second} {
			delay := attempts[i+1].Sub(attempts[i])
			if delay < limit/2 || delay > limit {
				t.Errorf("delay %v outside jitter window", delay)
			}
		}
	})
}

func TestPermanentFailure(t *testing.T) {
	attempts := 0
	err := Deliver(fixture(t, "started.json"), func(string, []byte) ([]byte, error) {
		attempts++
		return nil, errors.New("permanent")
	})
	if err == nil || attempts != 1 {
		t.Fatal("unexpected retry")
	}
}

func TestWrongAck(t *testing.T) {
	err := Deliver(fixture(t, "started.json"), func(string, []byte) ([]byte, error) {
		return []byte(`{"version":1,"type":"Ack","eventId":"evt_1","streamId":"B_1","through":1}`), nil
	})
	if err == nil {
		t.Fatal("accepted another stream")
	}
}
