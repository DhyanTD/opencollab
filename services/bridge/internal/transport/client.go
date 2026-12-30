package transport

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"agent-bridge/internal/protocol"
	"github.com/gorilla/websocket"
)

const timeout = 3 * time.Second
const interval = 15 * time.Second

type Client struct {
	Port       uint16
	Credential string
}

type frame struct {
	Type        string          `json:"type"`
	Version     int             `json:"version,omitempty"`
	MachineID   string          `json:"machineId,omitempty"`
	Versions    []int           `json:"versions,omitempty"`
	Generation  string          `json:"generation,omitempty"`
	HeartbeatMs int64           `json:"heartbeatMs,omitempty"`
	Sequence    int             `json:"sequence,omitempty"`
	Event       json.RawMessage `json:"event,omitempty"`
}

func (c Client) Exchange(machine string, event []byte) ([]byte, error) {
	return c.exchange(websocket.Dialer{HandshakeTimeout: timeout}, machine, event)
}

func (c Client) exchange(dialer websocket.Dialer, machine string, event []byte) ([]byte, error) {
	endpoint := fmt.Sprintf("ws://127.0.0.1:%d/v1/ws/bridge", c.Port)
	headers := http.Header{"Authorization": {"Bearer " + c.Credential}}
	conn, response, err := dialer.Dial(endpoint, headers)
	if err != nil {
		if response != nil && response.StatusCode < 500 {
			return nil, errors.New("upgrade refused")
		}
		return nil, protocol.ErrRetry
	}
	defer conn.Close()
	return deliver(conn, machine, event)
}

func write(conn *websocket.Conn, f frame) error {
	if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		return protocol.ErrRetry
	}
	if err := conn.WriteJSON(f); err != nil {
		return connectionError(err)
	}
	return nil
}

func connectionError(err error) error {
	var network net.Error
	if errors.As(err, &network) || websocket.IsCloseError(err, 4001, 4005,
		websocket.CloseGoingAway, websocket.CloseAbnormalClosure,
		websocket.CloseServiceRestart, websocket.CloseTryAgainLater) {
		return protocol.ErrRetry
	}
	return errors.New("connection rejected")
}

func read(conn *websocket.Conn) ([]byte, error) {
	kind, data, err := conn.ReadMessage()
	if err != nil {
		return nil, connectionError(err)
	}
	if kind != websocket.TextMessage {
		return nil, errors.New("expected text frame")
	}
	return data, nil
}

func negotiate(conn *websocket.Conn, machine string) (string, error) {
	conn.SetReadLimit(8192)
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return "", protocol.ErrRetry
	}
	if err := write(conn, frame{Type: "Hello", MachineID: machine, Versions: []int{1}}); err != nil {
		return "", err
	}
	body, err := read(conn)
	if err != nil {
		return "", err
	}
	var ready frame
	if json.Unmarshal(body, &ready) != nil || ready.Type != "Ready" || ready.Version != 1 ||
		ready.Generation == "" || ready.HeartbeatMs != interval.Milliseconds() {
		return "", errors.New("incompatible Ready")
	}
	return ready.Generation, conn.SetReadDeadline(time.Time{})
}

func deliver(conn *websocket.Conn, machine string, event []byte) ([]byte, error) {
	generation, err := negotiate(conn, machine)
	if err != nil {
		return nil, err
	}
	if err := write(conn, frame{Type: "Event", Version: 1, Generation: generation, Event: event}); err != nil {
		return nil, err
	}
	stop := make(chan struct{})
	defer close(stop)
	replies := make(chan response)
	go listen(conn, replies, stop)
	return waitForAck(generation, replies, func(beat frame) error { return write(conn, beat) })
}
