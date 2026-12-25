package rummikub

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// buildGame returns a valid game with the given racks and table and all other
// tiles in the pool. Seat 0 starts and everyone has opened.
func buildGame(t *testing.T, racks, table [][]Tile) *Game {
	t.Helper()
	g := &Game{Config: DefaultConfig(len(racks)), Racks: cloneSets(racks), Table: cloneSets(table), Winner: NoWinner}
	used := slices.Concat(slices.Concat(racks...), slices.Concat(table...))
	for _, tl := range NewDeck() {
		if !slices.Contains(used, tl) {
			g.Pool = append(g.Pool, tl)
		}
	}
	for range racks {
		g.Opened = append(g.Opened, true)
	}
	mustValidate(t, g)
	return g
}

// tableWithout returns the eight runs of 1-13 minus the given tiles, which must
// come from the ends of a run. Jokers are never on it.
func tableWithout(tiles ...Tile) [][]Tile {
	var table [][]Tile
	for start := Tile(0); start < numbered; start += MaxValue {
		var run []Tile
		for tl := start; tl < start+MaxValue; tl++ {
			if !slices.Contains(tiles, tl) {
				run = append(run, tl)
			}
		}
		table = append(table, run)
	}
	return table
}

// buildEmptyPoolGame puts every tile that is not in a rack on the table.
func buildEmptyPoolGame(t *testing.T, racks ...[]Tile) *Game {
	t.Helper()
	g := buildGame(t, racks, tableWithout(slices.Concat(racks...)...))
	if len(g.Pool) != 0 {
		t.Fatalf("pool holds %v, want none", g.Pool)
	}
	return g
}

func cloneSets(sets [][]Tile) [][]Tile {
	out := make([][]Tile, len(sets))
	for i, set := range sets {
		out[i] = slices.Clone(set)
	}
	return out
}

func cloneGame(g *Game) *Game {
	c := *g
	c.Racks, c.Table = cloneSets(g.Racks), cloneSets(g.Table)
	c.Pool, c.Opened = slices.Clone(g.Pool), slices.Clone(g.Opened)
	c.tallies = slices.Clone(g.tallies)
	return &c
}

func mustValidate(t *testing.T, g *Game) {
	t.Helper()
	if err := g.Validate(); err != nil {
		t.Fatalf("invalid state: %v", err)
	}
}

// accept checks that a move succeeded and left a valid state.
func accept(t *testing.T, g *Game, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("move refused: %v", err)
	}
	mustValidate(t, g)
}

// refuse checks that a move fails with want and changes nothing.
func refuse(t *testing.T, g *Game, want error, move func() error) {
	t.Helper()
	before := cloneGame(g)
	if err := move(); !errors.Is(err, want) {
		t.Errorf("got error %v, want %v", err, want)
	}
	if !reflect.DeepEqual(g, before) {
		t.Errorf("refused move changed the game:\n got %+v\nwant %+v", g, before)
	}
}

func assertTiles(t *testing.T, what string, got, want []Tile) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestMovesCheckTheTurnFirst(t *testing.T) {
	moves := map[string]func(*Game, int) error{
		"play": func(g *Game, seat int) error { return g.Play(seat, nil) },
		"draw": (*Game).Draw,
		"pass": (*Game).Pass,
	}
	for name, move := range moves {
		t.Run(name, func(t *testing.T) {
			g := newTestGame(t)
			for _, seat := range []int{-1, 2} {
				refuse(t, g, ErrBadPlayer, func() error { return move(g, seat) })
			}
			refuse(t, g, ErrNotYourTurn, func() error { return move(g, 1-g.Current) })
			g.Winner = 0
			for _, seat := range []int{-1, 0, 1} {
				refuse(t, g, ErrGameOver, func() error { return move(g, seat) })
			}
		})
	}
}

