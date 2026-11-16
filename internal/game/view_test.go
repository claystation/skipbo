package game

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
)

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestViewShowsPublicInfoAndOwnHandOnly(t *testing.T) {
	g := fixture()
	g.Current = 1
	g.Draw = []Card{1, 2, 3}
	g.Build[0] = []Card{1, Wild, 3}
	g.Players[0] = Player{Stock: []Card{9, 8, 7}, Hand: []Card{4, 5}, Discard: [][]Card{{6, 6}, nil, {Wild}, nil}}
	g.Players[1] = Player{Stock: []Card{2}, Hand: []Card{10, 11, 12}, Discard: make([][]Card, 4)}

	v := g.ViewFor(0)
	if v.You != 0 || v.Current != 1 || v.DrawCount != 3 || v.Winner != nil {
		t.Errorf("header = %+v", v)
	}
	if !slices.Equal(v.Build, []int{3, 0, 0, 0}) {
		t.Errorf("build = %v", v.Build)
	}
	own, opp := v.Players[0], v.Players[1]
	if !slices.Equal(own.Hand, []Card{4, 5}) || own.HandCount != 2 {
		t.Errorf("own hand = %v (%d)", own.Hand, own.HandCount)
	}
	if opp.Hand != nil || opp.HandCount != 3 {
		t.Errorf("opponent hand = %v (count %d), want hidden with count 3", opp.Hand, opp.HandCount)
	}
	if own.StockCount != 3 || own.StockTop == nil || *own.StockTop != 7 ||
		opp.StockCount != 1 || opp.StockTop == nil || *opp.StockTop != 2 {
		t.Errorf("stock: own %d/%v, opp %d/%v", own.StockCount, own.StockTop, opp.StockCount, opp.StockTop)
	}
	if !slices.Equal(own.Discard[0], []Card{6, 6}) || !slices.Equal(own.Discard[2], []Card{Wild}) {
		t.Errorf("discards = %v", own.Discard)
	}
}

// Whatever is hidden from a viewer must not influence their view at all:
// scramble every hidden card and the serialised view must not change.
func TestViewDoesNotLeakHiddenCards(t *testing.T) {
	for players := MinPlayers; players <= MaxPlayers; players++ {
		g, _ := New(DefaultConfig(players), 5)
		for viewer := -1; viewer < players; viewer++ {
			before := mustJSON(t, g.ViewFor(viewer))

			h := *g
			h.Players = make([]Player, players)
			for i, p := range g.Players {
				h.Players[i] = Player{
					Stock:   slices.Clone(p.Stock),
					Hand:    slices.Clone(p.Hand),
					Discard: p.Discard,
				}
				if i != viewer {
					for j := range h.Players[i].Hand {
						h.Players[i].Hand[j] = Card(1 + (j+i)%MaxValue) // different cards entirely
					}
				}
				stock := h.Players[i].Stock
				for j := 0; j < len(stock)-1; j++ { // everything under the top card
					stock[j] = Card(1 + (j*7+i)%MaxValue)
				}
			}
			h.Draw = make([]Card, len(g.Draw))
			for j := range h.Draw {
				h.Draw[j] = Card(1 + j%MaxValue)
			}

			if after := mustJSON(t, h.ViewFor(viewer)); after != before {
				t.Errorf("%d players, viewer %d: view changed when only hidden cards changed\nbefore %s\nafter  %s",
					players, viewer, before, after)
			}
		}
	}
}

func TestSpectatorAndBadSeatSeeNoHands(t *testing.T) {
	g, _ := New(DefaultConfig(3), 1)
	for _, seat := range []int{-1, 3, 99} {
		v := g.ViewFor(seat)
		if v.You != -1 {
			t.Errorf("seat %d: You = %d, want -1", seat, v.You)
		}
		for i, p := range v.Players {
			if p.Hand != nil || p.HandCount != 5 {
				t.Errorf("seat %d player %d: hand %v count %d", seat, i, p.Hand, p.HandCount)
			}
		}
	}
}

func TestViewSharesNoMemoryWithGame(t *testing.T) {
	g, _ := New(DefaultConfig(2), 1)
	g.Players[0].Discard[0] = []Card{3}
	v := g.ViewFor(0)
	v.Players[0].Hand[0] = 99
	v.Players[0].Discard[0][0] = 99
	if g.Players[0].Hand[0] == 99 || g.Players[0].Discard[0][0] == 99 {
		t.Error("mutating a view changed the game")
	}
}

func TestViewJSONShape(t *testing.T) {
	g := fixture()
	g.Current = 0
	g.Draw = []Card{1}
	g.Recycle = []Card{2}
	g.Build[1] = []Card{1, 2}
	g.Players[0] = Player{Stock: []Card{5, Wild}, Hand: []Card{7}, Discard: [][]Card{{3}, nil, nil, nil}}
	g.Players[1] = Player{Stock: nil, Hand: []Card{1}, Discard: make([][]Card, 4)}

	const want = `{"you":0,"players":[` +
		`{"stockCount":2,"stockTop":0,"handCount":1,"hand":[7],"discard":[[3],[],[],[]]},` +
		`{"stockCount":0,"stockTop":null,"handCount":1,"hand":null,"discard":[[],[],[],[]]}],` +
		`"build":[0,2,0,0],"drawCount":2,"current":0,"winner":null}`
	if got := mustJSON(t, g.ViewFor(0)); got != want {
		t.Errorf("JSON shape changed:\n got %s\nwant %s", got, want)
	}

	g.Winner = 1
	var back View
	if err := json.Unmarshal([]byte(mustJSON(t, g.ViewFor(1))), &back); err != nil {
		t.Fatal(err)
	}
	if back.Winner == nil || *back.Winner != 1 || !reflect.DeepEqual(back.Players[1].Hand, []Card{1}) {
		t.Errorf("round trip = %+v", back)
	}
}

// The protocol fixtures are real View output handed to the frontend. They must
// stay decodable into View and re-encode byte for byte, so the engine's JSON
// shape and docs/protocol.md cannot drift apart.
func TestViewMatchesProtocolFixtures(t *testing.T) {
	for _, name := range []string{"game-2p", "game-3p", "game-4p", "pile-cleared", "game-over"} {
		raw, err := os.ReadFile("../../web/src/protocol/fixtures/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var msg struct {
			Type string `json:"type"`
			View View   `json:"view"`
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&msg); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var want, got bytes.Buffer
		if err := json.Compact(&want, raw); err != nil {
			t.Fatal(err)
		}
		round, _ := json.Marshal(struct {
			Type string `json:"type"`
			View View   `json:"view"`
		}{msg.Type, msg.View})
		got.Write(round)
		if got.String() != want.String() {
			t.Errorf("%s: View does not round-trip\n got %s\nwant %s", name, got.String(), want.String())
		}
	}
}
