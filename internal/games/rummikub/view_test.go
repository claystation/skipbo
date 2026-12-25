package rummikub

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// listedNumbers decodes a JSON document generically and returns every number
// that is an element of a list, at any depth. Numbers that are object values
// (such as rackCount) are not list elements and are not returned, so a list
// added to the view later is covered without the test knowing its name.
func listedNumbers(t *testing.T, doc []byte) []int {
	t.Helper()
	var root any
	if err := json.Unmarshal(doc, &root); err != nil {
		t.Fatal(err)
	}
	var out []int
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for _, e := range x {
				walk(e)
			}
		case []any:
			for _, e := range x {
				if n, ok := e.(float64); ok {
					out = append(out, int(n))
				} else {
					walk(e)
				}
			}
		}
	}
	walk(root)
	return out
}

// visibleTiles returns the tiles a viewer may see: every table tile and, for a
// seat, that seat's rack. A spectator sees only the table.
func visibleTiles(g *Game, seat int) map[int]bool {
	visible := map[int]bool{}
	for _, set := range g.Table {
		for _, t := range set {
			visible[int(t)] = true
		}
	}
	if seat >= 0 && seat < len(g.Racks) {
		for _, t := range g.Racks[seat] {
			visible[int(t)] = true
		}
	}
	return visible
}

// leakedTiles returns the listed ids that the viewer may not see.
func leakedTiles(ids []int, visible map[int]bool) []int {
	var leaked []int
	for _, id := range ids {
		if !visible[id] {
			leaked = append(leaked, id)
		}
	}
	return leaked
}

type scenario struct {
	name string
	game *Game
}

// blockedRacks hold every tile that is not on the table, jokers included, and
// sit at the ends of runs, so that tableWithout can build the table around them.
var blockedRacks = [][]Tile{
	{joker1, tile(red, 1)},
	{joker2, tile(black, 13)},
	{tile(blue, 1), tile(orange, 13)},
	{tile2(red, 13), tile(orange, 1)},
}

func viewScenarios(t *testing.T) []scenario {
	t.Helper()
	var out []scenario
	for players := MinPlayers; players <= MaxPlayers; players++ {
		g, err := New(DefaultConfig(players), int64(players))
		if err != nil {
			t.Fatal(err)
		}
		accept(t, g, g.Draw(g.Current))
		accept(t, g, g.Draw(g.Current))
		out = append(out, scenario{fmt.Sprintf("%d players, running", players), g})
	}

	inPlay := buildGame(t,
		[][]Tile{{tile(red, 4), joker1, tile(blue, 9)}, {tile(black, 2)}, {tile2(orange, 7), tile(orange, 8)}},
		[][]Tile{redRun(1, 3), redRun(5, 9)})
	out = append(out, scenario{"3 players, table in play", inPlay})

	emptied := buildGame(t,
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}, {tile(blue, 7)}, {tile(black, 9)}},
		[][]Tile{redRun(4, 13)})
	accept(t, emptied, emptied.Play(0, [][]Tile{redRun(1, 13)}))
	if emptied.Winner != 0 {
		t.Fatalf("emptied rack did not win: winner %d", emptied.Winner)
	}
	out = append(out, scenario{"3 players, finished with an emptied rack", emptied})

	for players := MinPlayers; players <= MaxPlayers; players++ {
		g := buildEmptyPoolGame(t, blockedRacks[:players]...)
		for range players {
			accept(t, g, g.Pass(g.Current))
		}
		if g.Winner == NoWinner {
			t.Fatalf("%d players: every seat passed but the game is not over", players)
		}
		out = append(out, scenario{fmt.Sprintf("%d players, finished blocked", players), g})
	}
	return out
}

// checkView marshals the view for seat and checks that it lists no tile the
// viewer may not see, and that it lists every table tile.
func checkView(t *testing.T, g *Game, seat int) {
	t.Helper()
	v := g.ViewFor(seat)
	doc := mustJSON(t, v)
	ids := listedNumbers(t, doc)
	visible := visibleTiles(g, seat)
	if leaked := leakedTiles(ids, visible); len(leaked) > 0 {
		t.Errorf("seat %d: view lists tiles the viewer may not see: %v\n%s", seat, leaked, doc)
	}
	for _, set := range g.Table {
		for _, tl := range set {
			if !slices.Contains(ids, int(tl)) {
				t.Errorf("seat %d: table tile %d missing from the view", seat, tl)
			}
		}
	}
	if seat >= 0 && seat < len(g.Racks) {
		if !slices.Equal(v.Players[seat].Rack, g.Racks[seat]) {
			t.Errorf("seat %d: own rack = %v, want %v", seat, v.Players[seat].Rack, g.Racks[seat])
		}
	}
}

