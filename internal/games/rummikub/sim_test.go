package rummikub

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"sync"
	"testing"
)

// The bot below uses only exported API (Racks, Table, Opened, Current, Config,
// Pool, Evaluate and the tile helpers) so that other packages can reuse it.

// botTable returns the complete new table the current seat should play, or
// nil when the bot has no play and should draw or pass. It never changes g,
// and the same state and rng always give the same answer.
func botTable(g *Game, rng *rand.Rand) [][]Tile {
	seat := g.Current
	rack := slices.Clone(g.Racks[seat])
	rng.Shuffle(len(rack), func(i, j int) { rack[i], rack[j] = rack[j], rack[i] })

	fresh, rest := findSets(rack)
	if !g.Opened[seat] {
		points := 0
		for _, set := range fresh {
			_, p := Evaluate(set)
			points += p
		}
		if len(fresh) == 0 || points < g.Config.InitialMeld {
			return nil
		}
		return append(copyTable(g.Table), fresh...)
	}

	trial := append(copyTable(g.Table), fresh...)
	if rng.Intn(4) == 0 {
		trial = splitLongRun(trial, rng)
	}
	placed := attach(trial, rest)
	if placed == 0 && len(fresh) == 0 {
		return nil
	}
	return trial
}

// findSets greedily takes valid sets from rack: maximal runs of three or more
// consecutive numbers per colour, then groups of one value, then sets that
// use one joker. It returns the sets and the tiles that were not used.
func findSets(rack []Tile) ([][]Tile, []Tile) {
	free := slices.Clone(rack)
	var sets [][]Tile
	take := func(set []Tile) {
		sets = append(sets, set)
		free = slices.DeleteFunc(free, func(t Tile) bool { return slices.Contains(set, t) })
	}

	for colour := range Colours {
		for v := 1; v <= MaxValue; v++ {
			var run []Tile
			for w := v; w <= MaxValue; w++ {
				t, ok := numberedTile(free, colour, w)
				if !ok {
					break
				}
				run = append(run, t)
			}
			if len(run) >= minSet {
				take(run)
				v += len(run) - 1
			}
		}
	}

	for v := 1; v <= MaxValue; v++ {
		var group []Tile
		var used [Colours]bool
		for _, t := range free {
			if Value(t) == v && !used[Colour(t)] {
				used[Colour(t)] = true
				group = append(group, t)
			}
		}
		if len(group) >= minSet {
			take(group)
		}
	}

	for _, j := range slices.Clone(free) {
		if !IsJoker(j) || !slices.Contains(free, j) {
			continue
		}
		if set := jokerSet(free, j); set != nil {
			take(set)
		}
	}
	return sets, free
}

// numberedTile returns a tile of the given colour and value from tiles.
func numberedTile(tiles []Tile, colour, value int) (Tile, bool) {
	for _, t := range tiles {
		if !IsJoker(t) && Colour(t) == colour && Value(t) == value {
			return t, true
		}
	}
	return 0, false
}

// jokerSet returns a valid set made of j and two numbered tiles from free, or nil.
func jokerSet(free []Tile, j Tile) []Tile {
	for i, a := range free {
		for _, b := range free[i+1:] {
			if IsJoker(a) || IsJoker(b) || !near(a, b) {
				continue
			}
			lo, hi := a, b
			if Value(hi) < Value(lo) {
				lo, hi = hi, lo
			}
			for _, cand := range [][]Tile{{lo, hi, j}, {lo, j, hi}, {j, lo, hi}} {
				if kind, _ := Evaluate(cand); kind != Invalid {
					return cand
				}
			}
		}
	}
	return nil
}

// near reports whether two numbered tiles could share a set with one joker: the
// same value, or the same colour with values at most two apart.
func near(a, b Tile) bool {
	if Value(a) == Value(b) {
		return true
	}
	gap := Value(a) - Value(b)
	return Colour(a) == Colour(b) && gap >= -2 && gap <= 2
}

// attach puts each tile of rest on the table where a set accepts it, and
// returns how many it placed. It edits table in place; the sets must be copies.
func attach(table [][]Tile, rest []Tile) int {
	placed := 0
	for _, t := range rest {
		for i, set := range table {
			if ext, ok := extend(set, t); ok {
				table[i] = ext
				placed++
				break
			}
		}
	}
	return placed
}

// extend returns set with t added at either end, if the result is a valid set.
func extend(set []Tile, t Tile) ([]Tile, bool) {
	for _, cand := range [][]Tile{append(slices.Clone(set), t), append([]Tile{t}, set...)} {
		if kind, _ := Evaluate(cand); kind != Invalid {
			return cand, true
		}
	}
	return nil, false
}

