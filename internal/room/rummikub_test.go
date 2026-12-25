package room

import (
	"encoding/json"
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games/rummikub"
	"github.com/claystation/skipbo/internal/games/rummikub/rummikubtest"
	"github.com/claystation/skipbo/internal/protocol"
)

// Colours as the rummikub package numbers them; a numbered tile is colour*13 + value - 1.
const (
	rkBlack = iota
	rkBlue
	rkOrange
	rkRed
)

func rt(colour, value int) rummikub.Tile { return rummikub.Tile(colour*rummikub.MaxValue + value - 1) }

// rigRummikub returns a game with the given racks and table, opened, with the
// rest of the tiles in the pool, and checks it.
func rigRummikub(t *testing.T, racks, table [][]rummikub.Tile) *rummikub.Game {
	t.Helper()
	g, err := rummikub.New(rummikub.DefaultConfig(len(racks)), 1)
	if err != nil {
		t.Fatal(err)
	}
	used := map[rummikub.Tile]bool{}
	for _, rack := range racks {
		for _, tl := range rack {
			used[tl] = true
		}
	}
	for _, set := range table {
		for _, tl := range set {
			used[tl] = true
		}
	}
	g.Racks, g.Table, g.Pool = racks, table, nil
	for _, tl := range rummikub.NewDeck() {
		if !used[tl] {
			g.Pool = append(g.Pool, tl)
		}
	}
	g.Opened = make([]bool, len(racks))
	for i := range g.Opened {
		g.Opened[i] = true
	}
	g.Current, g.First = 0, 0
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	return g
}

// rummikubRig is a started Rummikub room with a prepared game.
type rummikubRig struct {
	m    *Manager
	code string
	ps   []player
	r    *Room
}

// openRummikub opens a Rummikub room for players, sets the timer when timer is
// not empty and starts a game (the room deals it; callers swap it in).
func openRummikub(t *testing.T, cfg Config, timer string, players int) (*Manager, string, []player, *Room) {
	t.Helper()
	m := newManagerWith(t, cfg)
	host := connect(m)
	host.s.Handle(protocol.ClientMessage{Type: protocol.CreateRoom, Name: "Ada", Game: protocol.GameRummikub})
	j, ok := last[protocol.Joined](host.conn)
	if !ok {
		t.Fatal("host not joined")
	}
	ps := []player{host}
	for i := 1; i < players; i++ {
		p := connect(m)
		p.do(protocol.JoinRoom, []string{"Ada", "Bo", "Cy", "Di"}[i], j.Code)
		ps = append(ps, p)
	}
	if timer != "" {
		host.s.Handle(protocol.ClientMessage{Type: protocol.SetSettings, Settings: &protocol.Settings{Timer: timer}})
	}
	host.do(protocol.StartGame, "", "")
	return m, j.Code, ps, m.find(j.Code)
}

// startRummikub opens a Rummikub room with one player per rack, sets the timer
// when timer is not empty, starts a game and swaps in the prepared one.
func startRummikub(t *testing.T, cfg Config, timer string, racks, table [][]rummikub.Tile) rummikubRig {
	t.Helper()
	m, code, ps, r := openRummikub(t, cfg, timer, len(racks))
	g := rigRummikub(t, racks, table)
	r.exec(func() {
		r.game = rummikub.Wrap(g)
		r.resetTurnTimer()
		r.broadcastGame()
	})
	return rummikubRig{m, code, ps, r}
}

// startSeededRummikub is startRummikub with a fresh engine game dealt from seed.
// It returns the game too: only the room goroutine may touch it, through r.exec.
func startSeededRummikub(t *testing.T, players int, seed int64) (rummikubRig, *rummikub.Game) {
	t.Helper()
	m, code, ps, r := openRummikub(t, DefaultConfig(), "", players)
	g, err := rummikub.New(rummikub.DefaultConfig(players), seed)
	if err != nil {
		t.Fatal(err)
	}
	r.exec(func() {
		r.game = rummikub.Wrap(g)
		r.resetTurnTimer()
		r.broadcastGame()
	})
	return rummikubRig{m, code, ps, r}, g
}