func TestPlayRefusals(t *testing.T) {
	old := redRun(3, 5)
	rack := []Tile{tile(red, 6), tile(blue, 9), tile2(red, 3)}
	tests := []struct {
		name string
		sets [][]Tile
		want error
	}{
		{"tile from the pool", [][]Tile{old, {tile(blue, 9), tile(red, 9), tile(black, 9)}}, ErrTileUnavailable},
		{"tile from another rack", [][]Tile{append(redRun(3, 6), tile(red, 7))}, ErrTileUnavailable},
		{"table tile twice", [][]Tile{old, redRun(3, 6)}, ErrTileUnavailable},
		{"rack tile twice", [][]Tile{redRun(3, 6), {tile(red, 6)}}, ErrTileUnavailable},
		{"unavailable goes before missing", [][]Tile{{tile(red, 7)}}, ErrTileUnavailable},
		{"no table at all", nil, ErrTileMissing},
		{"table tile taken off", [][]Tile{redRun(4, 6)}, ErrTileMissing},
		{"table tile swapped for its twin", [][]Tile{{tile2(red, 3), tile(red, 4), tile(red, 5)}}, ErrTileMissing},
		{"same table", [][]Tile{old}, ErrNothingPlayed},
		{"nothing played goes before invalid", [][]Tile{redRun(3, 4), redRun(5, 5)}, ErrNothingPlayed},
		{"invalid set", [][]Tile{old, {tile(red, 6), tile(blue, 9)}}, ErrInvalidSet},
		{"empty set", [][]Tile{redRun(3, 6), {}}, ErrInvalidSet},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := buildGame(t, [][]Tile{rack, {tile(red, 7)}}, [][]Tile{old})
			refuse(t, g, tc.want, func() error { return g.Play(0, tc.sets) })
			// The same errors come first for a player who has not opened.
			g.Opened[0] = false
			refuse(t, g, tc.want, func() error { return g.Play(0, tc.sets) })
		})
	}
}

func TestUnavailableTileTextIsAlwaysTheSame(t *testing.T) {
	g := buildGame(t, [][]Tile{{tile(red, 6), tile(blue, 9)}, {tile(red, 7)}}, [][]Tile{redRun(3, 5)})
	for name, extra := range map[string]Tile{
		"in the pool":         tile(red, 8),
		"in another rack":     tile(red, 7),
		"used twice":          tile(red, 6),
		"table tile twice":    tile(red, 3),
		"negative id":         -1,
		"id above the last":   TileCount,
		"joker from the pool": joker1,
	} {
		err := g.Play(0, [][]Tile{append(redRun(3, 6), extra)})
		if err == nil || err.Error() != ErrTileUnavailable.Error() {
			t.Errorf("%s: got %v, want exactly %q", name, err, ErrTileUnavailable)
		}
	}
}

func TestOpeningPoints(t *testing.T) {
	tests := []struct {
		name string
		sets [][]Tile
		min  int
		ok   bool
	}{
		{"exactly 30", [][]Tile{redRun(9, 11)}, 30, true},
		{"30 over two sets", [][]Tile{redRun(1, 5), {tile(red, 7), tile(blue, 7), tile(black, 7)}}, 30, true},
		{"29", [][]Tile{redRun(2, 6), {tile2(red, 3), tile(blue, 3), tile(black, 3)}}, 30, false},
		{"joker makes 30", [][]Tile{{tile(red, 9), joker1, tile(red, 11)}}, 30, true},
		{"joker makes 27", [][]Tile{{tile(red, 9), tile(blue, 9), joker1}}, 30, false},
		{"higher configured minimum", [][]Tile{redRun(9, 11)}, 31, false},
	}
	old := []Tile{tile(orange, 11), tile(orange, 12), tile(orange, 13)}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spare := tile2(orange, 1)
			g := buildGame(t, [][]Tile{append(slices.Concat(tc.sets...), spare), {tile2(orange, 2)}}, [][]Tile{old})
			g.Opened[0] = false
			g.Config.InitialMeld = tc.min
			// The old set is worth 36, which must not count.
			sets := append(cloneSets(tc.sets), old)
			if !tc.ok {
				refuse(t, g, ErrOpeningTooLow, func() error { return g.Play(0, sets) })
				return
			}
			accept(t, g, g.Play(0, sets))
			if !g.Opened[0] || g.Current != 1 {
				t.Errorf("opened %v, current %d after opening", g.Opened, g.Current)
			}
			assertTiles(t, "rack", g.Racks[0], []Tile{spare})
		})
	}
}

