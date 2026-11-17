package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/claystation/skipbo/internal/protocol"
	"github.com/claystation/skipbo/internal/room"
)

// testClient is a player on a real WebSocket.
type testClient struct {
	t    *testing.T
	conn *websocket.Conn
}

func startRoomServer(t *testing.T) string {
	t.Helper()
	mgr := room.NewManager(slog.New(slog.DiscardHandler))
	t.Cleanup(mgr.Close)
	app := New(testConfig(), RoomHub(mgr), fstest.MapFS{}, slog.New(slog.DiscardHandler))
	ts := httptest.NewServer(app)
	t.Cleanup(ts.Close)
	return "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
}

func newClient(t *testing.T, url string) *testClient {
	t.Helper()
	c, err := dial(t, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	tc := &testClient{t, c}
	if m := tc.next(); m["type"] != "hello" {
		t.Fatalf("first message = %v", m)
	}
	return tc
}

func (c *testClient) send(v any) {
	c.t.Helper()
	data, _ := json.Marshal(v)
	write(c.t, c.conn, websocket.MessageText, string(data))
}

func (c *testClient) next() map[string]any {
	c.t.Helper()
	return readJSON(c.t, c.conn)
}

// until reads messages until one has the given type and returns it.
func (c *testClient) until(typ string) map[string]any {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		if m := c.next(); m["type"] == typ {
			return m
		}
	}
	c.t.Fatalf("no %s message", typ)
	return nil
}

func TestFourPlayersJoinAndHostStarts(t *testing.T) {
	url := startRoomServer(t)

	host := newClient(t, url)
	host.send(map[string]any{"type": "create_room", "name": "Ada"})
	code := host.until("joined")["code"].(string)

	players := []*testClient{host}
	for _, name := range []string{"Bo", "Cy", "Di"} {
		c := newClient(t, url)
		c.send(map[string]any{"type": "join_room", "name": name, "code": strings.ToLower(code)})
		if j := c.until("joined"); j["code"] != code {
			t.Fatalf("joined = %v", j)
		}
		players = append(players, c)
	}

	// Everyone sees all four players in the lobby.
	for i, c := range players {
		var rs map[string]any
		for {
			rs = c.until("room_state")
			if len(rs["room"].(map[string]any)["players"].([]any)) == 4 {
				break
			}
		}
		if rs["room"].(map[string]any)["you"] != float64(i) {
			t.Errorf("player %d room_state = %v", i, rs)
		}
	}

	// A fifth player is turned away.
	extra := newClient(t, url)
	extra.send(map[string]any{"type": "join_room", "name": "Ed", "code": code})
	if e := extra.until("error"); e["code"] != protocol.ErrRoomFull {
		t.Errorf("fifth player: %v", e)
	}

	// Only the host can start.
	players[1].send(map[string]any{"type": "start_game"})
	if e := players[1].until("error"); e["code"] != protocol.ErrNotHost {
		t.Errorf("non-host start: %v", e)
	}
	host.send(map[string]any{"type": "start_game"})

	for i, c := range players {
		view := c.until("game_state")["view"].(map[string]any)
		if view["you"] != float64(i) || len(view["players"].([]any)) != 4 {
			t.Fatalf("player %d view = %v", i, view)
		}
		for seat, p := range view["players"].([]any) {
			hand := p.(map[string]any)["hand"]
			if (hand != nil) != (seat == i) {
				t.Errorf("player %d sees hand of seat %d: %v", i, seat, hand)
			}
		}
	}
}
