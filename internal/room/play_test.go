package room

import (
	"slices"
	"testing"

	"github.com/claystation/skipbo/internal/game"
	"github.com/claystation/skipbo/internal/protocol"
)

// rig is a started two-player game with a prepared state.
type rig struct {
	m    *Manager
	code string
	ps   [2]player
}

func startRiggedWith(t *testing.T, cfg Config, g *game.Game) rig {
	t.Helper()
	m := newManagerWith(t, cfg)
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() { r.game = g; r.broadcastGame() })
	return rig{m, code, [2]player{ps[0], ps[1]}}
}

// startRigged starts a two-player game and swaps in a prepared game state.
func startRigged(t *testing.T, g *game.Game) [2]player {
	t.Helper()
	return startRiggedWith(t, DefaultConfig(), g).ps
}

func riggedGame(stock, hand0, build0 []game.Card) *game.Game {
	return &game.Game{
		Config: game.DefaultConfig(2),
		Players: []game.Player{
			{Stock: stock, Hand: hand0, Discard: make([][]game.Card, 4)},
			{Stock: []game.Card{3, 8, 2}, Hand: []game.Card{1, 4, 4, 9, 0}, Discard: make([][]game.Card, 4)},
		},
		Build:  [][]game.Card{build0, nil, nil, nil},
		Draw:   []game.Card{6, 6, 10, 5, 11, 7, 7},
		Winner: game.NoWinner,
	}
}

func ascending(n int) []game.Card {
	c := make([]game.Card, n)
	for i := range c {
		c[i] = game.Card(i + 1)
	}
	return c
}

// kinds describes the messages a player received after the first n, as
// "event:<kind>" or the message type.
func kinds(f *fakeConn, n int) []string {
	var out []string
	for _, m := range f.all()[n:] {
		switch m := m.(type) {
		case protocol.Event:
			out = append(out, "event:"+m.Kind)
		case protocol.GameState:
			out = append(out, protocol.TypeGameState)
		case protocol.RoomState:
			out = append(out, protocol.TypeRoomState)
		case protocol.Error:
			out = append(out, "error:"+m.Code)
		}
	}
	return out
}

func playMsg(kind string, index, to int) protocol.ClientMessage {
	return protocol.ClientMessage{Type: protocol.Play, From: &protocol.SourceRef{Kind: kind, Index: &index}, To: &to}
}

func discardMsg(hand, pile int) protocol.ClientMessage {
	return protocol.ClientMessage{Type: protocol.Discard, HandIndex: &hand, Pile: &pile}
}

func TestPlayClearsPileAndBroadcastsEventsBeforeState(t *testing.T) {
	ps := startRigged(t, riggedGame([]game.Card{5, 9, 4}, []game.Card{12, 2}, ascending(11)))
	n0, n1 := len(ps[0].conn.all()), len(ps[1].conn.all())

	ps[0].s.Handle(playMsg("hand", 0, 0))

	want := []string{"event:card_played", "event:pile_cleared", protocol.TypeGameState}
	for i, p := range ps {
		n := []int{n0, n1}[i]
		if got := kinds(p.conn, n); !slices.Equal(got, want) {
			t.Errorf("player %d got %v, want %v", i, got, want)
		}
	}
	ev := ps[1].conn.all()[n1].(protocol.Event)
	if *ev.Seat != 0 || *ev.Pile != 0 || *ev.Card != 12 {
		t.Errorf("card_played = seat %d pile %d card %d", *ev.Seat, *ev.Pile, *ev.Card)
	}
	gs, _ := last[protocol.GameState](ps[1].conn)
	if gs.View.Build[0] != 0 || gs.View.Players[0].HandCount != 1 {
		t.Errorf("view after clear = %+v", gs.View)
	}
}

func TestDiscardEndsTurn(t *testing.T) {
	ps := startRigged(t, riggedGame([]game.Card{5, 9, 4}, []game.Card{12, 2}, nil))
	n := len(ps[1].conn.all())

	ps[0].s.Handle(discardMsg(1, 2))

	want := []string{"event:card_discarded", "event:turn_changed", protocol.TypeGameState}
	if got := kinds(ps[1].conn, n); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	gs, _ := last[protocol.GameState](ps[1].conn)
	if gs.View.Current != 1 || gs.View.Players[0].Discard[2][0] != 2 || len(gs.View.Players[1].Hand) != 5 {
		t.Errorf("view = %+v", gs.View)
	}
}

