package transport

import (
	"encoding/json"
	"errors"
	"time"

	"agent-bridge/internal/protocol"
	"github.com/gorilla/websocket"
)

type response struct {
	data []byte
	err  error
}

func listen(conn *websocket.Conn, replies chan<- response, stop <-chan struct{}) {
	for {
		data, err := read(conn)
		select {
		case <-stop:
			return
		case replies <- response{data, err}:
		}
		if err != nil {
			return
		}
	}
}

type heartbeat struct {
	generation string
	sent       int
	confirmed  int
	last       time.Time
}

func (h *heartbeat) receive(body []byte) (bool, error) {
	var reply frame
	if json.Unmarshal(body, &reply) != nil || reply.Version != 1 || reply.Generation != h.generation {
		return false, errors.New("invalid response generation or version")
	}
	switch reply.Type {
	case "Ack":
		return true, nil
	case "Heartbeat":
		if reply.Sequence <= h.confirmed || reply.Sequence > h.sent {
			return false, errors.New("invalid heartbeat")
		}
		h.confirmed = reply.Sequence
		h.last = time.Now()
		return false, nil
	default:
		return false, errors.New("delivery rejected")
	}
}

func (h *heartbeat) tick(send func(frame) error) error {
	if time.Since(h.last) >= 3*interval {
		return protocol.ErrRetry
	}
	h.sent++
	return send(frame{Type: "Heartbeat", Version: 1, Generation: h.generation, Sequence: h.sent})
}

func (h *heartbeat) accept(reply response) (bool, error) {
	if reply.err != nil {
		return false, reply.err
	}
	if time.Since(h.last) >= 3*interval {
		return false, protocol.ErrRetry
	}
	return h.receive(reply.data)
}

func waitForAck(generation string, replies <-chan response, send func(frame) error) ([]byte, error) {
	h := heartbeat{generation: generation, last: time.Now()}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	deadline := time.NewTimer(4 * interval)
	defer deadline.Stop()
	stale := time.NewTimer(3 * interval)
	defer stale.Stop()
	for {
		select {
		case <-deadline.C:
			return nil, protocol.ErrRetry
		case <-stale.C:
			return nil, protocol.ErrRetry
		case <-ticker.C:
			if err := h.tick(send); err != nil {
				return nil, err
			}
		case reply := <-replies:
			done, err := h.accept(reply)
			if err != nil {
				return nil, err
			}
			if done {
				return reply.data, nil
			}
			stale.Reset(3 * interval)
		}
	}
}
