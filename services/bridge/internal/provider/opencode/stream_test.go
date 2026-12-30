package opencode

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const connected = `{"id":"evt_1","type":"server.connected","data":{}}`
const created = `{"id":"evt_2","type":"form.created","data":{"form":{"sessionID":"ses_second","id":"frm_example"}}}`

func testStream(t *testing.T) *stream {
	t.Helper()
	ctx, stop := context.WithCancelCause(t.Context())
	t.Cleanup(func() { stop(context.Canceled) })
	s := &stream{ctx: ctx, stop: stop, ready: make(chan struct{}), dirty: make(chan struct{}, 1), last: map[string]cursor{}}
	s.scope.Store(&snapshot{"ses_second": {active: true}})
	return s
}

func TestBurstAndChildCompletion(t *testing.T) {
	s := testStream(t)
	if err := s.accept([]byte(connected)); err != nil {
		t.Fatal(err)
	}
	noise := []byte(`{"id":"evt_3","type":"session.message.delta","data":{"sessionID":"ses_second","delta":"private"}}`)
	for range 4096 {
		if err := s.accept(noise); err != nil {
			t.Fatal(err)
		}
	}
	child := []byte(`{"id":"evt_4","type":"session.execution.succeeded","data":{"sessionID":"child","parentID":"ses_second"}}`)
	if s.accept(child) != nil || s.changed() {
		t.Fatal("noise or child affected parent")
	}
	for range 512 {
		if err := s.accept([]byte(created)); err != nil {
			t.Fatal(err)
		}
	}
	if !s.changed() || s.changed() {
		t.Fatal("expected one pending reconciliation")
	}
}

func TestFraming(t *testing.T) {
	s := testStream(t)
	input := ": heartbeat\r\n\r\ndata: " + connected + "\r\n\r\ndata: " + strings.Replace(created, ",", ",\r\ndata: ", 1) + "\r\n\r\n"
	if s.read(strings.NewReader(input)) != errGap || !s.changed() {
		t.Fatal("expected multiline event followed by disconnect")
	}
	for _, invalid := range []string{"data: " + created + "\n\n", "data: {}\n\n", "data: " + strings.Repeat("x", 1<<20) + "\n\n"} {
		bad := testStream(t)
		if bad.read(strings.NewReader(invalid)) != errGap || bad.changed() {
			t.Fatal("accepted invalid SSE frame")
		}
	}
}

func sse(body io.ReadCloser) *http.Response {
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream; charset=utf-8"}}, Body: body}
}

func TestStreamSilence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, _ := NewClient(1234, "")
		r, w := io.Pipe()
		c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
			go io.WriteString(w, "data: "+connected+"\n\n")
			return sse(r), nil
		})
		s, err := c.subscribe(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer s.close()
		time.Sleep(30 * time.Second)
		io.WriteString(w, ": heartbeat\n\n")
		synctest.Wait()
		time.Sleep(44 * time.Second)
		if s.ctx.Err() != nil {
			t.Fatal("heartbeat ignored")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if context.Cause(s.ctx) != errGap {
			t.Fatal("silent stream still current")
		}
	})
}

func TestStreamStatus(t *testing.T) {
	for status, want := range map[int]error{401: ErrAuthentication, 403: ErrAuthentication, 200: ErrResponse, 503: ErrUnavailable} {
		c := mockClient(t, reply{"/api/event", status, "<html>"})
		if _, err := c.subscribe(t.Context()); err != want {
			t.Fatalf("HTTP %d got %v", status, err)
		}
	}
}
