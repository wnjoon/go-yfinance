package live

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const reconnectTestTimeout = 5 * time.Second

type serverMsg struct {
	conn int
	text string
}

// flakyServer accepts websocket connections, forwards every client message to
// msgs, and lets the test decide per connection attempt whether to refuse the
// upgrade (HTTP 503) or to drop the connection right after the first message.
type flakyServer struct {
	*httptest.Server
	attempts atomic.Int32
	msgs     chan serverMsg
}

func newFlakyServer(t *testing.T, refuse func(attempt int) bool, dropAfterFirst func(attempt int) bool) *flakyServer {
	t.Helper()
	fs := &flakyServer{msgs: make(chan serverMsg, 256)}
	fs.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := int(fs.attempts.Add(1))
		if refuse != nil && refuse(attempt) {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		first := true
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			select {
			case fs.msgs <- serverMsg{conn: attempt, text: string(data)}:
			default:
			}
			if first && dropAfterFirst != nil && dropAfterFirst(attempt) {
				return
			}
			first = false
		}
	}))
	t.Cleanup(fs.Close)
	return fs
}

func (fs *flakyServer) wsURL() string { return "ws" + strings.TrimPrefix(fs.URL, "http") }

func (fs *flakyServer) waitMsg(t *testing.T, match func(serverMsg) bool) serverMsg {
	t.Helper()
	timeout := time.After(reconnectTestTimeout)
	for {
		select {
		case m := <-fs.msgs:
			if match(m) {
				return m
			}
		case <-timeout:
			t.Fatal("timed out waiting for server message")
		}
	}
}

type errCollector struct {
	mu   sync.Mutex
	errs []error
	ch   chan struct{}
}

func newErrCollector() *errCollector { return &errCollector{ch: make(chan struct{}, 256)} }

func (c *errCollector) handle(err error) {
	c.mu.Lock()
	c.errs = append(c.errs, err)
	c.mu.Unlock()
	select {
	case c.ch <- struct{}{}:
	default:
	}
}

func (c *errCollector) snapshot() []error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]error(nil), c.errs...)
}

func startListen(ws *WebSocket) chan error {
	done := make(chan error, 1)
	go func() { done <- ws.Listen(nil) }()
	return done
}

func requireListenReturnsNil(t *testing.T, done chan error, within time.Duration) {
	t.Helper()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Listen() = %v, want nil", err)
		}
	case <-time.After(within):
		t.Fatalf("Listen() did not return within %v", within)
	}
}

func TestListenReconnectsAndResubscribesAfterServerClose(t *testing.T) {
	fs := newFlakyServer(t, nil, func(attempt int) bool { return attempt == 1 })
	ws, err := New(WithURL(fs.wsURL()), WithReconnectDelay(10*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.Subscribe([]string{"AAPL"}); err != nil {
		t.Fatal(err)
	}
	done := startListen(ws)

	fs.waitMsg(t, func(m serverMsg) bool { return m.conn == 1 && strings.Contains(m.text, "AAPL") })
	fs.waitMsg(t, func(m serverMsg) bool { return m.conn == 2 && strings.Contains(m.text, "AAPL") })

	if err := ws.Close(); err != nil {
		t.Fatal(err)
	}
	requireListenReturnsNil(t, done, reconnectTestTimeout)
}

func TestListenSurvivesFailedRedialsAndResumes(t *testing.T) {
	// Attempt 1 connects then drops; attempts 2-4 are refused; 5 succeeds.
	fs := newFlakyServer(t,
		func(attempt int) bool { return attempt >= 2 && attempt <= 4 },
		func(attempt int) bool { return attempt == 1 })
	errs := newErrCollector()
	ws, err := New(
		WithURL(fs.wsURL()),
		WithReconnectDelay(10*time.Millisecond),
		WithErrorHandler(errs.handle),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.Subscribe([]string{"MSFT"}); err != nil {
		t.Fatal(err)
	}
	done := startListen(ws)

	fs.waitMsg(t, func(m serverMsg) bool { return m.conn == 5 && strings.Contains(m.text, "MSFT") })

	select {
	case err := <-done:
		t.Fatalf("Listen() returned early: %v", err)
	default:
	}
	var dialErrs int
	for _, e := range errs.snapshot() {
		if strings.Contains(e.Error(), "failed to connect") {
			dialErrs++
		}
	}
	if dialErrs != 3 {
		t.Fatalf("error handler got %d dial failures, want 3 (all errors: %v)", dialErrs, errs.snapshot())
	}

	if err := ws.Close(); err != nil {
		t.Fatal(err)
	}
	requireListenReturnsNil(t, done, reconnectTestTimeout)
}

func TestCloseInterruptsRetryWait(t *testing.T) {
	// First connection drops; every redial is refused.
	fs := newFlakyServer(t,
		func(attempt int) bool { return attempt > 1 },
		func(attempt int) bool { return attempt == 1 })
	errs := newErrCollector()
	ws, err := New(
		WithURL(fs.wsURL()),
		WithReconnectDelay(time.Second),
		WithErrorHandler(errs.handle),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.Subscribe([]string{"AAPL"}); err != nil {
		t.Fatal(err)
	}
	done := startListen(ws)

	// Wait for the read error and the first failed redial; Listen is then in
	// the (1s) retry wait.
	for i := 0; i < 2; i++ {
		select {
		case <-errs.ch:
		case <-time.After(reconnectTestTimeout):
			t.Fatal("timed out waiting for error handler")
		}
	}
	start := time.Now()
	if err := ws.Close(); err != nil {
		t.Fatal(err)
	}
	requireListenReturnsNil(t, done, reconnectTestTimeout)
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("Close() took %v to stop the retry loop, want prompt", elapsed)
	}
}

func TestHeartbeatContinuesAfterReconnect(t *testing.T) {
	fs := newFlakyServer(t, nil, func(attempt int) bool { return attempt == 1 })
	ws, err := New(
		WithURL(fs.wsURL()),
		WithReconnectDelay(10*time.Millisecond),
		WithHeartbeatInterval(20*time.Millisecond),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.Subscribe([]string{"AAPL"}); err != nil {
		t.Fatal(err)
	}
	done := startListen(ws)

	// One resubscribe plus at least two heartbeats on the second connection.
	for i := 0; i < 3; i++ {
		fs.waitMsg(t, func(m serverMsg) bool { return m.conn == 2 && strings.Contains(m.text, "AAPL") })
	}

	if err := ws.Close(); err != nil {
		t.Fatal(err)
	}
	requireListenReturnsNil(t, done, reconnectTestTimeout)
}
