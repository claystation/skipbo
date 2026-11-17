package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/claystation/skipbo/internal/protocol"
)

// echoHub answers every message with an error carrying the message type.
type echoHub struct{ closed chan struct{} }

func newEchoHub() *echoHub { return &echoHub{closed: make(chan struct{}, 8)} }

func (h *echoHub) Connect(s Sender) Session { return echoSession{s, h} }

type echoSession struct {
	s Sender
	h *echoHub
}

func (e echoSession) Handle(m protocol.ClientMessage) {
	e.s.Send(protocol.NewError("echo", m.Type))
}
func (e echoSession) Close() { e.h.closed <- struct{}{} }

func testConfig() Config {
	cfg := DefaultConfig()
	cfg.PingInterval = 20 * time.Millisecond
	cfg.PongTimeout = 300 * time.Millisecond
	return cfg
}

func startServer(t *testing.T, cfg Config, hub Hub) (*Server, string) {
	t.Helper()
	app := New(cfg, hub, fstest.MapFS{}, slog.New(slog.DiscardHandler))
	ts := httptest.NewServer(app)
	t.Cleanup(ts.Close)
	return app, "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
}

func dial(t *testing.T, url string, header http.Header) (*websocket.Conn, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	if err == nil {
		t.Cleanup(func() { _ = c.CloseNow() })
	}
	return c, err
}

func readJSON(t *testing.T, c *websocket.Conn) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, data, err := c.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("bad JSON %q: %v", data, err)
	}
	return m
}

func write(t *testing.T, c *websocket.Conn, typ websocket.MessageType, s string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Write(ctx, typ, []byte(s)); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestClientExchangesMessages(t *testing.T) {
	_, url := startServer(t, testConfig(), newEchoHub())
	c, err := dial(t, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m := readJSON(t, c); m["type"] != "hello" || m["version"] != float64(protocol.Version) {
		t.Fatalf("first message = %v, want hello", m)
	}

	write(t, c, websocket.MessageText, `{"type":"start_game"}`)
	if m := readJSON(t, c); m["code"] != "echo" || m["msg"] != "start_game" {
		t.Fatalf("reply = %v", m)
	}

	// A malformed message gets an error and the connection stays usable.
	write(t, c, websocket.MessageText, `{"type":"nope"}`)
	if m := readJSON(t, c); m["type"] != "error" || m["code"] != protocol.ErrBadRequest {
		t.Fatalf("reply to bad message = %v", m)
	}
	write(t, c, websocket.MessageText, `{"type":"leave"}`)
	if m := readJSON(t, c); m["msg"] != "leave" {
		t.Fatalf("reply = %v", m)
	}
}

func TestNoRoomsHubRefuses(t *testing.T) {
	_, url := startServer(t, testConfig(), NoRooms())
	c, _ := dial(t, url, nil)
	readJSON(t, c) // hello
	write(t, c, websocket.MessageText, `{"type":"create_room","name":"Ada"}`)
	if m := readJSON(t, c); m["code"] != protocol.ErrServerBusy {
		t.Fatalf("reply = %v", m)
	}
}

func TestBinaryFramesAreRejected(t *testing.T) {
	_, url := startServer(t, testConfig(), newEchoHub())
	c, _ := dial(t, url, nil)
	readJSON(t, c)
	write(t, c, websocket.MessageBinary, "x")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _, err := c.Read(ctx)
	if websocket.CloseStatus(err) != websocket.StatusUnsupportedData {
		t.Fatalf("read error = %v, want close with unsupported data", err)
	}
}

// A client that never reads cannot answer pings, so the server must drop it.
func TestHeartbeatDropsUnresponsiveClient(t *testing.T) {
	hub := newEchoHub()
	_, url := startServer(t, testConfig(), hub)
	if _, err := dial(t, url, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-hub.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("unresponsive client was never dropped")
	}
}

func TestHeartbeatKeepsResponsiveClient(t *testing.T) {
	hub := newEchoHub()
	_, url := startServer(t, testConfig(), hub)
	c, _ := dial(t, url, nil)
	readJSON(t, c)
	// A client that keeps reading answers pings; it must survive many intervals.
	// (Cancelling a Read closes the connection, so read in the background.)
	go func() { _, _, _ = c.Read(context.Background()) }()
	select {
	case <-hub.closed:
		t.Fatal("responsive client was dropped")
	case <-time.After(300 * time.Millisecond):
	}
}

func TestOriginCheck(t *testing.T) {
	cfg := testConfig()
	cfg.AllowedOrigins = []string{"play.example.com"}
	_, url := startServer(t, cfg, newEchoHub())

	for origin, ok := range map[string]bool{
		"https://play.example.com": true,
		"https://evil.example.com": false,
		"":                         true, // non-browser clients send no Origin
	} {
		h := http.Header{}
		if origin != "" {
			h.Set("Origin", origin)
		}
		_, err := dial(t, url, h)
		if (err == nil) != ok {
			t.Errorf("origin %q: err = %v, want allowed=%v", origin, err, ok)
		}
	}
}

func TestSameOriginAllowedByDefault(t *testing.T) {
	_, url := startServer(t, testConfig(), newEchoHub())
	host := strings.TrimSuffix(strings.TrimPrefix(url, "ws://"), "/ws")
	if _, err := dial(t, url, http.Header{"Origin": {"http://" + host}}); err != nil {
		t.Fatalf("same-origin dial: %v", err)
	}
}

func TestShutdownClosesConnections(t *testing.T) {
	hub := newEchoHub()
	app, url := startServer(t, testConfig(), hub)
	c, _ := dial(t, url, nil)
	readJSON(t, c)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() { _, _, _ = c.Read(ctx) }() // let the client process the close frame
	if err := app.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-hub.closed:
	default:
		t.Fatal("session was not closed")
	}
	// New connections are refused (or closed at once) after shutdown.
	if c, err := dial(t, url, nil); err == nil {
		rctx, rcancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer rcancel()
		_, _, err := c.Read(rctx)
		if err == nil || rctx.Err() != nil {
			t.Fatalf("connection stayed open after shutdown: %v", err)
		}
	}
}

func TestZeroConfigGetsDefaults(t *testing.T) {
	_, url := startServer(t, Config{}, newEchoHub())
	c, err := dial(t, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	readJSON(t, c)
	write(t, c, websocket.MessageText, `{"type":"leave"}`)
	if m := readJSON(t, c); m["msg"] != "leave" {
		t.Fatalf("reply = %v", m)
	}
}