// splitLongRun splits one run of six or more tiles into two runs of at least
// three tiles each, if it can. The table is returned unchanged otherwise.
func splitLongRun(table [][]Tile, rng *rand.Rand) [][]Tile {
	var long []int
	for i, set := range table {
		if len(set) >= 6 {
			if kind, _ := Evaluate(set); kind == Run {
				long = append(long, i)
			}
		}
	}
	if len(long) == 0 {
		return table
	}
	i := long[rng.Intn(len(long))]
	set := table[i]
	k := 3 + rng.Intn(len(set)-5) // both pieces keep at least three tiles
	left, right := slices.Clone(set[:k]), slices.Clone(set[k:])
	for _, piece := range [][]Tile{left, right} {
		if kind, _ := Evaluate(piece); kind == Invalid {
			return table
		}
	}
	out := make([][]Tile, 0, len(table)+1)
	out = append(out, table[:i]...)
	out = append(out, left, right)
	return append(out, table[i+1:]...)
}

// copyTable returns a deep copy of table.
func copyTable(table [][]Tile) [][]Tile {
	out := make([][]Tile, len(table))
	for i, set := range table {
		out[i] = slices.Clone(set)
	}
	return out
}

// simTurn lets the current seat act: the bot's table if it has one, else a
// draw, else a pass. A passive game never plays, so it ends blocked.
func simTurn(t testing.TB, g *Game, rng *rand.Rand, passive bool) {
	t.Helper()
	seat := g.Current
	var table [][]Tile
	if !passive {
		table = botTable(g, rng)
	}
	var err error
	switch {
	case table != nil:
		if err = g.Play(seat, table); err != nil {
			t.Fatalf("seat %d: bot proposal %v refused: %v", seat, table, err)
		}
	case len(g.Pool) > 0:
		err = g.Draw(seat)
	default:
		err = g.Pass(seat)
	}
	if err != nil {
		t.Fatalf("seat %d: legal draw or pass refused: %v", seat, err)
	}
}

// simMaxTurns is far above any game the bot can finish; reaching it means the game stalled.
const simMaxTurns = 2000

// checkSimState checks the invariants after a turn and, once the game is over,
// the end-of-game recap.
func checkSimState(t testing.TB, g *Game) {
	t.Helper()
	if err := g.Validate(); err != nil {
		t.Fatalf("invalid state: %v", err)
	}
	for seat := -1; seat <= len(g.Racks); seat++ {
		_ = g.ViewFor(seat)
	}
	if g.Winner == NoWinner {
		return
	}
	res := g.ViewFor(-1).Result
	if res == nil {
		t.Fatalf("finished game has no result")
	}
	sum := 0
	for _, s := range res.Stats {
		sum += s.Score
	}
	if sum != 0 {
		t.Errorf("scores sum to %d, want 0", sum)
	}
	want := ReasonBlocked
	if len(g.Racks[g.Winner]) == 0 {
		want = ReasonEmptyRack
	}
	if res.Reason != want {
		t.Errorf("reason %q, want %q", res.Reason, want)
	}
	for seat, rack := range g.Racks {
		if len(rack) == 0 && seat != g.Winner {
			t.Errorf("seat %d has an empty rack but seat %d won", seat, g.Winner)
		}
	}
}

// simTally counts the endings and moves seen over some games.
type simTally struct {
	emptied, blocked int // games by ending
	rearranged       int // games where a table set was split or changed
	jokers           int // games where a joker was played from a rack
}

func (s *simTally) add(o simTally) {
	s.emptied += o.emptied
	s.blocked += o.blocked
	s.rearranged += o.rearranged
	s.jokers += o.jokers
}

// runSimGames plays games seeded 0..games-1 with the given number of players.
// Every tenth game is passive.
func runSimGames(t testing.TB, players, games int) simTally {
	t.Helper()
	var tally simTally
	for seed := range games {
		g, err := New(DefaultConfig(players), int64(seed))
		if err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewSource(int64(seed)))
		passive := seed%10 == 9
		turns := 0
		for ; g.Winner == NoWinner; turns++ {
			if turns == simMaxTurns {
				t.Fatalf("%d players, seed %d: no winner after %d turns", players, seed, turns)
			}
			simTurn(t, g, rng, passive)
			checkSimState(t, g)
		}
		res := g.ViewFor(-1).Result
		if res.Reason == ReasonEmptyRack {
			tally.emptied++
		} else {
			tally.blocked++
		}
		for _, s := range res.Stats {
			if s.TilesMoved > 0 {
				tally.rearranged++
				break
			}
		}
		for _, s := range res.Stats {
			if s.JokersPlayed > 0 {
				tally.jokers++
				break
			}
		}
	}
	return tally
}

func TestSimulatedGames(t *testing.T) {
	games := 300
	if testing.Short() {
		games = 30
	}
	var mu sync.Mutex
	var total simTally
	t.Run("players", func(t *testing.T) {
		for players := MinPlayers; players <= MaxPlayers; players++ {
			t.Run(fmt.Sprint(players), func(t *testing.T) {
				t.Parallel()
				tally := runSimGames(t, players, games)
				mu.Lock()
				total.add(tally)
				mu.Unlock()
			})
		}
	})
	if total.emptied == 0 {
		t.Error("no game ended with an emptied rack")
	}
	if total.blocked == 0 {
		t.Error("no game ended blocked")
	}
	if total.rearranged == 0 {
		t.Error("no game rearranged the table (TilesMoved stayed 0)")
	}
	if total.jokers == 0 {
		t.Error("no game played a joker")
	}
}

