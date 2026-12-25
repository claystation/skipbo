package server

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games/skipbo"
)

// nextMove is a simple greedy bot: play whatever fits (stock first), else
// discard, else pass. It returns nil when it is not the viewer's turn.
func nextMove(view skipbo.View, turn int) map[string]any {
	if view.Current != view.You {
		return nil
	}
	me := view.Players[view.You]
	type src struct {
		kind  string
		index int
		card  int
	}
	var sources []src
	if me.StockTop != nil {
		sources = append(sources, src{"stock", 0, int(*me.StockTop)})
	}
	for i, d := range me.Discard {
		if len(d) > 0 {
			sources = append(sources, src{"discard", i, int(d[len(d)-1])})
		}
	}
	for i, c := range me.Hand {
		sources = append(sources, src{"hand", i, int(c)})
	}
	for _, s := range sources {
		for b, height := range view.Build {
			if s.card == 0 || s.card == height+1 {
				from := map[string]any{"kind": s.kind}
				if s.kind != "stock" {
					from["index"] = s.index
				}
				return map[string]any{"type": "play", "from": from, "to": b}
			}
		}
	}
	if len(me.Hand) > 0 {
		return map[string]any{"type": "discard", "handIndex": 0, "pile": turn % len(me.Discard)}
	}
	return map[string]any{"type": "pass"}
}

// A whole game over real WebSockets: two bots play until one empties their stock pile.
func TestCompleteGameOverWebSockets(t *testing.T) {
	playWholeGame(t, func(m map[string]any) map[string]any { return m })
}

// The same game, with every move sent in the generic move message.
func TestCompleteGameOverMoveMessages(t *testing.T) {
	playWholeGame(t, func(m map[string]any) map[string]any {
		kind := m["type"]
		delete(m, "type")
		m["kind"] = kind
		return map[string]any{"type": "move", "move": m}
	})
}

// A move with an unknown field is refused and changes nothing: the same
// player's next valid move still works, and takes the card they had.
func TestUnknownMoveFieldLeavesGameUnchanged(t *testing.T) {
	url := startRoomServer(t)
	a, b := newClient(t, url), newClient(t, url)
	a.send(map[string]any{"type": "create_room", "name": "Ada"})
	code := a.until("joined")["code"]
	b.send(map[string]any{"type": "join_room", "name": "Bo", "code": code})
	b.until("joined")
	a.send(map[string]any{"type": "start_game"})

	views := map[float64]*testClient{0: a, 1: b} // seat -> client; the host is seat 0
	st := a.until("game_state")["view"].(map[string]any)
	seat := st["current"].(float64)
	cur := views[seat]
	if seat == 1 {
		st = b.until("game_state")["view"].(map[string]any)
	}
	me := st["players"].([]any)[int(seat)].(map[string]any)
	first := me["hand"].([]any)[0]

	cur.send(map[string]any{"type": "move", "move": map[string]any{
		"kind": "discard", "handIndex": 0, "pile": 0, "extra": 1,
	}})
	if e := cur.until("error"); e["code"] != "bad_request" {
		t.Fatalf("error = %v, want bad_request", e)
	}

	cur.send(map[string]any{"type": "move", "move": map[string]any{
		"kind": "discard", "handIndex": 0, "pile": 0,
	}})
	ev := cur.until("event")
	if ev["kind"] != "card_discarded" || ev["seat"] != seat || ev["card"] != first {
		t.Fatalf("event = %v, want card_discarded of %v by seat %v", ev, first, seat)
	}
}

// playWholeGame plays a game to the end with two bots. wrap turns each bot
// move into the message to send.
func playWholeGame(t *testing.T, wrap func(map[string]any) map[string]any) {
	url := startRoomServer(t)
	a, b := newClient(t, url), newClient(t, url)
	a.send(map[string]any{"type": "create_room", "name": "Ada"})
	code := a.until("joined")["code"]
	b.send(map[string]any{"type": "join_room", "name": "Bo", "code": code})
	b.until("joined")
	a.send(map[string]any{"type": "start_game"})

	type result struct {
		winner *int
		errors []string
	}
	play := func(c *testClient) <-chan result {
		out := make(chan result, 1)
		go func() {
			var res result
			defer func() { out <- res }()
			for turn := 0; ; turn++ {
				m := c.next()
				switch m["type"] {
				case "error":
					res.errors = append(res.errors, m["msg"].(string))
					return
				case "game_state":
					raw, _ := json.Marshal(m)
					var gs struct {
						View skipbo.View `json:"view"`
					}
					if err := json.Unmarshal(raw, &gs); err != nil {
						res.errors = append(res.errors, err.Error())
						return
					}
					if gs.View.Winner != nil {
						res.winner = gs.View.Winner
						return
					}
					if mv := nextMove(gs.View, turn); mv != nil {
						c.send(wrap(mv))
					}
				}
			}
		}()
		return out
	}
	ra, rb := play(a), play(b)

	var got [2]result
	for i, ch := range []<-chan result{ra, rb} {
		select {
		case got[i] = <-ch:
		case <-time.After(30 * time.Second):
			t.Fatal("game did not finish")
		}
		if len(got[i].errors) > 0 {
			t.Fatalf("player %d: %v", i, got[i].errors)
		}
	}
	if got[0].winner == nil || got[1].winner == nil || *got[0].winner != *got[1].winner {
		t.Fatalf("players disagree on the winner: %v %v", got[0].winner, got[1].winner)
	}
}
