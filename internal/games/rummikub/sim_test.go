package rummikub_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/claystation/skipbo/internal/games/rummikub"
	"github.com/claystation/skipbo/internal/games/rummikub/rummikubtest"
)

// simTurn lets the current seat act: the bot's table if it has one, else a
// draw, else a pass. A passive game never plays, so it ends blocked.
func simTurn(t testing.TB, g *rummikub.Game, rng *rand.Rand, passive bool) {
	t.Helper()
	seat := g.Current
	var table [][]rummikub.Tile
	if !passive {
		table = rummikubtest.Table(g, rng)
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
func checkSimState(t testing.TB, g *rummikub.Game) {
	t.Helper()
	if err := g.Validate(); err != nil {
		t.Fatalf("invalid state: %v", err)
	}
	for seat := -1; seat <= len(g.Racks); seat++ {
		_ = g.ViewFor(seat)
	}
	if g.Winner == rummikub.NoWinner {
		return
	}
	res := g.ViewFor(-1).Result
	if res == nil {
		t.Fatal("finished game has no result")
		return // staticcheck does not know that testing.TB's Fatal never returns
	}
	sum := 0
	for _, s := range res.Stats {
		sum += s.Score
	}
	if sum != 0 {
		t.Errorf("scores sum to %d, want 0", sum)
	}
	want := rummikub.ReasonBlocked
	if len(g.Racks[g.Winner]) == 0 {
		want = rummikub.ReasonEmptyRack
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
		g, err := rummikub.New(rummikub.DefaultConfig(players), int64(seed))
		if err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewSource(int64(seed)))
		passive := seed%10 == 9
		turns := 0
		for ; g.Winner == rummikub.NoWinner; turns++ {
			if turns == simMaxTurns {
				t.Fatalf("%d players, seed %d: no winner after %d turns", players, seed, turns)
			}
			simTurn(t, g, rng, passive)
			checkSimState(t, g)
		}
		res := g.ViewFor(-1).Result
		if res.Reason == rummikub.ReasonEmptyRack {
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
		for players := rummikub.MinPlayers; players <= rummikub.MaxPlayers; players++ {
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
func (c *cursor) seat(g *rummikub.Game) int {
	if c.byte()%4 == 3 {
		return c.int()
	}
	return g.Current
}

// rawTable builds up to four sets of up to five tiles. Ids run from -4 to 109,
// so invalid ids occur.
func (c *cursor) rawTable() [][]rummikub.Tile {
	sets := make([][]rummikub.Tile, c.byte()%5)
	for i := range sets {
		set := make([]rummikub.Tile, c.byte()%6)
		for j := range set {
			set[j] = rummikub.Tile(int(c.byte())%(rummikub.TileCount+8) - 4)
		}
		sets[i] = set
	}
	return sets
}

// mutate changes table a few steps, each one close to a legal table: a tile
// dropped, a rack tile added, sets swapped, split or merged.
func (c *cursor) mutate(table [][]rummikub.Tile, rack []rummikub.Tile) [][]rummikub.Tile {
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
				table[i] = append([]rummikub.Tile{rack[r]}, table[i]...)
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
			out := make([][]rummikub.Tile, 0, len(table)+1)
			out = append(out, table[:i]...)
			out = append(out, left, right)
			table = append(out, table[i+1:]...)
		default:
			if len(table) < 2 {
				continue
			}
			i, _ := c.index(len(table) - 1)
			merged := slices.Concat(table[i], table[i+1])
			table = slices.Concat(table[:i], [][]rummikub.Tile{merged}, table[i+2:])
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
		g, err := rummikub.New(rummikub.DefaultConfig(rummikub.MinPlayers+int(players)%(rummikub.MaxPlayers-rummikub.MinPlayers+1)), seed)
		if err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewSource(seed))
		c := &cursor{data}
		for ops := 0; c.more() && ops < fuzzMaxOps; ops++ {
			before := rummikub.CloneGame(g)
			seat := c.seat(g)
			var err error
			switch c.byte() % 6 {
			case 0:
				err = g.Play(seat, c.rawTable())
			case 1:
				table := rummikubtest.Table(g, rng)
				if table == nil {
					table = copyTable(g.Table)
				}
				err = g.Play(seat, c.mutate(table, g.Racks[g.Current]))
			case 2:
				if g.Winner == rummikub.NoWinner {
					if table := rummikubtest.Table(g, rng); table != nil {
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

// copyTable returns a deep copy of table.
func copyTable(table [][]rummikub.Tile) [][]rummikub.Tile {
	out := make([][]rummikub.Tile, len(table))
	for i, set := range table {
		out[i] = slices.Clone(set)
	}
	return out
}