func TestIllegalIntentsOnlyErrorTheSender(t *testing.T) {
	ps := startRigged(t, riggedGame([]game.Card{5, 9, 4}, []game.Card{12, 2}, ascending(11)))
	n0, n1 := len(ps[0].conn.all()), len(ps[1].conn.all())

	tests := []struct {
		name string
		who  int
		msg  protocol.ClientMessage
		want string
	}{
		{"out of turn", 1, playMsg("hand", 0, 0), protocol.ErrNotYourTurn},
		{"card does not fit", 0, playMsg("hand", 1, 0), protocol.ErrIllegalMove}, // 2 on a pile needing 12
		{"stock does not fit", 0, playMsg("stock", 0, 0), protocol.ErrIllegalMove},
		{"hand index out of range", 0, playMsg("hand", 99, 0), protocol.ErrIllegalMove},
		{"empty discard source", 0, playMsg("discard", 0, 0), protocol.ErrIllegalMove},
		{"build pile out of range", 0, playMsg("hand", 0, 9), protocol.ErrIllegalMove},
		{"discard index out of range", 0, discardMsg(99, 0), protocol.ErrIllegalMove},
		{"discard pile out of range", 0, discardMsg(0, 9), protocol.ErrIllegalMove},
		{"pass with cards in hand", 0, protocol.ClientMessage{Type: protocol.Pass}, protocol.ErrIllegalMove},
	}
	for _, tc := range tests {
		ps[tc.who].s.Handle(tc.msg)
		if got := lastError(ps[tc.who].conn); got != tc.want {
			t.Errorf("%s: error %q, want %q", tc.name, got, tc.want)
		}
	}
	// Nothing was broadcast and the state is untouched.
	if got := kinds(ps[0].conn, n0); !slices.Equal(got, []string{
		"error:illegal_move", "error:illegal_move", "error:illegal_move", "error:illegal_move",
		"error:illegal_move", "error:illegal_move", "error:illegal_move", "error:illegal_move",
	}) {
		t.Errorf("player 0 got %v", got)
	}
	if got := kinds(ps[1].conn, n1); !slices.Equal(got, []string{"error:not_your_turn"}) {
		t.Errorf("player 1 got %v", got)
	}
}

func TestWinEndsGame(t *testing.T) {
	rg := startRiggedWith(t, DefaultConfig(), riggedGame([]game.Card{1}, []game.Card{12, 2}, nil))
	ps := rg.ps
	n := len(ps[1].conn.all())

	ps[0].s.Handle(playMsg("stock", 0, 0))

	if st := rg.m.Stats(); st.GamesStarted != 1 || st.GamesFinished != 1 {
		t.Errorf("stats after win: %+v", st)
	}
	want := []string{"event:card_played", "event:game_over", protocol.TypeRoomState, protocol.TypeGameState}
	if got := kinds(ps[1].conn, n); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if r := roomOf(t, ps[1]); r.Phase != protocol.PhaseFinished {
		t.Errorf("phase = %q", r.Phase)
	}
	if gs, _ := last[protocol.GameState](ps[1].conn); gs.View.Winner == nil || *gs.View.Winner != 0 {
		t.Errorf("winner = %v", gs.View.Winner)
	}
	ps[1].s.Handle(playMsg("hand", 0, 0))
	if got := lastError(ps[1].conn); got != protocol.ErrNotInGame {
		t.Errorf("move after game over: %q", got)
	}
}

func TestMovesNeedARunningGame(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].s.Handle(playMsg("hand", 0, 0))
	if got := lastError(ps[0].conn); got != protocol.ErrNotInGame {
		t.Errorf("in lobby: %q", got)
	}
	nobody := connect(m)
	nobody.s.Handle(discardMsg(0, 0))
	if got := lastError(nobody.conn); got != protocol.ErrNotInRoom {
		t.Errorf("no room: %q", got)
	}
}