// cursor reads fuzz input one byte at a time; past the end it reads zeros.
type cursor struct{ data []byte }

func (c *cursor) more() bool { return len(c.data) > 0 }

func (c *cursor) byte() byte {
	if len(c.data) == 0 {
		return 0
	}
	b := c.data[0]
	c.data = c.data[1:]
	return b
}

// int reads a signed byte, so negative and out-of-range indexes occur.
func (c *cursor) int() int { return int(int8(c.byte())) }

// index reads an index into a slice of length n, false if n is 0.
func (c *cursor) index(n int) (int, bool) {
	if n == 0 {
		return 0, false
	}
	return int(c.byte()) % n, true
}

// seat returns the player to move most of the time and a raw value otherwise.
func (c *cursor) seat(g *Game) int {
	if c.byte()%4 == 3 {
		return c.int()
	}
	return g.Current
}

// rawTable builds up to four sets of up to five tiles. Ids run from -4 to 109,
// so invalid ids occur.
func (c *cursor) rawTable() [][]Tile {
	sets := make([][]Tile, c.byte()%5)
	for i := range sets {
		set := make([]Tile, c.byte()%6)
		for j := range set {
			set[j] = Tile(int(c.byte())%(TileCount+8) - 4)
		}
		sets[i] = set
	}
	return sets
}

// mutate changes table a few steps, each one close to a legal table: a tile
// dropped, a rack tile added, sets swapped, split or merged.
func (c *cursor) mutate(table [][]Tile, rack []Tile) [][]Tile {
	for steps := int(c.byte() % 4); steps > 0; steps-- {
		switch c.byte() % 6 {
		case 0:
			i, ok := c.index(len(table))
			if !ok {
				continue
			}
			j, ok := c.index(len(table[i]))
			if !ok {
				continue
			}
			table[i] = slices.Delete(slices.Clone(table[i]), j, j+1)
		case 1, 2:
			i, ok := c.index(len(table))
			r, okRack := c.index(len(rack))
			if !ok || !okRack {
				continue
			}
			if c.byte()%2 == 0 {
				table[i] = append(slices.Clone(table[i]), rack[r])
			} else {
				table[i] = append([]Tile{rack[r]}, table[i]...)
			}
		case 3:
			i, ok := c.index(len(table))
			j, okJ := c.index(len(table))
			if ok && okJ {
				table[i], table[j] = table[j], table[i]
			}
		case 4:
			i, ok := c.index(len(table))
			if !ok {
				continue
			}
			j, ok := c.index(len(table[i]))
			if !ok {
				continue
			}
			left, right := slices.Clone(table[i][:j]), slices.Clone(table[i][j:])
			out := make([][]Tile, 0, len(table)+1)
			out = append(out, table[:i]...)
			out = append(out, left, right)
			table = append(out, table[i+1:]...)
		default:
			if len(table) < 2 {
				continue
			}
			i, _ := c.index(len(table) - 1)
			merged := slices.Concat(table[i], table[i+1])
			table = slices.Concat(table[:i], [][]Tile{merged}, table[i+2:])
		}
	}
	return table
}

// fuzzMaxOps bounds the moves per input, so long inputs stay quick.
const fuzzMaxOps = 200

// FuzzMoves throws arbitrary and near-legal moves at the engine, plus bot turns
// and draws, passes and views. Whatever the input: no panic, Validate keeps
// holding, and a refused move changes nothing.
func FuzzMoves(f *testing.F) {
	f.Add(int64(1), uint8(2), []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
	f.Add(int64(9), uint8(4), []byte{255, 0, 17, 3, 200, 1, 1, 1, 1, 9, 2, 2, 2, 2, 5, 6, 7})
	f.Fuzz(func(t *testing.T, seed int64, players uint8, data []byte) {
		g, err := New(DefaultConfig(MinPlayers+int(players)%(MaxPlayers-MinPlayers+1)), seed)
		if err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewSource(seed))
		c := &cursor{data}
		for ops := 0; c.more() && ops < fuzzMaxOps; ops++ {
			before := cloneGame(g)
			seat := c.seat(g)
			var err error
			switch c.byte() % 6 {
			case 0:
				err = g.Play(seat, c.rawTable())
			case 1:
				table := botTable(g, rng)
				if table == nil {
					table = copyTable(g.Table)
				}
				err = g.Play(seat, c.mutate(table, g.Racks[g.Current]))
			case 2:
				if g.Winner == NoWinner {
					if table := botTable(g, rng); table != nil {
						if err := g.Play(g.Current, table); err != nil {
							t.Fatalf("bot proposal %v refused: %v", table, err)
						}
					}
				}
			case 3:
				err = g.Draw(seat)
			case 4:
				err = g.Pass(seat)
			default:
				_ = g.ViewFor(seat)
			}
			if err != nil && !reflect.DeepEqual(g, before) {
				t.Fatalf("refused move (%v) changed the game", err)
			}
			if err := g.Validate(); err != nil {
				t.Fatalf("invalid state: %v", err)
			}
			_ = g.ViewFor(seat)
		}
	})
}