func TestViewHidesOtherRacksAndPool(t *testing.T) {
	for _, sc := range viewScenarios(t) {
		t.Run(sc.name, func(t *testing.T) {
			g := sc.game
			mustValidate(t, g)
			for seat := -1; seat < len(g.Racks); seat++ {
				checkView(t, g, seat)
			}
			checkView(t, g, 99)
		})
	}
}

// The checker must catch a leak, or the test above proves nothing.
func TestLeakCheckerCatchesLeakyView(t *testing.T) {
	g := buildGame(t, [][]Tile{{tile(red, 6)}, {tile(blue, 7)}}, [][]Tile{redRun(1, 3)})
	type leakyView struct {
		View
		LeakedRacks [][]Tile `json:"leakedRacks"`
		LeakedPool  []Tile   `json:"leakedPool"`
	}
	leaky := leakyView{View: g.ViewFor(0), LeakedRacks: g.Racks, LeakedPool: g.Pool}
	ids := listedNumbers(t, mustJSON(t, leaky))
	leaked := leakedTiles(ids, visibleTiles(g, 0))
	if !slices.Contains(leaked, int(tile(blue, 7))) {
		t.Errorf("checker missed the other rack's tile; leaked = %v", leaked)
	}
	if !slices.Contains(leaked, int(g.Pool[0])) {
		t.Errorf("checker missed a pool tile; leaked = %v", leaked)
	}
	if got := leakedTiles(listedNumbers(t, mustJSON(t, g.ViewFor(0))), visibleTiles(g, 0)); len(got) > 0 {
		t.Errorf("clean view flagged: %v", got)
	}
}

func TestSpectatorAndBadSeatSeeNoRacks(t *testing.T) {
	g, err := New(DefaultConfig(3), 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, seat := range []int{-1, 3, 99} {
		v := g.ViewFor(seat)
		if v.You != -1 {
			t.Errorf("seat %d: You = %d, want -1", seat, v.You)
		}
		for i, p := range v.Players {
			if p.Rack != nil || p.RackCount != 14 {
				t.Errorf("seat %d player %d: rack %v count %d", seat, i, p.Rack, p.RackCount)
			}
		}
	}
}

func TestViewDoesNotChangeTheGame(t *testing.T) {
	for _, sc := range viewScenarios(t) {
		t.Run(sc.name, func(t *testing.T) {
			g := sc.game
			before := cloneGame(g)
			for seat := -1; seat < len(g.Racks); seat++ {
				g.ViewFor(seat)
			}
			if !reflect.DeepEqual(g, before) {
				t.Error("ViewFor changed the game")
			}
		})
	}
}

func TestViewSharesNoMemoryWithGame(t *testing.T) {
	g := buildGame(t, [][]Tile{{tile(red, 6), tile(blue, 9)}, {tile(red, 7)}}, [][]Tile{redRun(1, 3)})
	before := cloneGame(g)
	v := g.ViewFor(0)
	v.Table[0][0] = 99
	v.Players[0].Rack[0] = 99
	v.Players[1].Opened = false
	v.Table = append(v.Table, []Tile{99})
	if !reflect.DeepEqual(g, before) {
		t.Errorf("mutating a view changed the game:\n got %+v\nwant %+v", g, before)
	}
}

func TestViewJSONShape(t *testing.T) {
	g := buildGame(t, [][]Tile{{tile(red, 4)}, {tile(blue, 2), tile(blue, 3)}}, [][]Tile{redRun(1, 3)})
	const want = `{"game":"rummikub","you":0,"players":[` +
		`{"rackCount":1,"rack":[42],"opened":true},` +
		`{"rackCount":2,"rack":null,"opened":true}],` +
		`"table":[[39,40,41]],"pool":100,"current":0,"winner":null,"result":null}`
	if got := string(mustJSON(t, g.ViewFor(0))); got != want {
		t.Errorf("JSON shape changed:\n got %s\nwant %s", got, want)
	}

	fresh, err := New(DefaultConfig(2), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(mustJSON(t, fresh.ViewFor(-1))); !strings.Contains(got, `"table":[]`) {
		t.Errorf("empty table not []: %s", got)
	}

	g.Winner = 1
	const won = `"winner":1,"result":{"reason":"blocked","stats":[`
	got := string(mustJSON(t, g.ViewFor(-1)))
	if !strings.Contains(got, won) || strings.Contains(got, `"awards":[]`) || strings.Count(got, `"id":`) != 2 {
		t.Errorf("finished view: want %s and one award per seat in %s", won, got)
	}
}
