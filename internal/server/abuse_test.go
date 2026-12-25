package server

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/claystation/skipbo/internal/protocol"
)

func readCloseStatus(t *testing.T, c *websocket.Conn) websocket.StatusCode {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		if _, _, err := c.Read(ctx); err != nil {
			return websocket.CloseStatus(err)
		}
	}
}

// dialExpectStatus checks that the WebSocket upgrade is refused with the given HTTP status.
func dialExpectStatus(t *testing.T, url string, header http.Header, want int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, resp, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	if err == nil || resp == nil || resp.StatusCode != want {
		t.Fatalf("dial: err %v, resp %v; want HTTP %d", err, resp, want)
	}
}

func TestOversizedMessageClosesConnection(t *testing.T) {
	_, url := startServer(t, testConfig(), newEchoHub())
	c, _ := dial(t, url, nil)
	readJSON(t, c)
	write(t, c, websocket.MessageText, `{"type":"create_room","name":"`+strings.Repeat("A", 1<<20)+`"}`)
	if got := readCloseStatus(t, c); got != websocket.StatusMessageTooBig {
		t.Fatalf("close status = %d, want message too big", got)
	}
}

func TestFloodIsRateLimitedThenDropped(t *testing.T) {
	cfg := testConfig()
	cfg.RatePerSecond, cfg.RateBurst = 1, 3
	hub := newEchoHub()
	_, url := startServer(t, cfg, hub)
	c, _ := dial(t, url, nil)
	readJSON(t, c)

	// Past the burst the client is told to slow down but stays connected.
	for range 5 {
		write(t, c, websocket.MessageText, `{"type":"leave"}`)
	}
	for echoes, limited := 0, false; !limited; {
		m := readJSON(t, c)
		if m["code"] == protocol.ErrRateLimited {
			limited = true
		} else if echoes++; echoes > 3 {
			t.Fatalf("more than the burst was served: %v", m)
		}
	}

	// A sustained flood gets the connection dropped.
	for range 40 {
		write(t, c, websocket.MessageText, `{"type":"leave"}`)
	}
	if got := readCloseStatus(t, c); got != websocket.StatusPolicyViolation {
		t.Errorf("close status = %d, want policy violation", got)
	}
	select {
	case <-hub.closed:
	case <-time.After(5 * time.Second):
		t.Error("session was not closed")
	}
}

func TestConnectionLimit(t *testing.T) {
	cfg := testConfig()
	cfg.MaxConns = 2
	hub := newEchoHub()
	_, url := startServer(t, cfg, hub)
	for range 2 {
		c, err := dial(t, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		readJSON(t, c)
	}
	dialExpectStatus(t, url, nil, http.StatusServiceUnavailable)
}

func TestForeignOriginIsForbidden(t *testing.T) {
	_, url := startServer(t, testConfig(), newEchoHub())
	dialExpectStatus(t, url, http.Header{"Origin": {"https://evil.example"}}, http.StatusForbidden)
}

// Hostile payloads must produce errors, never crash the connection or change the game.
func TestMalformedAndHostileMessages(t *testing.T) {
	url := startRoomServer(t)
	host, guest := newClient(t, url), newClient(t, url)
	host.send(map[string]any{"type": "create_room", "name": "Ada"})
	code := host.until("joined")["code"]
	guest.send(map[string]any{"type": "join_room", "name": "Bo", "code": code})
	guest.until("joined")

	hostile := []string{
		`not json`, `null`, `[]`, `"play"`, `{}`, `{"type":1}`, `{"type":"play"}`,
		`{"type":"play","from":{"kind":"hand","index":1e999},"to":0}`,
		`{"type":"move","move":{"kind":"play","from":{"kind":"hand","index":1e999},"to":0}}`,
		`{"type":"move","move":{"kind":"play","from":{"kind":"hand","index":1.5},"to":0}}`,
		`{"type":"move","move":{"kind":"play","from":{"kind":"hand","index":-1},"to":0}}`,
		`{"type":"move","move":{"kind":"play","from":{"kind":"hand","index":9223372036854775807},"to":0}}`,
		`{"type":"move","move":{"kind":"play","from":{"kind":"stock"},"to":99999}}`,
		`{"type":"move","move":{"kind":"play","from":null,"to":null}}`,
		`{"type":"move","move":{"kind":"discard","handIndex":-5,"pile":-5}}`,
		`{"type":"move","move":{"kind":"discard","handIndex":"0","pile":"0"}}`,
		`{"type":"move"}`,
		`{"type":"move","move":null}`,
		`{"type":"create_room","name":"` + strings.Repeat("x", 300) + `"}`,
		`{"type":"join_room","name":"Bo","code":"` + strings.Repeat("Z", 300) + `"}`,
		`{"type":"leave","extra":{"a":{"b":{"c":[]}}}}`,
		`{"type":"start_game"} {"type":"leave"}`,
		strings.Repeat("[", 1500),
	}
	for _, h := range hostile {
		write(t, guest.conn, websocket.MessageText, h)
		guest.until("error") // each one is answered with an error and the connection survives
	}

	// The connection is still usable and the room unharmed.
	host.send(map[string]any{"type": "start_game"})
	if v := guest.until("game_state")["view"].(map[string]any); len(v["players"].([]any)) != 2 {
		t.Errorf("view = %v", v)
	}
	// Moves with out-of-range indexes are refused by the engine and change nothing.
	for _, who := range []*testClient{host, guest} {
		who.send(map[string]any{"type": "move", "move": map[string]any{"kind": "discard", "handIndex": 999, "pile": 999}})
		who.send(map[string]any{"type": "move", "move": map[string]any{"kind": "play", "from": map[string]any{"kind": "hand", "index": 999}, "to": 999}})
		for range 2 {
			if e := who.until("error"); e["code"] != protocol.ErrIllegalMove && e["code"] != protocol.ErrNotYourTurn {
				t.Errorf("error = %v", e)
			}
		}
	}
}

// Refused upgrades must give their connection slot back.
func TestFailedUpgradesDoNotLeakSlots(t *testing.T) {
	cfg := testConfig()
	cfg.MaxConns = 1
	_, url := startServer(t, cfg, newEchoHub())
	for range 3 {
		dialExpectStatus(t, url, http.Header{"Origin": {"https://evil.example"}}, http.StatusForbidden)
	}
	c, err := dial(t, url, nil)
	if err != nil {
		t.Fatalf("slot leaked by refused upgrades: %v", err)
	}
	readJSON(t, c)
}
