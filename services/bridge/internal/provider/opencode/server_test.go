package opencode

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"testing"
	"time"
)

type disposableServer struct {
	port     uint16
	password string
	pid      int
	stop     context.CancelFunc
	done     chan struct{}
}

func isolatedEnv(home, password string) []string {
	env := []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + home, "TMPDIR=" + home,
		"OPENCODE_PASSWORD=" + password, "OPENCODE_DISABLE_AUTOUPDATE=1",
		"OPENCODE_DISABLE_MODELS_FETCH=1", "OPENCODE_DISABLE_PROJECT_CONFIG=1",
		"OPENCODE_DISABLE_CLAUDE_CODE=1", "OPENCODE_DISABLE_FILEWATCHER=1",
	}
	for _, name := range []string{"DATA", "CACHE", "CONFIG", "STATE"} {
		env = append(env, "XDG_"+name+"_HOME="+filepath.Join(home, name))
	}
	return env
}

func startDisposable(t *testing.T, home string) *disposableServer {
	t.Helper()
	s, err := launchIsolated(t.Context(), home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	return s
}

func launchIsolated(parent context.Context, home string) (*disposableServer, error) {
	ctx, cancel := context.WithCancel(parent)
	s := &disposableServer{password: rand.Text(), stop: cancel, done: make(chan struct{})}
	cmd := exec.CommandContext(ctx, "opencode", "serve", "--hostname=127.0.0.1", "--port=0")
	cmd.Dir, cmd.Env = home, isolatedEnv(home, s.password)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 3 * time.Second
	stdout, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		cancel()
		return nil, errors.New("cannot start disposable opencode serve")
	}
	s.pid = cmd.Process.Pid
	ready := make(chan uint16, 1)
	go func() {
		readPort(stdout, ready)
		cmd.Wait()
		close(s.done)
	}()
	select {
	case s.port = <-ready:
		return s, nil
	case <-s.done:
		cancel()
		return nil, errors.New("opencode exited before loopback readiness")
	case <-time.After(15 * time.Second):
		s.close()
		return nil, errors.New("opencode loopback readiness timed out")
	}
}

func readPort(stdout io.Reader, ready chan<- uint16) {
	pattern := regexp.MustCompile(`server listening on http://127\.0\.0\.1:([0-9]+)/?\s*$`)
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		match := pattern.FindStringSubmatch(scanner.Text())
		if match == nil {
			continue
		}
		port, err := strconv.ParseUint(match[1], 10, 16)
		if err == nil && port > 0 {
			ready <- uint16(port)
			break
		}
	}
	io.Copy(io.Discard, stdout)
}

func (s *disposableServer) close() {
	s.stop()
	<-s.done
}

func (s *disposableServer) connect(t *testing.T) *Client {
	t.Helper()
	anonymous, err := NewClient(s.port, "")
	if err != nil {
		t.Fatal(err)
	}
	defer anonymous.Close()
	if _, err := anonymous.Probe(t.Context()); !errors.Is(err, ErrAuthentication) {
		t.Fatal("expected authentication challenge before seeding")
	}
	c, err := NewClient(s.port, s.password)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	info, err := c.Probe(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if info.PID != s.pid {
		t.Fatal("running server differs from disposable child")
	}
	return c
}