func TestOpeningTooLowNamesTheMinimum(t *testing.T) {
	g := buildGame(t, [][]Tile{redRun(1, 4), {joker1}}, nil)
	g.Opened[0] = false
	g.Config.InitialMeld = 42
	err := g.Play(0, [][]Tile{redRun(1, 3)})
	if !errors.Is(err, ErrOpeningTooLow) || !strings.Contains(err.Error(), "at least 42 points") {
		t.Errorf("got %v", err)
	}
}

func TestOpeningLeavesOldSetsAlone(t *testing.T) {
	group := []Tile{tile(red, 5), tile(blue, 5), tile(black, 5)}
	run := []Tile{tile(blue, 6), tile(blue, 7), tile(blue, 8)}
	opening := redRun(9, 12)
	rack := append(slices.Clone(opening), tile(orange, 5), tile(blue, 9))
	setup := func(t *testing.T) *Game {
		g := buildGame(t, [][]Tile{rack, {joker1}}, [][]Tile{group, run})
		g.Opened[0] = false
		return g
	}
	for name, sets := range map[string][][]Tile{
		"group reordered":  {{tile(blue, 5), tile(red, 5), tile(black, 5)}, run, opening},
		"run extended":     {group, append(slices.Clone(run), tile(blue, 9)), opening},
		"group extended":   {append(slices.Clone(group), tile(orange, 5)), run, opening},
		"goes before low":  {append(slices.Clone(group), tile(orange, 5)), run},
		"tile moved over":  {{tile(red, 5), tile(black, 5), tile(orange, 5)}, append([]Tile{tile(blue, 5)}, run...), opening},
		"both sets change": {append(slices.Clone(group), tile(orange, 5)), append(slices.Clone(run), tile(blue, 9)), opening},
	} {
		t.Run(name, func(t *testing.T) {
			g := setup(t)
			refuse(t, g, ErrOpenFirst, func() error { return g.Play(0, sets) })
		})
	}
	t.Run("sets change places", func(t *testing.T) {
		g := setup(t)
		accept(t, g, g.Play(0, [][]Tile{run, opening, group}))
	})
}

func TestPlayRearrangesTheTable(t *testing.T) {
	keep := tile(orange, 1)
	tests := []struct {
		name  string
		rack  []Tile
		table [][]Tile
		sets  [][]Tile
	}{
		{"extend a set", []Tile{tile(red, 6)}, [][]Tile{redRun(3, 5)}, [][]Tile{redRun(3, 6)}},
		{
			"split a run",
			[]Tile{tile2(red, 5)},
			[][]Tile{redRun(3, 7)},
			[][]Tile{redRun(3, 5), {tile2(red, 5), tile(red, 6), tile(red, 7)}},
		},
		{
			"move a joker to another set",
			[]Tile{tile(red, 4), tile(blue, 9), tile(black, 9)},
			[][]Tile{{tile(red, 3), joker1, tile(red, 5)}},
			[][]Tile{redRun(3, 5), {tile(blue, 9), joker1, tile(black, 9)}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := buildGame(t, [][]Tile{append(tc.rack, keep), {joker2}}, tc.table)
			accept(t, g, g.Play(0, tc.sets))
			if !reflect.DeepEqual(g.Table, tc.sets) {
				t.Errorf("table = %v, want %v", g.Table, tc.sets)
			}
			assertTiles(t, "rack", g.Racks[0], []Tile{keep})
			if g.Current != 1 || g.Winner != NoWinner {
				t.Errorf("current %d, winner %d", g.Current, g.Winner)
			}
		})
	}
}

func TestPlayKeepsRackOrder(t *testing.T) {
	g := buildGame(t, [][]Tile{{tile(blue, 9), tile(red, 5), joker1, tile(red, 3), tile(black, 2), tile(red, 4)}, {joker2}}, nil)
	accept(t, g, g.Play(0, [][]Tile{redRun(3, 5)}))
	assertTiles(t, "rack", g.Racks[0], []Tile{tile(blue, 9), joker1, tile(black, 2)})
}

func TestPlayCopiesTheSets(t *testing.T) {
	g := buildGame(t, [][]Tile{redRun(1, 4), {joker1}}, nil)
	sets := [][]Tile{redRun(1, 3)}
	accept(t, g, g.Play(0, sets))
	sets[0][0] = joker2
	sets[0] = nil
	assertTiles(t, "table set", g.Table[0], redRun(1, 3))
}