// botMove is the bot's move object for the current seat: its table, else a
// draw, else a pass. Call it on the room goroutine.
func botMove(g *rummikub.Game, rng *rand.Rand) json.RawMessage {
	if table := rummikubtest.Table(g, rng); table != nil {
		raw, _ := json.Marshal(map[string]any{"kind": "play", "sets": table})
		return raw
	}
	if len(g.Pool) > 0 {
		return json.RawMessage(`{"kind":"draw"}`)
	}
	return json.RawMessage(`{"kind":"pass"}`)
}

// rview returns the Rummikub view of the last game_state p received.
func rview(t *testing.T, p player) rummikub.View {
	t.Helper()
	gs, ok := last[protocol.GameState](p.conn)
	if !ok {
		t.Fatal("no game_state")
	}
	v, ok := gs.View.(rummikub.View)
	if !ok {
		t.Fatalf("view is %T, want rummikub.View", gs.View)
	}
	return v
}

// rawMoveMsg is a move message with the game's move object as given.
func rawMoveMsg(raw string) protocol.ClientMessage {
	return protocol.ClientMessage{Type: protocol.Move, Move: json.RawMessage(raw)}
}

// indexOfEvent returns the position of the first event of kind for seat in p's
// messages, or -1.
func indexOfEvent(p player, kind string, seat int) int {
	for i, m := range p.conn.all() {
		if e, ok := m.(protocol.Event); ok && e.Kind == kind && e.Seat != nil && *e.Seat == seat {
			return i
		}
	}
	return -1
}

// The first play of seat 0 in these tests: red 1-4 are ids 39-42.
const winningPlay = `{"kind":"play","sets":[[39,40,41,42]]}`

func TestRummikubGameEndsAndRematchDealsANewOne(t *testing.T) {
	rg := startRummikub(t, DefaultConfig(), "",
		[][]rummikub.Tile{{rt(rkRed, 4)}, {rt(rkBlue, 9), rt(rkBlack, 2)}},
		[][]rummikub.Tile{{rt(rkRed, 1), rt(rkRed, 2), rt(rkRed, 3)}})
	ps := rg.ps
	ps[0].s.Handle(rawMoveMsg(winningPlay))

	for i, p := range ps {
		if !hasEvent(p.conn, protocol.EventGameOver, 0) {
			t.Errorf("player %d got no game_over for seat 0", i)
		}
		v := rview(t, p)
		if v.Winner == nil || *v.Winner != 0 || v.Result == nil || v.Result.Reason != rummikub.ReasonEmptyRack {
			t.Errorf("player %d: winner %v result %+v", i, v.Winner, v.Result)
		}
	}
	if roomOf(t, ps[0]).Phase != protocol.PhaseFinished {
		t.Fatal("room not finished after the win")
	}

	ps[0].do(protocol.Rematch, "", "")
	ps[1].do(protocol.Rematch, "", "")
	if roomOf(t, ps[0]).Phase != protocol.PhasePlaying {
		t.Fatalf("rematch did not start: %+v", roomOf(t, ps[0]))
	}
	v := rview(t, ps[1])
	if v.Game != protocol.GameRummikub || v.Winner != nil || v.Result != nil {
		t.Errorf("rematch view = %+v", v)
	}
	if n := len(v.Players[1].Rack); n != rummikub.DefaultConfig(2).RackSize {
		t.Errorf("rematch deal gave %d tiles, want %d", n, rummikub.DefaultConfig(2).RackSize)
	}
}