func TestFinishedRoomIsRemovedWhenEveryoneLeaves(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() {
		r.game = riggedGame([]game.Card{1}, []game.Card{12, 2}, nil)
		r.game.Current = 0
	})
	ps[0].s.Handle(playMsg("stock", 0, 0))
	ps[0].s.Close()
	if m.find(code) == nil {
		t.Fatal("room removed while a player is still connected")
	}
	ps[1].s.Close()
	if m.find(code) != nil {
		t.Error("finished room with nobody connected is still registered")
	}
}

func TestStalemateBreakReportsClearedPiles(t *testing.T) {
	g, err := game.New(game.DefaultConfig(2), 1) // a real game, so the engine has its rng for the reshuffle
	if err != nil {
		t.Fatal(err)
	}
	g.Current, g.Draw, g.Recycle = 0, nil, nil
	g.Build[0] = ascending(3)
	for i := range g.Players {
		g.Players[i].Hand = nil // nobody can draw, so passing is the only move
	}
	ps := startRigged(t, g)
	n := len(ps[1].conn.all())

	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.Pass})
	ps[1].s.Handle(protocol.ClientMessage{Type: protocol.Pass})

	want := []string{"event:turn_changed", protocol.TypeGameState, "event:pile_cleared", "event:turn_changed", protocol.TypeGameState}
	if got := kinds(ps[1].conn, n); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestRematchReturnsToTheLobbyWithTheSamePlayers(t *testing.T) {
	ps := startRigged(t, riggedGame([]game.Card{1}, []game.Card{12, 2}, nil))
	ps[0].s.Handle(playMsg("stock", 0, 0)) // Ada wins

	ps[1].do(protocol.Rematch, "", "")

	for i, p := range ps {
		r := roomOf(t, p)
		if r.Phase != protocol.PhaseLobby || len(r.Players) != 2 || r.You != i {
			t.Errorf("player %d: room = %+v", i, r)
		}
	}
	ps[1].do(protocol.Rematch, "", "") // a second ask is a no-op
	if got := lastError(ps[1].conn); got == protocol.ErrGameStarted || got == protocol.ErrNotInGame {
		t.Errorf("repeat rematch: %q", got)
	}
	ps[0].do(protocol.StartGame, "", "")
	if r := roomOf(t, ps[1]); r.Phase != protocol.PhasePlaying {
		t.Errorf("second game: phase = %q", r.Phase)
	}
	gs, _ := last[protocol.GameState](ps[1].conn)
	if gs.View.Winner != nil || slices.Max(gs.View.Build) != 0 { // the first player is random
		t.Errorf("second game did not start fresh: %+v", gs.View)
	}
}

func TestRematchDropsPlayersWhoAreGone(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada", "Bo", "Cy")
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() {
		r.game = riggedGame([]game.Card{1}, []game.Card{12}, nil)
		r.game.Players = append(r.game.Players, game.Player{Stock: []game.Card{4}, Hand: []game.Card{5}, Discard: make([][]game.Card, 4)})
		r.broadcastGame()
	})
	ps[2].s.Handle(protocol.ClientMessage{Type: protocol.Leave}) // Cy forfeits
	ps[0].s.Handle(playMsg("stock", 0, 0))                       // Ada wins

	ps[1].do(protocol.Rematch, "", "")

	rs := roomOf(t, ps[1])
	if rs.Phase != protocol.PhaseLobby || len(rs.Players) != 2 {
		t.Errorf("room = %+v", rs)
	}
}

func TestRematchNeedsAFinishedGame(t *testing.T) {
	ps := startRigged(t, riggedGame([]game.Card{5, 9, 4}, []game.Card{12, 2}, nil))
	ps[0].do(protocol.Rematch, "", "")
	if got := lastError(ps[0].conn); got != protocol.ErrGameStarted {
		t.Errorf("mid-game rematch: %q", got)
	}
	nobody := connect(newManager(t))
	nobody.do(protocol.Rematch, "", "")
	if got := lastError(nobody.conn); got != protocol.ErrNotInRoom {
		t.Errorf("no room: %q", got)
	}
}
