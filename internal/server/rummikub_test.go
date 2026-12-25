package server

import (
	"encoding/json"
	"testing"
	"time"
)

// rummikubBot draws while the pool has tiles and passes once it is empty. It
// never plays, so every game it plays ends blocked. It returns the winner it
// saw in the game_state, or an error text.
func rummikubBot(c *testClient, seatOut chan<- float64) <-chan string {
	out := make(chan string, 1)
	go func() {
		var res string
		defer func() { out <- res }()
		for {
			m := c.next()
			switch m["type"] {
			case "error":
				res = "error: " + m["msg"].(string)
				return
			case "game_state":
				v := m["view"].(map[string]any)
				if v["winner"] != nil {
					seatOut <- v["winner"].(float64)
					return
				}
				if v["current"] != v["you"] {
					continue
				}
				if v["pool"].(float64) > 0 {
					c.send(map[string]any{"type": "move", "move": map[string]any{"kind": "draw"}})
				} else {
					c.send(map[string]any{"type": "move", "move": map[string]any{"kind": "pass"}})
				}
			}
		}
	}()
	return out
}

// A whole Rummikub game over real WebSockets: two bots draw until the pool is
// empty and pass, so the game ends blocked and both see the same winner.
func TestRummikubGameOverWebSockets(t *testing.T) {
	url := startRoomServer(t)
	a, b := newClient(t, url), newClient(t, url)
	a.send(map[string]any{"type": "create_room", "name": "Ada", "game": "rummikub"})
	code := a.until("joined")["code"]
	b.send(map[string]any{"type": "join_room", "name": "Bo", "code": code})
	b.until("joined")
	a.send(map[string]any{"type": "start_game"})

	winners := make(chan float64, 2)
	ra, rb := rummikubBot(a, winners), rummikubBot(b, winners)
	for i, ch := range []<-chan string{ra, rb} {
		select {
		case msg := <-ch:
			if msg != "" {
				t.Fatalf("player %d: %s", i, msg)
			}
		case <-time.After(60 * time.Second):
			t.Fatal("game did not finish")
		}
	}
	w1, w2 := <-winners, <-winners
	if w1 != w2 {
		t.Fatalf("players disagree on the winner: %v and %v", w1, w2)
	}
}

// The largest play message the protocol allows (every tile of the game, each
// in its own set) must fit the 2 KiB limit: the server answers it with the
// engine's refusal, not by closing the connection.
func TestLargestRummikubPlayFitsTheMessageLimit(t *testing.T) {
	url := startRoomServer(t)
	a, b := newClient(t, url), newClient(t, url)
	a.send(map[string]any{"type": "create_room", "name": "Ada", "game": "rummikub"})
	code := a.until("joined")["code"]
	b.send(map[string]any{"type": "join_room", "name": "Bo", "code": code})
	b.until("joined")
	a.send(map[string]any{"type": "start_game"})

	st := a.until("game_state")["view"].(map[string]any)
	cur := a
	if st["current"] != st["you"] {
		cur = b
	}

	sets := make([][]int, 106)
	for i := range sets {
		sets[i] = []int{i}
	}
	msg := map[string]any{"type": "move", "move": map[string]any{"kind": "play", "sets": sets}}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) >= 2<<10 {
		t.Fatalf("largest play is %d bytes, want under %d", len(data), 2<<10)
	}
	cur.send(msg)
	if e := cur.until("error"); e["code"] != "illegal_move" {
		t.Fatalf("error = %v, want illegal_move from the engine", e)
	}
}
