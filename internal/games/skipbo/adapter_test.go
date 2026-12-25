package skipbo

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games"
	"github.com/claystation/skipbo/internal/protocol"
)

// deckPool hands out the cards of a full deck, so a test can place exact cards
// and still keep the card-conservation invariant that Validate checks.
type deckPool []Card

func (p *deckPool) take(cards ...Card) []Card {
	out := make([]Card, 0, len(cards))
	for _, c := range cards {
		i := slices.Index(*p, c)
		if i < 0 {
			panic("deckPool: no such card left")
		}
		out = append(out, c)
		*p = slices.Delete(*p, i, i+1)
	}
	return out
}

// rest returns every card not taken yet, and empties the pool.
func (p *deckPool) rest() []Card {
	out := []Card(*p)
	*p = nil
	return out
}

// adapterGame returns a valid game with empty piles. setup must place every
// card, usually by ending with g.Draw = p.rest().
func adapterGame(t *testing.T, players int, setup func(p *deckPool, g *Game)) *Game {
	t.Helper()
	g, err := New(DefaultConfig(players), 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := range g.Players {
		g.Players[i] = Player{Discard: make([][]Card, g.Config.DiscardPiles)}
	}
	g.Build = make([][]Card, g.Config.BuildPiles)
	g.Draw, g.Recycle = nil, nil
	g.Current = 0
	p := deckPool(NewDeck())
	setup(&p, g)
	if len(p) != 0 {
		t.Fatalf("setup left %d cards unplaced", len(p))
	}
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	return g
}

func cardEv(kind string, seat, pile, card int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: kind, Seat: &seat, Pile: &pile, Card: &card}
}

func pileEv(pile int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventPileCleared, Pile: &pile}
}

func turnEv(seat int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventTurnChanged, Seat: &seat}
}

func overEv(seat int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventGameOver, Seat: &seat}
}

// snapshot is the whole unredacted state, for checking that a refused move changed nothing.
func snapshot(t *testing.T, g *Game) string {
	t.Helper()
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDefinitionBasics(t *testing.T) {
	var d Definition
	if d.ID() != "skipbo" {
		t.Errorf("ID = %q", d.ID())
	}
	if lo, hi := d.Players(); lo != 2 || hi != 4 {
		t.Errorf("Players = %d-%d, want 2-4", lo, hi)
	}
	if got, want := d.DefaultSettings(), (protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.TimerOff}); got != want {
		t.Errorf("DefaultSettings = %+v, want %+v", got, want)
	}
	if got := d.TurnTime(protocol.Settings{Timer: protocol.Timer30}); got != 30*time.Second {
		t.Errorf("TurnTime(30s) = %v", got)
	}
	if got := d.TurnTime(protocol.Settings{Timer: protocol.TimerOff}); got != 0 {
		t.Errorf("TurnTime(off) = %v", got)
	}
}

