package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"agent-bridge/internal/protocol"
	"github.com/gorilla/websocket"
)

type proof struct {
	Port       uint16          `json:"port"`
	Credential string          `json:"credential"`
	Event      json.RawMessage `json:"event"`
}

func (p proof) exchange(frame []byte) ([]byte, error) {
	dialer := websocket.Dialer{HandshakeTimeout: 3 * time.Second}
	endpoint := fmt.Sprintf("ws://127.0.0.1:%d/v1/ws/bridge", p.Port)
	headers := http.Header{"Authorization": {"Bearer " + p.Credential}}
	conn, _, err := dialer.Dial(endpoint, headers)
	if err != nil {
		return nil, errors.New("bridge connection failed")
	}
	defer conn.Close()
	conn.SetReadLimit(8192)
	deadline := time.Now().Add(3 * time.Second)
	if err := conn.SetReadDeadline(deadline); err != nil {
		return nil, err
	}
	if err := conn.SetWriteDeadline(deadline); err != nil {
		return nil, err
	}
	if err := conn.WriteMessage(websocket.TextMessage, frame); err != nil {
		return nil, err
	}
	kind, reply, err := conn.ReadMessage()
	if websocket.IsCloseError(err, 4001) {
		return nil, protocol.ErrAckLost
	}
	if err != nil || kind != websocket.TextMessage {
		return nil, errors.New("missing text response")
	}
	return reply, nil
}

func main() {
	var p proof
	err := json.NewDecoder(io.LimitReader(os.Stdin, 8192)).Decode(&p)
	if err != nil || p.Port == 0 || p.Credential == "" {
		fmt.Fprintln(os.Stderr, "invalid transport input")
		os.Exit(1)
	}
	if err := protocol.Deliver(p.Event, p.exchange); err != nil {
		fmt.Fprintln(os.Stderr, "transport proof failed")
		os.Exit(1)
	}
}
