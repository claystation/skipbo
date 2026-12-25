package rummikub

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games"
	"github.com/claystation/skipbo/internal/protocol"
)

func rawMove(s string) json.RawMessage { return json.RawMessage(s) }

func seatEv(kind string, seat int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: kind, Seat: &seat}
}

func countEv(kind string, seat, count int) protocol.Event {
	e := seatEv(kind, seat)
	e.Count = &count
	return e
}

func TestDefinitionBasics(t *testing.T) {
	var d Definition
	if d.ID() != protocol.GameRummikub {
		t.Errorf("ID = %q", d.ID())
	}
	if lo, hi := d.Players(); lo != 2 || hi != 4 {
		t.Errorf("Players = %d-%d, want 2-4", lo, hi)
	}
	want := protocol.Settings{Tiles: protocol.TilesClassic, Timer: protocol.TimerOff}
	if got := d.DefaultSettings(); got != want {
		t.Errorf("DefaultSettings = %+v, want %+v", got, want)
	}
	for timer, want := range map[string]time.Duration{
		protocol.TimerOff: 0, protocol.Timer60: time.Minute, protocol.Timer120: 2 * time.Minute,
	} {
		if got := d.TurnTime(protocol.Settings{Timer: timer}); got != want {
			t.Errorf("TurnTime(%s) = %v, want %v", timer, got, want)
		}
	}
}