func TestApplySettings(t *testing.T) {
	var d Definition
	base := d.DefaultSettings()
	quick := protocol.Settings{Stock: protocol.StockQuick, Timer: protocol.TimerOff}
	timed := protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.Timer30}
	both := protocol.Settings{Stock: protocol.StockQuick, Timer: protocol.Timer30}
	tests := []struct {
		name    string
		cur     protocol.Settings
		patch   protocol.Settings
		want    protocol.Settings
		wantErr bool
	}{
		{"empty patch keeps base", base, protocol.Settings{}, base, false},
		{"empty patch keeps quick", quick, protocol.Settings{}, quick, false},
		{"stock only", base, protocol.Settings{Stock: protocol.StockQuick}, quick, false},
		{"timer only", base, protocol.Settings{Timer: protocol.Timer30}, timed, false},
		{"both fields", base, protocol.Settings{Stock: protocol.StockQuick, Timer: protocol.Timer30}, both, false},
		{"back to classic", quick, protocol.Settings{Stock: protocol.StockClassic}, base, false},
		{"unknown stock", base, protocol.Settings{Stock: "huge"}, base, true},
		{"unknown timer", base, protocol.Settings{Timer: "10s"}, base, true},
		{"60s timer is Rummikub only", base, protocol.Settings{Timer: protocol.Timer60}, base, true},
		{"120s timer is Rummikub only", base, protocol.Settings{Timer: protocol.Timer120}, base, true},
		{"tiles is Rummikub only", base, protocol.Settings{Tiles: protocol.TilesQuick}, base, true},
		{"tiles with a valid stock", quick, protocol.Settings{Stock: protocol.StockClassic, Tiles: protocol.TilesClassic}, quick, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := d.ApplySettings(tt.cur, tt.patch)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestNewStockAndFirst(t *testing.T) {
	var d Definition
	classic := d.DefaultSettings()
	quick := protocol.Settings{Stock: protocol.StockQuick, Timer: protocol.TimerOff}
	tests := []struct {
		name      string
		settings  protocol.Settings
		testing   games.Testing
		wantStock int
	}{
		{"classic is 30", classic, games.Testing{}, 30},
		{"quick is 15", quick, games.Testing{}, 15},
		{"testing wins over classic", classic, games.Testing{SkipboStock: 3}, 3},
		{"testing wins over quick", quick, games.Testing{SkipboStock: 3}, 3},
		{"empty settings mean classic", protocol.Settings{}, games.Testing{}, 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gm, err := d.New(games.Options{Players: 2, Seed: 7, First: -1, Settings: tt.settings, Testing: tt.testing})
			if err != nil {
				t.Fatal(err)
			}
			r := gm.(*running)
			if r.g.Config.StockSize != tt.wantStock {
				t.Errorf("stock = %d, want %d", r.g.Config.StockSize, tt.wantStock)
			}
			if err := r.g.Validate(); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestNewFirstSeat(t *testing.T) {
	var d Definition
	random, err := d.New(games.Options{Players: 3, Seed: 42, First: -1})
	if err != nil {
		t.Fatal(err)
	}
	for first := range 3 {
		gm, err := d.New(games.Options{Players: 3, Seed: 42, First: first, Settings: d.DefaultSettings()})
		if err != nil {
			t.Fatal(err)
		}
		if gm.Current() != first {
			t.Errorf("First %d: Current = %d", first, gm.Current())
		}
		// The shuffle is the same whoever starts: the same seed deals the same hands.
		if !reflect.DeepEqual(gm.(*running).g.Players, random.(*running).g.Players) {
			t.Errorf("First %d changed the deal", first)
		}
	}
	if _, err := d.New(games.Options{Players: 3, Seed: 42, First: 3}); err == nil {
		t.Error("First past the last seat: want an error")
	}
	if _, err := d.New(games.Options{Players: 5, Seed: 42, First: -1}); err == nil {
		t.Error("five players: want an error")
	}
	if _, err := d.New(games.Options{Players: 2, Seed: 42, First: -1, Settings: protocol.Settings{Stock: "x"}}); err == nil {
		t.Error("unknown stock preset: want an error")
	}
}

func TestPlayEvents(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(p *deckPool, g *Game)
		move   string
		seat   int
		want   []protocol.Event
		over   bool // the game ends with this move
		winner int
	}{
		{
			name: "hand card onto an empty pile",
			setup: func(p *deckPool, g *Game) {
				g.Players[0].Hand = p.take(1)
				g.Draw = p.rest()
			},
			move: `{"kind":"play","from":{"kind":"hand","index":0},"to":0}`,
			want: []protocol.Event{cardEv(protocol.EventCardPlayed, 0, 0, 1)},
		},
		{
			name: "a wild counts as the number needed",
			setup: func(p *deckPool, g *Game) {
				g.Players[0].Hand = p.take(Wild)
				g.Draw = p.rest()
			},
			move: `{"kind":"play","from":{"kind":"hand","index":0},"to":2}`,
			want: []protocol.Event{cardEv(protocol.EventCardPlayed, 0, 2, 0)},
		},
		{
			name: "from a discard pile top",
			setup: func(p *deckPool, g *Game) {
				g.Players[0].Hand = p.take(5)
				g.Players[0].Discard[2] = p.take(2, 1)
				g.Draw = p.rest()
			},
			move: `{"kind":"play","from":{"kind":"discard","index":2},"to":1}`,
			want: []protocol.Event{cardEv(protocol.EventCardPlayed, 0, 1, 1)},
		},
		{
			name: "completing a pile clears it",
			setup: func(p *deckPool, g *Game) {
				g.Build[0] = p.take(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)
				g.Players[0].Hand = p.take(12)
				g.Draw = p.rest()
			},
			move: `{"kind":"play","from":{"kind":"hand","index":0},"to":0}`,
			want: []protocol.Event{cardEv(protocol.EventCardPlayed, 0, 0, 12), pileEv(0)},
		},
		{
			name: "emptying the stock ends the game",
			setup: func(p *deckPool, g *Game) {
				g.Players[0].Stock = p.take(1)
				g.Players[0].Hand = p.take(2)
				g.Draw = p.rest()
			},
			move:   `{"kind":"play","from":{"kind":"stock","index":9},"to":0}`,
			want:   []protocol.Event{cardEv(protocol.EventCardPlayed, 0, 0, 1), overEv(0)},
			over:   true,
			winner: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := adapterGame(t, 2, tt.setup)
			events, err := Wrap(g).Move(tt.seat, json.RawMessage(tt.move))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(events, tt.want) {
				t.Errorf("events = %+v\nwant %+v", events, tt.want)
			}
			if seat, over := Wrap(g).Winner(); over != tt.over || (over && seat != tt.winner) {
				t.Errorf("Winner = %d, %v", seat, over)
			}
		})
	}
}

func TestDiscardEvents(t *testing.T) {
	g := adapterGame(t, 2, func(p *deckPool, g *Game) {
		g.Players[0].Hand = p.take(3, 4)
		g.Players[1].Hand = nil
		g.Draw = p.rest()
	})
	events, err := Wrap(g).Move(0, json.RawMessage(`{"kind":"discard","handIndex":1,"pile":3}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []protocol.Event{cardEv(protocol.EventCardDiscarded, 0, 3, 4), turnEv(1)}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events = %+v\nwant %+v", events, want)
	}
}

func TestPassEvents(t *testing.T) {
	t.Run("turn passes", func(t *testing.T) {
		g := adapterGame(t, 2, func(p *deckPool, g *Game) {
			g.Draw = p.rest()
		})
		events, err := Wrap(g).Move(0, json.RawMessage(`{"kind":"pass"}`))
		if err != nil {
			t.Fatal(err)
		}
		if want := []protocol.Event{turnEv(1)}; !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
	})
	t.Run("a stalemate clears build piles", func(t *testing.T) {
		g := adapterGame(t, 2, func(p *deckPool, g *Game) {
			g.Build[0] = p.take(1, 2)
			g.Players[0].Stock = p.rest() // nothing left to draw or recycle
		})
		r := Wrap(g)
		if _, err := r.Move(0, json.RawMessage(`{"kind":"pass"}`)); err != nil {
			t.Fatal(err)
		}
		events, err := r.Move(1, json.RawMessage(`{"kind":"pass"}`))
		if err != nil {
			t.Fatal(err)
		}
		if want := []protocol.Event{pileEv(0), turnEv(0)}; !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
	})
}

func TestMalformedMoves(t *testing.T) {
	g := adapterGame(t, 2, func(p *deckPool, g *Game) {
		g.Players[0].Hand = p.take(3, 4)
		g.Draw = p.rest()
	})
	bad := []string{
		``,
		`null`,
		`[]`,
		`{}`,
		`{"kind":"fly"}`,
		`{"kind":"pass","extra":1}`,
		`{"kind":"pass"} {}`,
		`{"kind":"pass"}  x`,
		`{"kind":"pass","to":1}`,
		`{"kind":"play","to":1}`,
		`{"kind":"play","from":{"kind":"hand","index":0}}`,
		`{"kind":"play","from":{"kind":"hand"},"to":1}`,
		`{"kind":"play","from":{"kind":"hand","index":-1},"to":1}`,
		`{"kind":"play","from":{"kind":"hand","index":1024},"to":1}`,
		`{"kind":"play","from":{"kind":"discard"},"to":1}`,
		`{"kind":"play","from":{"kind":"fold","index":0},"to":1}`,
		`{"kind":"play","from":{"kind":"hand","index":0,"pile":2},"to":1}`,
		`{"kind":"play","from":{"kind":"hand","index":0},"to":-1}`,
		`{"kind":"play","from":{"kind":"hand","index":0},"to":1024}`,
		`{"kind":"play","from":{"kind":"hand","index":"0"},"to":1}`,
		`{"kind":"play","from":{"kind":"hand","index":0},"to":1,"handIndex":0}`,
		`{"kind":"discard","handIndex":0}`,
		`{"kind":"discard","pile":0}`,
		`{"kind":"discard","handIndex":-1,"pile":0}`,
		`{"kind":"discard","handIndex":0,"pile":1024}`,
		`{"kind":"discard","handIndex":0,"pile":"1"}`,
		`{"kind":"discard","handIndex":0,"pile":0,"to":1}`,
		`{"kind":"discard","handIndex":0,"pile":0,"from":{"kind":"stock"}}`,
	}
	before := snapshot(t, g)
	for _, raw := range bad {
		_, err := Wrap(g).Move(0, json.RawMessage(raw))
		if !errors.Is(err, games.ErrBadMove) {
			t.Errorf("%s: err = %v, want ErrBadMove", raw, err)
		}
		if after := snapshot(t, g); after != before {
			t.Fatalf("%s changed the game", raw)
		}
	}
}

func TestStockIndexIsIgnored(t *testing.T) {
	g := adapterGame(t, 2, func(p *deckPool, g *Game) {
		g.Players[0].Stock = p.take(7, 1)
		g.Draw = p.rest()
	})
	events, err := Wrap(g).Move(0, json.RawMessage(`{"kind":"play","from":{"kind":"stock","index":1000},"to":0}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []protocol.Event{cardEv(protocol.EventCardPlayed, 0, 0, 1)}; !reflect.DeepEqual(events, want) {
		t.Errorf("events = %+v, want %+v", events, want)
	}
}

func TestRefusedMoves(t *testing.T) {
	game := func(t *testing.T) *Game {
		return adapterGame(t, 2, func(p *deckPool, g *Game) {
			g.Players[0].Hand = p.take(5, 3)
			g.Players[1].Hand = p.take(6)
			g.Draw = p.rest()
		})
	}
	tests := []struct {
		name    string
		seat    int
		move    string
		wantIs  error // games sentinel, or nil
		wantMsg string
	}{
		{"not your turn", 1, `{"kind":"pass"}`, games.ErrNotYourTurn, "not your turn"},
		{"seat out of range", 9, `{"kind":"discard","handIndex":0,"pile":0}`, nil, "no such player"},
		{"card does not fit", 0, `{"kind":"play","from":{"kind":"hand","index":0},"to":0}`, nil, "card does not continue the build pile"},
		{"no such hand card", 0, `{"kind":"play","from":{"kind":"hand","index":4},"to":0}`, nil, "no such source"},
		{"no such pile", 0, `{"kind":"play","from":{"kind":"hand","index":0},"to":9}`, nil, "no such pile"},
		{"pass with cards", 0, `{"kind":"pass"}`, nil, "must end the turn by discarding"},
		{"discard to no such pile", 0, `{"kind":"discard","handIndex":0,"pile":9}`, nil, "no such pile"},
		{"discard no such card", 0, `{"kind":"discard","handIndex":5,"pile":0}`, nil, "no such source"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := game(t)
			before := snapshot(t, g)
			_, err := Wrap(g).Move(tt.seat, json.RawMessage(tt.move))
			if err == nil {
				t.Fatal("want an error")
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("err = %v, want %v", err, tt.wantIs)
			}
			if tt.wantIs == nil && errors.Is(err, games.ErrBadMove) {
				t.Errorf("err = %v: a legal-looking move must not be ErrBadMove", err)
			}
			if tt.wantMsg != "" && err.Error() != tt.wantMsg {
				t.Errorf("msg = %q, want %q", err.Error(), tt.wantMsg)
			}
			if after := snapshot(t, g); after != before {
				t.Error("a refused move changed the game")
			}
		})
	}
}

func TestErrorTranslation(t *testing.T) {
	g := adapterGame(t, 2, func(p *deckPool, g *Game) {
		g.Players[0].Hand = p.take(5)
		g.Players[1].Hand = p.take(6)
		g.Draw = p.rest()
	})
	_, err := Wrap(g).Move(1, json.RawMessage(`{"kind":"pass"}`))
	if !errors.Is(err, games.ErrNotYourTurn) || !errors.Is(err, ErrNotYourTurn) {
		t.Errorf("not your turn: %v", err)
	}
	g.Winner = 0
	before := snapshot(t, g)
	_, err = Wrap(g).Move(0, json.RawMessage(`{"kind":"pass"}`))
	if !errors.Is(err, games.ErrGameOver) || !errors.Is(err, ErrGameOver) {
		t.Errorf("game over: %v", err)
	}
	if errors.Is(err, games.ErrNotYourTurn) {
		t.Error("game over must not match ErrNotYourTurn")
	}
	if snapshot(t, g) != before {
		t.Error("a refused move changed the game")
	}
}

func TestAutoMove(t *testing.T) {
	t.Run("discards hand card 0 on pile 0", func(t *testing.T) {
		g := adapterGame(t, 2, func(p *deckPool, g *Game) {
			g.Players[0].Hand = p.take(3, 4)
			g.Draw = p.rest()
		})
		events, err := Wrap(g).AutoMove(0)
		if err != nil {
			t.Fatal(err)
		}
		want := []protocol.Event{cardEv(protocol.EventCardDiscarded, 0, 0, 3), turnEv(1)}
		if !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
	})
	t.Run("passes with an empty hand", func(t *testing.T) {
		g := adapterGame(t, 2, func(p *deckPool, g *Game) {
			g.Draw = p.rest()
		})
		events, err := Wrap(g).AutoMove(0)
		if err != nil {
			t.Fatal(err)
		}
		if want := []protocol.Event{turnEv(1)}; !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
	})
	t.Run("after game over", func(t *testing.T) {
		g := adapterGame(t, 2, func(p *deckPool, g *Game) {
			g.Players[0].Hand = p.take(3)
			g.Draw = p.rest()
		})
		g.Winner = 1
		if _, err := Wrap(g).AutoMove(0); !errors.Is(err, games.ErrGameOver) {
			t.Errorf("err = %v, want ErrGameOver", err)
		}
	})
	t.Run("seat out of range", func(t *testing.T) {
		g := adapterGame(t, 2, func(p *deckPool, g *Game) { g.Draw = p.rest() })
		if _, err := Wrap(g).AutoMove(-1); err == nil {
			t.Error("want an error")
		}
		if _, err := Wrap(g).AutoMove(2); err == nil {
			t.Error("want an error")
		}
	})
}

func TestViewForHasContractFields(t *testing.T) {
	gm, err := Definition{}.New(games.Options{Players: 3, Seed: 5, First: 1})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(gm.ViewFor(0))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"you", "current", "winner", "players", "result"} {
		if _, ok := fields[k]; !ok {
			t.Errorf("view has no %q field", k)
		}
	}
	if string(fields["current"]) != "1" {
		t.Errorf("current = %s", fields["current"])
	}
}