// Every message a player receives shows only that player's own rack.
func TestRummikubPlayersNeverSeeAnotherRack(t *testing.T) {
	racks := [][]rummikub.Tile{{rt(rkRed, 4), rt(rkBlue, 7)}, {rt(rkBlack, 9)}, {rt(rkOrange, 2)}}
	rg := startRummikub(t, DefaultConfig(), "", racks,
		[][]rummikub.Tile{{rt(rkRed, 1), rt(rkRed, 2), rt(rkRed, 3)}})
	rg.ps[0].s.Handle(rawMoveMsg(`{"kind":"draw"}`))
	rg.ps[1].s.Handle(rawMoveMsg(`{"kind":"draw"}`))
	rg.ps[2].s.Handle(rawMoveMsg(`{"kind":"pass"}`)) // refused: the pool has tiles

	for you, p := range rg.ps {
		for _, m := range p.conn.all() {
			gs, ok := m.(protocol.GameState)
			if !ok {
				continue
			}
			v := gs.View.(rummikub.View)
			for seat, pv := range v.Players {
				if seat == you {
					if pv.Rack == nil || len(pv.Rack) != pv.RackCount {
						t.Errorf("player %d does not see its own rack: %+v", you, pv)
					}
				} else if pv.Rack != nil {
					t.Errorf("player %d sees seat %d's rack", you, seat)
				}
			}
		}
	}
	if v := rview(t, rg.ps[0]); v.Players[0].RackCount != 3 || v.Pool != len(rummikub.NewDeck())-7-2 {
		t.Errorf("view after a draw = rack %d, pool %d", v.Players[0].RackCount, v.Pool)
	}
}

func TestRummikubReconnectMidGameRestoresTheSeat(t *testing.T) {
	racks := [][]rummikub.Tile{{rt(rkRed, 4)}, {rt(rkBlue, 9), rt(rkBlack, 2)}}
	rg := startRummikub(t, DefaultConfig(), "", racks,
		[][]rummikub.Tile{{rt(rkRed, 1), rt(rkRed, 2), rt(rkRed, 3)}})
	rg.ps[0].s.Handle(rawMoveMsg(`{"kind":"draw"}`)) // Bo's turn now

	back := reconnect(t, rg.m, rg.code, rg.ps[1])
	v := rview(t, back)
	if v.You != 1 || v.Current != 1 || !slices.Equal(v.Players[1].Rack, racks[1]) {
		t.Errorf("rejoined view = you %d, current %d, rack %v", v.You, v.Current, v.Players[1].Rack)
	}
	if v.Players[0].Rack != nil {
		t.Error("rejoined view shows seat 0's rack")
	}
}

func TestRummikubAwaySeatIsPlayedByTheServer(t *testing.T) {
	racks := [][]rummikub.Tile{{rt(rkRed, 4)}, {rt(rkBlue, 9)}}
	rg := startRummikub(t, fastConfig(), "", racks,
		[][]rummikub.Tile{{rt(rkRed, 1), rt(rkRed, 2), rt(rkRed, 3)}})
	rg.ps[0].s.Close() // Ada drops on her turn
	eventually(t, "Ada to be played for and Bo to be on turn", func() bool {
		return hasEvent(rg.ps[1].conn, protocol.EventPlayerAway, 0) && rview(t, rg.ps[1]).Current == 1
	})
	if v := rview(t, rg.ps[1]); v.Players[0].RackCount != 2 {
		t.Errorf("server did not draw for Ada: rack %d", v.Players[0].RackCount)
	}
	if !hasEvent(rg.ps[1].conn, protocol.EventTileDrawn, 0) {
		t.Error("no tile_drawn for the away seat")
	}
}

func TestRummikubTurnTimeoutDrawsOneTileBeforeTheEvent(t *testing.T) {
	racks := [][]rummikub.Tile{{rt(rkRed, 4)}, {rt(rkBlue, 9)}}
	cfg := Config{GraceTimeout: time.Minute, IdleTimeout: time.Minute, TurnTimeout: time.Hour}
	rg := startRummikub(t, cfg, protocol.Timer60, racks,
		[][]rummikub.Tile{{rt(rkRed, 1), rt(rkRed, 2), rt(rkRed, 3)}})
	expire(rg.r)

	timeout := indexOfEvent(rg.ps[1], protocol.EventTurnTimeout, 0)
	drawn := indexOfEvent(rg.ps[1], protocol.EventTileDrawn, 0)
	if timeout < 0 || drawn < 0 || timeout > drawn {
		t.Fatalf("turn_timeout at %d, tile_drawn at %d; want timeout first", timeout, drawn)
	}
	if v := rview(t, rg.ps[1]); v.Current != 1 || v.Players[0].RackCount != 2 {
		t.Errorf("after the timeout: current %d, rack %d", v.Current, v.Players[0].RackCount)
	}
	if roomOf(t, rg.ps[1]).Players[0].Away {
		t.Error("one timeout must not make a seat away")
	}
}