func TestApplySettings(t *testing.T) {
	var d Definition
	base := d.DefaultSettings()
	quick := protocol.Settings{Tiles: protocol.TilesQuick, Timer: protocol.TimerOff}
	timed := protocol.Settings{Tiles: protocol.TilesClassic, Timer: protocol.Timer120}
	tests := []struct {
		name    string
		cur     protocol.Settings
		patch   protocol.Settings
		want    protocol.Settings
		wantErr bool
	}{
		{"empty patch keeps base", base, protocol.Settings{}, base, false},
		{"tiles only", base, protocol.Settings{Tiles: protocol.TilesQuick}, quick, false},
		{"timer only", base, protocol.Settings{Timer: protocol.Timer120}, timed, false},
		{"60s timer", base, protocol.Settings{Timer: protocol.Timer60}, protocol.Settings{Tiles: protocol.TilesClassic, Timer: protocol.Timer60}, false},
		{"30s timer is Skip-Bo only", base, protocol.Settings{Timer: protocol.Timer30}, base, true},
		{"unknown timer", base, protocol.Settings{Timer: "10s"}, base, true},
		{"stock is refused", base, protocol.Settings{Stock: protocol.StockQuick}, base, true},
		{"unknown tiles", base, protocol.Settings{Tiles: "huge"}, base, true},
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

func TestNewDealsTheRulesAndTheTestingOverrides(t *testing.T) {
	var d Definition
	tests := []struct {
		name     string
		players  int
		settings protocol.Settings
		testing  games.Testing
		rack     int
		meld     int
	}{
		{"classic 2", 2, protocol.Settings{}, games.Testing{}, 14, 30},
		{"classic 4", 4, protocol.Settings{}, games.Testing{}, 14, 30},
		{"quick", 3, protocol.Settings{Tiles: protocol.TilesQuick}, games.Testing{}, quickRack, 30},
		{"rack override beats quick", 2, protocol.Settings{Tiles: protocol.TilesQuick}, games.Testing{RummikubRack: 5}, 5, 30},
		{"meld override", 2, protocol.Settings{}, games.Testing{RummikubMeld: 12}, 14, 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, err := d.New(games.Options{Players: tt.players, Seed: 1, First: -1, Settings: tt.settings, Testing: tt.testing})
			if err != nil {
				t.Fatal(err)
			}
			eg := g.(*running).g
			if eg.Config.RackSize != tt.rack || eg.Config.InitialMeld != tt.meld {
				t.Errorf("config %+v, want rack %d meld %d", eg.Config, tt.rack, tt.meld)
			}
			for seat, rack := range eg.Racks {
				if len(rack) != tt.rack {
					t.Errorf("seat %d has %d tiles, want %d", seat, len(rack), tt.rack)
				}
			}
		})
	}
}

func TestNewFirstSeatSetsCurrentAndFirst(t *testing.T) {
	var d Definition
	g, err := d.New(games.Options{Players: 3, Seed: 7, First: 2})
	if err != nil {
		t.Fatal(err)
	}
	eg := g.(*running).g
	if g.Current() != 2 || eg.First != 2 {
		t.Errorf("Current %d, First %d; want 2 and 2", g.Current(), eg.First)
	}
	if _, err := d.New(games.Options{Players: 3, Seed: 7, First: 3}); err == nil {
		t.Error("first seat 3 of 3 players: want an error")
	}
	if _, err := d.New(games.Options{Players: 3, Seed: 7, First: -1}); err != nil {
		t.Errorf("negative first: %v", err)
	}
}

func TestNewRefusesOversizedRacksWithoutPanicking(t *testing.T) {
	var d Definition
	for _, rack := range []int{106, 1 << 40, 1<<63 - 1} {
		if _, err := d.New(games.Options{Players: 4, Seed: 1, First: -1, Testing: games.Testing{RummikubRack: rack}}); err == nil {
			t.Errorf("rack %d: want an error", rack)
		}
	}
	if _, err := d.New(games.Options{Players: 2, Seed: 1, First: -1, Testing: games.Testing{RummikubRack: 52}}); err != nil {
		t.Errorf("rack 52 for two players: %v", err)
	}
	if _, err := d.New(games.Options{Players: 2, Seed: 1, First: -1, Testing: games.Testing{RummikubRack: 53}}); err == nil {
		t.Error("rack 53 for two players: want an error (106 tiles would leave no pool)")
	}
}

// runningGame builds a game with the given racks and table; the pool gets the rest.
func runningGame(t *testing.T, racks, table [][]Tile) *running {
	t.Helper()
	return Wrap(buildGame(t, racks, table)).(*running)
}

func TestPlayEventsAndWin(t *testing.T) {
	r := runningGame(t,
		[][]Tile{{tile(red, 4)}, {tile(blue, 9)}},
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
	events, err := r.Move(0, rawMove(`{"kind":"play","sets":[[39,40,41,42]]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []protocol.Event{countEv(protocol.EventTilesPlayed, 0, 1), seatEv(protocol.EventGameOver, 0)}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events = %+v, want %+v", events, want)
	}
	if seat, over := r.Winner(); !over || seat != 0 {
		t.Errorf("winner %d, over %v", seat, over)
	}
}

func TestPlayCountsOnlyTilesThatLeftTheRack(t *testing.T) {
	r := runningGame(t,
		[][]Tile{{tile(red, 4), tile(red, 5), tile(blue, 9)}, {tile(blue, 8)}},
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
	events, err := r.Move(0, rawMove(`{"kind":"play","sets":[[39,40,41,42,43]]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []protocol.Event{countEv(protocol.EventTilesPlayed, 0, 2), seatEv(protocol.EventTurnChanged, 1)}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events = %+v, want %+v", events, want)
	}
}

func TestDrawAndPassEvents(t *testing.T) {
	r := runningGame(t,
		[][]Tile{{tile(red, 4)}, {tile(blue, 9)}},
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
	events, err := r.Move(0, rawMove(`{"kind":"draw"}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []protocol.Event{seatEv(protocol.EventTileDrawn, 0), seatEv(protocol.EventTurnChanged, 1)}; !reflect.DeepEqual(events, want) {
		t.Errorf("draw events = %+v, want %+v", events, want)
	}
	// The pool is not empty, so seat 1 cannot pass.
	if _, err := r.Move(1, rawMove(`{"kind":"pass"}`)); err == nil {
		t.Error("pass with tiles in the pool: want an error")
	}
}

func TestBlockedGameEndsOnAPassByAnotherSeat(t *testing.T) {
	// Seat 0 holds two jokers (60), seat 1 a 1: seat 1 wins the blocked game, although seat 0 passes first.
	g := buildEmptyPoolGame(t, []Tile{joker1, joker2}, []Tile{tile(red, 1)})
	g.First, g.Current = 0, 0
	r := Wrap(g).(*running)
	events, err := r.Move(0, rawMove(`{"kind":"pass"}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []protocol.Event{seatEv(protocol.EventTurnPassed, 0), seatEv(protocol.EventTurnChanged, 1)}; !reflect.DeepEqual(events, want) {
		t.Fatalf("first pass events = %+v, want %+v", events, want)
	}
	events, err = r.AutoMove(1)
	if err != nil {
		t.Fatal(err)
	}
	want := []protocol.Event{seatEv(protocol.EventTurnPassed, 1), seatEv(protocol.EventGameOver, 1)}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("blocking pass events = %+v, want %+v", events, want)
	}
}

func TestAutoMoveDrawsWhilePoolHasTiles(t *testing.T) {
	r := runningGame(t,
		[][]Tile{{tile(red, 4)}, {tile(blue, 9)}},
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
	before := len(r.g.Pool)
	events, err := r.AutoMove(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.g.Racks[0]) != 2 || len(r.g.Pool) != before-1 {
		t.Errorf("draw did not take one tile: rack %d, pool %d", len(r.g.Racks[0]), len(r.g.Pool))
	}
	if want := []protocol.Event{seatEv(protocol.EventTileDrawn, 0), seatEv(protocol.EventTurnChanged, 1)}; !reflect.DeepEqual(events, want) {
		t.Errorf("events = %+v, want %+v", events, want)
	}
	if _, err := r.AutoMove(9); !errors.Is(err, ErrBadPlayer) {
		t.Errorf("AutoMove(9) = %v, want ErrBadPlayer", err)
	}
}

func TestMalformedMovesAreBadMoveAndChangeNothing(t *testing.T) {
	tooManySets := "[" + strings.TrimSuffix(strings.Repeat("[0],", TileCount+1), ",") + "]"
	tooManyTiles := "[[" + strings.TrimSuffix(strings.Repeat("0,", TileCount+1), ",") + "]]"
	tests := []struct {
		name string
		move string
	}{
		{"not JSON", `{"kind":`},
		{"trailing data", `{"kind":"draw"} {}`},
		{"unknown field", `{"kind":"draw","extra":1}`},
		{"unknown kind", `{"kind":"dance"}`},
		{"no kind", `{}`},
		{"draw with sets", `{"kind":"draw","sets":[]}`},
		{"draw with null sets", `{"kind":"draw","sets":null}`},
		{"pass with sets", `{"kind":"pass","sets":[[0]]}`},
		{"play without sets", `{"kind":"play"}`},
		{"play with null sets", `{"kind":"play","sets":null}`},
		{"play with empty sets", `{"kind":"play","sets":[]}`},
		{"empty set", `{"kind":"play","sets":[[]]}`},
		{"null set", `{"kind":"play","sets":[null]}`},
		{"null id", `{"kind":"play","sets":[[null]]}`},
		{"null id after a number", `{"kind":"play","sets":[[0,null]]}`},
		{"id too big", `{"kind":"play","sets":[[106]]}`},
		{"negative id", `{"kind":"play","sets":[[-1]]}`},
		{"fractional id", `{"kind":"play","sets":[[0.5]]}`},
		{"string id", `{"kind":"play","sets":[["0"]]}`},
		{"too many sets", `{"kind":"play","sets":` + tooManySets + `}`},
		{"too many tiles", `{"kind":"play","sets":` + tooManyTiles + `}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := runningGame(t,
				[][]Tile{{tile(red, 4)}, {tile(blue, 9)}},
				[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
			before := snapshot(t, r.g)
			_, err := r.Move(0, rawMove(tt.move))
			if !errors.Is(err, games.ErrBadMove) {
				t.Fatalf("err = %v, want ErrBadMove", err)
			}
			if after := snapshot(t, r.g); after != before {
				t.Error("a malformed move changed the game")
			}
		})
	}
}

// snapshot is the whole unredacted state, to check that a refused move changed nothing.
func snapshot(t *testing.T, g *Game) string {
	t.Helper()
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRefusedMovesKeepTheGameSentinels(t *testing.T) {
	tests := []struct {
		name    string
		seat    int
		move    string
		wantIs  error
		wantMsg string
	}{
		{"not your turn", 1, `{"kind":"draw"}`, games.ErrNotYourTurn, "it is not your turn"},
		{"tile not available", 0, `{"kind":"play","sets":[[39,40,41,42,46]]}`, nil, ""},
		{"nothing played", 0, `{"kind":"play","sets":[[39,40,41]]}`, nil, "at least one tile"},
		{"invalid set", 0, `{"kind":"play","sets":[[39,40,41,42],[43,44]]}`, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := runningGame(t,
				[][]Tile{{tile(red, 4)}, {tile(blue, 9)}},
				[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
			before := snapshot(t, r.g)
			_, err := r.Move(tt.seat, rawMove(tt.move))
			if err == nil {
				t.Fatal("want an error")
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("err = %v, want %v", err, tt.wantIs)
			}
			if errors.Is(err, games.ErrBadMove) {
				t.Errorf("err %v is a malformed move; the move was well formed", err)
			}
			if tt.wantMsg != "" && !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("message %q, want it to contain %q", err, tt.wantMsg)
			}
			if after := snapshot(t, r.g); after != before {
				t.Error("a refused move changed the game")
			}
		})
	}
}

func TestGameOverRefusesEveryMove(t *testing.T) {
	r := runningGame(t,
		[][]Tile{{tile(red, 4)}, {tile(blue, 9)}},
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
	if _, err := r.Move(0, rawMove(`{"kind":"play","sets":[[39,40,41,42]]}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Move(0, rawMove(`{"kind":"draw"}`)); !errors.Is(err, games.ErrGameOver) {
		t.Errorf("err = %v, want games.ErrGameOver", err)
	}
}

func TestViewForHasContractFields(t *testing.T) {
	r := runningGame(t,
		[][]Tile{{tile(red, 4)}, {tile(blue, 9)}},
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
	b, err := json.Marshal(r.ViewFor(0))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"game", "you", "current", "winner", "players", "result"} {
		if _, ok := fields[k]; !ok {
			t.Errorf("view has no %q field: %s", k, b)
		}
	}
}

func TestAdapterRejectsBadSeats(t *testing.T) {
	r := runningGame(t,
		[][]Tile{{tile(red, 4)}, {tile(blue, 9)}},
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}})
	if _, err := r.Move(9, rawMove(`{"kind":"draw"}`)); !errors.Is(err, ErrBadPlayer) {
		t.Errorf("err = %v, want ErrBadPlayer", err)
	}
	if _, err := r.Move(-1, rawMove(`{"kind":"play","sets":[[39,40,41,42]]}`)); !errors.Is(err, ErrBadPlayer) {
		t.Errorf("err = %v, want ErrBadPlayer", err)
	}
}
