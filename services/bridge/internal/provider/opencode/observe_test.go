package opencode

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
)

type liveFixture struct {
	t        *testing.T
	dir      string
	stream   *io.PipeWriter
	opens    int
	reads    int
	resolved bool
}

func (f *liveFixture) send(data string) {
	io.WriteString(f.stream, "data: "+data+"\n\n")
	io.WriteString(f.stream, ": heartbeat\n\n")
}

func (f *liveFixture) serve(req *http.Request) (*http.Response, error) {
	user, password, _ := req.BasicAuth()
	if req.Method != "GET" || user != "opencode" || password != "fixture" {
		return nil, ErrAuthentication
	}
	if req.URL.Path == "/api/event" {
		if req.Header.Get("Accept") != "text/event-stream" {
			return nil, ErrResponse
		}
		f.opens++
		reader, writer := io.Pipe()
		f.stream = writer
		go io.WriteString(writer, "data: "+connected+"\n\n")
		return sse(reader), nil
	}
	body, err := f.body(req.URL.Path)
	return response(reply{req.URL.Path, 200, body}), err
}

func (f *liveFixture) body(path string) (string, error) {
	switch path {
	case "/api/info":
		return fixture(f.t, "info"), nil
	case "/api/session":
		if f.stream == nil {
			return "", ErrResponse
		}
		return `{"data":[{"id":"ses_second","location":{"directory":"` + f.dir + `"}}],"cursor":{}}`, nil
	case "/api/session/active":
		return fixture(f.t, "active"), nil
	case "/api/session/ses_second/form":
		f.reads++
		if f.reads == 1 {
			f.send(created)
			return `{"data":[]}`, nil
		}
		if !f.resolved {
			return fixture(f.t, "form"), nil
		}
		return `{"data":[]}`, nil
	case "/api/session/ses_second/permission":
		return `{"data":[]}`, nil
	default:
		return "", ErrResponse
	}
}

func (f *liveFixture) interrupt() {
	first := `{"id":"evt_5","type":"session.message.content.updated","durable":{"aggregateID":"ses_second","seq":102,"version":1},"data":{"sessionID":"ses_second"}}`
	f.send(first)
	f.send(first)
	f.send(strings.NewReplacer("102", "104", "evt_5", "evt_7").Replace(first))
}

func TestObservationGap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := liveFixture{t: t, dir: t.TempDir()}
		catalog, id := approved(t, f.dir)
		c, _ := NewClient(1234, "fixture")
		c.http.Transport = roundTrip(f.serve)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var changes []Change
		err := c.Observe(ctx, catalog, id, "local", func(e Change) error {
			changes = append(changes, e)
			switch e.Type {
			case "ObservationCurrent":
				if f.opens == 1 {
					f.interrupt()
				} else {
					f.resolved = true
					f.send(`{"id":"evt_8","type":"form.replied","data":{"sessionID":"ses_second","id":"frm_example"}}`)
				}
			case "RequestResolved":
				cancel()
			}
			return nil
		})
		want := []string{"SessionDiscovered", "AgentStarted", "QuestionOpened", "ObservationCurrent", "ObservationStale", "ObservationCurrent", "RequestResolved"}
		if !errors.Is(err, context.Canceled) || !slices.Equal(types(changes), want) || f.opens != 2 || f.reads != 4 {
			t.Fatalf("opens=%d reads=%d events=%v err=%v", f.opens, f.reads, types(changes), err)
		}
	})
}

func TestRetryBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		catalog, id := approved(t, t.TempDir())
		for code, want := range map[int]int{401: 1, 503: 4} {
			calls := 0
			c, _ := NewClient(1234, "fixture")
			c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
				calls++
				return response(reply{"/api/info", code, ""}), nil
			})
			err := c.Observe(t.Context(), catalog, id, "local", func(Change) error { return nil })
			if err == nil || calls != want {
				t.Fatalf("HTTP %d made %d attempts", code, calls)
			}
		}
	})
}