func TestEmptyRackWins(t *testing.T) {
	g := buildGame(t, [][]Tile{{joker1}, redRun(3, 5)}, nil)
	g.Current = 1
	accept(t, g, g.Play(1, [][]Tile{redRun(3, 5)}))
	if g.Winner != 1 || g.Current != 1 {
		t.Errorf("winner %d, current %d, want 1 and 1", g.Winner, g.Current)
	}
	refuse(t, g, ErrGameOver, func() error { return g.Draw(1) })
}

func TestDraw(t *testing.T) {
	g := newTestGame(t)
	seat := g.Current
	next := g.Pool[len(g.Pool)-1]
	want := append(slices.Clone(g.Racks[seat]), next)
	pool := len(g.Pool)
	refuse(t, g, ErrMustDraw, func() error { return g.Pass(seat) })
	accept(t, g, g.Draw(seat))
	assertTiles(t, "rack", g.Racks[seat], want)
	if len(g.Pool) != pool-1 || g.Current != 1-seat || g.Opened[seat] {
		t.Errorf("pool %d, current %d, opened %v", len(g.Pool), g.Current, g.Opened)
	}
}

func TestDrawEmptiesThePool(t *testing.T) {
	last := tile2(red, 13)
	g := buildGame(t, [][]Tile{{joker1}, {joker2}}, tableWithout(last))
	assertTiles(t, "pool", g.Pool, []Tile{last})
	accept(t, g, g.Draw(0))
	assertTiles(t, "rack", g.Racks[0], []Tile{joker1, last})
	refuse(t, g, ErrPoolEmpty, func() error { return g.Draw(1) })
	accept(t, g, g.Pass(1))
	if g.Current != 0 || g.Winner != NoWinner {
		t.Errorf("current %d, winner %d after one pass", g.Current, g.Winner)
	}
}

func TestPlayResetsPasses(t *testing.T) {
	g := buildEmptyPoolGame(t, []Tile{joker1}, []Tile{joker2, tile(black, 13)})
	accept(t, g, g.Pass(0))
	accept(t, g, g.Play(1, tableWithout()))
	accept(t, g, g.Pass(0))
	if g.Winner != NoWinner {
		t.Fatal("game blocked although a play came between the passes")
	}
	accept(t, g, g.Pass(1))
	if g.Winner == NoWinner {
		t.Error("game not blocked after two passes in a row")
	}
}

func TestBlockedGame(t *testing.T) {
	lowTiles := slices.Concat(redRun(1, 3), []Tile{tile(blue, 1), tile(blue, 2), tile(blue, 3), tile(black, 1)}) // 13 points
	tests := []struct {
		name  string
		racks [][]Tile
		first int
		want  int
	}{
		{"lowest total, though more tiles", [][]Tile{append(redRun(1, 3), joker1), {joker2, tile(black, 13)}}, 1, 0},
		{"equal totals, fewer tiles", [][]Tile{append(slices.Clone(lowTiles), joker1), {joker2, tile2(black, 13)}}, 0, 1},
		{"all equal, starting player", [][]Tile{{joker1}, {joker2}}, 1, 1},
		{
			"all equal, next after the starting player",
			[][]Tile{{tile(red, 1)}, {tile(blue, 1)}, {joker1, joker2}},
			2, 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := buildEmptyPoolGame(t, tc.racks...)
			g.First, g.Current = tc.first, tc.first
			for i := range tc.racks {
				if g.Winner != NoWinner {
					t.Fatalf("game ended after %d passes", i)
				}
				accept(t, g, g.Pass(g.Current))
			}
			if g.Winner != tc.want {
				t.Errorf("winner %d, want %d", g.Winner, tc.want)
			}
			refuse(t, g, ErrGameOver, func() error { return g.Pass(g.Current) })
		})
	}
}

func TestRackPoints(t *testing.T) {
	for _, tc := range []struct {
		rack []Tile
		want int
	}{
		{nil, 0},
		{[]Tile{tile(red, 1), tile2(blue, 13)}, 14},
		{[]Tile{joker1, tile(red, 5), joker2}, 65},
	} {
		if got := RackPoints(tc.rack); got != tc.want {
			t.Errorf("RackPoints(%v) = %d, want %d", tc.rack, got, tc.want)
		}
	}
}
