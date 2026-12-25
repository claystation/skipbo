package skipbo

import (
	"math/rand"
	"testing"
)

const maxTurns = 20000 // far above any real game; hitting it means the game stalled

type play struct {
	from  Source
	build int
}

// legalPlays lists every play the current player may make right now.
func legalPlays(g *Game) []play {
	p := &g.Players[g.Current]
	var sources []Source
	for i := range p.Hand {
		sources = append(sources, Source{FromHand, i})
	}
	if len(p.Stock) > 0 {
		sources = append(sources, Source{FromStock, 0})
	}
	for i, d := range p.Discard {
		if len(d) > 0 {
			sources = append(sources, Source{FromDiscard, i})
		}
	}
	var out []play
	for _, s := range sources {
		pile, pos, _ := p.source(s)
		for b, bp := range g.Build {
			if fits((*pile)[pos], bp) {
				out = append(out, play{s, b})
			}
		}
	}
	return out
}

// playBotTurn plays one full turn with random legal moves, always taking a
// stock play when one exists. It stops early if the game is won.
func playBotTurn(t testing.TB, g *Game, rng *rand.Rand) {
	t.Helper()
	for g.Winner == NoWinner {
		plays := legalPlays(g)
		var stock []play
		for _, pl := range plays {
			if pl.from.Kind == FromStock {
				stock = append(stock, pl)
			}
		}
		switch {
		case len(stock) > 0:
			pl := stock[rng.Intn(len(stock))]
			mustOK(t, g.Play(g.Current, pl.from, pl.build))
		case len(plays) > 0 && rng.Intn(4) > 0:
			pl := plays[rng.Intn(len(plays))]
			mustOK(t, g.Play(g.Current, pl.from, pl.build))
		case len(g.Players[g.Current].Hand) == 0:
			mustOK(t, g.Pass(g.Current))
			return
		default:
			hand := g.Players[g.Current].Hand
			mustOK(t, g.Discard(g.Current, rng.Intn(len(hand)), rng.Intn(g.Config.DiscardPiles)))
			return
		}
	}
}

func mustOK(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("legal move rejected: %v", err)
	}
}

func TestRandomGamesTerminateWithAWinner(t *testing.T) {
	games := 1500
	if testing.Short() {
		games = 150
	}
	for players := MinPlayers; players <= MaxPlayers; players++ {
		for seed := int64(0); seed < int64(games); seed++ {
			g, err := New(DefaultConfig(players), seed)
			if err != nil {
				t.Fatal(err)
			}
			rng := rand.New(rand.NewSource(seed))
			for turns := 0; g.Winner == NoWinner; turns++ {
				if turns == maxTurns {
					t.Fatalf("%d players, seed %d: no winner after %d turns", players, seed, turns)
				}
				playBotTurn(t, g, rng)
				if err := g.Validate(); err != nil {
					t.Fatalf("%d players, seed %d, turn %d: %v", players, seed, turns, err)
				}
			}
			if len(g.Players[g.Winner].Stock) != 0 {
				t.Fatalf("seed %d: winner %d still has stock cards", seed, g.Winner)
			}
		}
	}
}

// FuzzMoves throws arbitrary (often illegal) moves at the engine. Whatever
// the input, it must not panic and cards must be conserved.
func FuzzMoves(f *testing.F) {
	f.Add(int64(1), uint8(2), []byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add(int64(9), uint8(4), []byte{255, 0, 17, 3, 200, 1, 1, 1, 1, 9})
	f.Fuzz(func(t *testing.T, seed int64, players uint8, ops []byte) {
		g, err := New(DefaultConfig(MinPlayers+int(players)%(MaxPlayers-MinPlayers+1)), seed)
		if err != nil {
			t.Fatal(err)
		}
		// Indexes are decoded as signed so negative and out-of-range values are exercised.
		arg := func(b byte) int { return int(int8(b)) }
		// Mostly target the player to move so Discard/Pass get past the turn check;
		// the raw index still exercises ErrBadPlayer and ErrNotYourTurn.
		seat := func(a int) int {
			if a%4 == 3 {
				return a
			}
			return g.Current
		}
		for len(ops) >= 4 {
			op, a, b, c := ops[0], arg(ops[1]), arg(ops[2]), arg(ops[3])
			ops = ops[4:]
			switch op % 3 {
			case 0:
				_ = g.Play(g.Current, Source{SourceKind(op / 3 % 4), a}, b)
			case 1:
				_ = g.Discard(seat(a), b, c)
			default:
				_ = g.Pass(seat(a))
			}
			if err := g.Validate(); err != nil {
				t.Fatalf("after op %d: %v", op, err)
			}
			_ = g.ViewFor(a)
		}
	})
}