// A blocked game can end on a pass the server makes for an away seat, and the
// winner is the seat with the lower total, not the player who passed.
func TestRummikubBlockedGameEndsWhileTheServerPlaysForAnAwaySeat(t *testing.T) {
	// The two red 1s (ids 39 and 91) are Bo's, so Bo's total is 2 and Ada's 60:
	// Bo wins the block. The table is the eight runs of 1-13 without them.
	var table [][]rummikub.Tile
	for start := 0; start < 2*52; start += 13 {
		var run []rummikub.Tile
		for tl := start; tl < start+13; tl++ {
			if tl != 39 && tl != 91 {
				run = append(run, rummikub.Tile(tl))
			}
		}
		table = append(table, run)
	}
	racks := [][]rummikub.Tile{{104, 105}, {39, 91}}
	rg := startRummikub(t, fastConfig(), "", racks, table)
	rg.ps[1].s.Close()
	eventually(t, "Bo to go away", func() bool { return hasEvent(rg.ps[0].conn, protocol.EventPlayerAway, 1) })

	rg.ps[0].s.Handle(rawMoveMsg(`{"kind":"pass"}`))
	if !hasEvent(rg.ps[0].conn, protocol.EventTurnPassed, 0) {
		t.Fatalf("pass refused: %v", rg.ps[0].conn.all())
	}
	if !hasEvent(rg.ps[0].conn, protocol.EventGameOver, 1) {
		t.Fatalf("no game_over for seat 1 after the server's pass: %v", rg.ps[0].conn.all())
	}
	v := rview(t, rg.ps[0])
	if v.Winner == nil || *v.Winner != 1 || v.Result == nil || v.Result.Reason != rummikub.ReasonBlocked {
		t.Errorf("blocked result: winner %v, result %+v", v.Winner, v.Result)
	}
	if roomOf(t, rg.ps[0]).Phase != protocol.PhaseFinished {
		t.Error("room not finished after the blocked game")
	}
}

// Three players play a whole game through room messages: on each turn the bot
// computes the move on the room goroutine and the seat sends it as a move
// message, until game_over. A rematch then deals a new game.
func TestRummikubThreePlayersPlayAWholeGame(t *testing.T) {
	const seed = 7
	rg, g := startSeededRummikub(t, 3, seed)
	rng := rand.New(rand.NewSource(seed))

	var winner int
	for turns := 0; ; turns++ {
		if turns == 2000 {
			t.Fatal("no game_over after 2000 turns")
		}
		var seat int
		var move json.RawMessage
		over := false
		rg.r.exec(func() {
			if g.Winner != rummikub.NoWinner {
				over, winner = true, g.Winner
				return
			}
			seat = g.Current
			move = botMove(g, rng)
		})
		if over {
			break
		}
		rg.ps[seat].s.Handle(protocol.ClientMessage{Type: protocol.Move, Move: move})
	}

	for i, p := range rg.ps {
		if !hasEvent(p.conn, protocol.EventGameOver, winner) {
			t.Errorf("player %d got no game_over for seat %d", i, winner)
		}
		for _, m := range p.conn.all() {
			if e, ok := m.(protocol.Error); ok {
				t.Errorf("player %d got an error during the game: %+v", i, e)
			}
		}
	}
	v := rview(t, rg.ps[0])
	if v.Winner == nil || *v.Winner != winner || v.Result == nil {
		t.Fatalf("finished view: winner %v, result %v", v.Winner, v.Result)
	}
	if roomOf(t, rg.ps[0]).Phase != protocol.PhaseFinished {
		t.Fatal("room not finished after game_over")
	}

	for _, p := range rg.ps {
		p.do(protocol.Rematch, "", "")
	}
	if roomOf(t, rg.ps[0]).Phase != protocol.PhasePlaying {
		t.Fatal("rematch did not start")
	}
	if v := rview(t, rg.ps[1]); v.Winner != nil || v.Result != nil || len(v.Players[1].Rack) != rummikub.DefaultConfig(3).RackSize {
		t.Errorf("rematch view: winner %v, result %v, rack %d", v.Winner, v.Result, len(v.Players[1].Rack))
	}
}
