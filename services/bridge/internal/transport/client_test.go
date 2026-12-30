package transport

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"

	"agent-bridge/internal/protocol"
	"github.com/gorilla/websocket"
)

type pipeWriter struct {
	*httptest.ResponseRecorder
	conn   net.Conn
	reader *bufio.Reader
}

func (p pipeWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return p.conn, bufio.NewReadWriter(p.reader, bufio.NewWriter(p.conn)), nil
}

func serve(conn net.Conn, handler func(*websocket.Conn) error) error {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	reader := bufio.NewReader(conn)
	request, err := http.ReadRequest(reader)
	if err != nil {
		return err
	}
	if request.URL.Path != "/v1/ws/bridge" || request.Header.Get("Authorization") != "Bearer test" {
		return errors.New("wrong upgrade request")
	}
	if handler == nil {
		_, err = conn.Write([]byte("HTTP/1.1 401 Unauthorized\r\nContent-Length: 0\r\n\r\n"))
		return err
	}
	upgrader := websocket.Upgrader{}
	writer := pipeWriter{httptest.NewRecorder(), conn, reader}
	ws, err := upgrader.Upgrade(writer, request, nil)
	if err != nil {
		return err
	}
	return handler(ws)
}

func roundTrip(t *testing.T, handler func(*websocket.Conn) error) ([]byte, error) {
	t.Helper()
	left, right := net.Pipe()
	result := make(chan error, 1)
	go func() { result <- serve(right, handler) }()
	dialer := websocket.Dialer{HandshakeTimeout: time.Second, NetDial: func(string, string) (net.Conn, error) { return left, nil }}
	client := Client{Port: 1, Credential: "test"}
	data, err := client.exchange(dialer, "m_1", []byte(`{"eventId":"evt_1"}`))
	if serverErr := <-result; serverErr != nil {
		t.Fatal(serverErr)
	}
	return data, err
}

func TestUpgradeAndExchange(t *testing.T) {
	body, err := os.ReadFile("../../../../packages/event-schema/fixtures/v1/connection.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures map[string]json.RawMessage
	if err = json.Unmarshal(body, &fixtures); err != nil {
		t.Fatal(err)
	}
	data, err := roundTrip(t, func(conn *websocket.Conn) error {
		var hello, want, event frame
		if err := conn.ReadJSON(&hello); err != nil {
			return err
		}
		if json.Unmarshal(fixtures["hello"], &want) != nil || !reflect.DeepEqual(hello, want) {
			return errors.New("unexpected Hello")
		}
		if err := conn.WriteMessage(websocket.TextMessage, fixtures["ready"]); err != nil {
			return err
		}
		if err := conn.ReadJSON(&event); err != nil {
			return err
		}
		if event.Type != "Event" || event.Version != 1 || event.Generation != "g_1" || string(event.Event) != `{"eventId":"evt_1"}` {
			return errors.New("wrong envelope")
		}
		return conn.WriteMessage(websocket.TextMessage, fixtures["ack"])
	})
	if err != nil || string(data) != string(fixtures["ack"]) {
		t.Fatalf("missing acknowledgement: %v", err)
	}
}

func TestHandshakeRejections(t *testing.T) {
	incompatible := func(conn *websocket.Conn) error {
		if _, _, err := conn.ReadMessage(); err != nil {
			return err
		}
		return conn.WriteJSON(frame{Type: "Ready", Generation: "bad", Version: 2, HeartbeatMs: 15000})
	}
	for _, handler := range []func(*websocket.Conn) error{nil, incompatible} {
		if _, err := roundTrip(t, handler); err == nil || errors.Is(err, protocol.ErrRetry) {
			t.Fatal("handshake rejection should stop delivery")
		}
	}
}
