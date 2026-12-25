package room

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

// rig is a started two-player game with a prepared state.
type rig struct {
	m    *Manager
	code string
	ps   [2]player
}

func startRiggedWith(t *testing.T, cfg Config, g *skipbo.Game) rig {
	t.Helper()
	m := newManagerWith(t, cfg)
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() { r.game = skipbo.Wrap(g); r.broadcastGame() })
	return rig{m, code, [2]player{ps[0], ps[1]}}
}

// startRigged starts a two-player game and swaps in a prepared game state.
func startRigged(t *testing.T, g *skipbo.Game) [2]player {
	t.Helper()
	return startRiggedWith(t, DefaultConfig(), g).ps
}

func riggedGame(stock, hand0, build0 []skipbo.Card) *skipbo.Game {
	return &skipbo.Game{
		Config: skipbo.DefaultConfig(2),
		Players: []skipbo.Player{
			{Stock: stock, Hand: hand0, Discard: make([][]skipbo.Card, 4)},
			{Stock: []skipbo.Card{3, 8, 2}, Hand: []skipbo.Card{1, 4, 4, 9, 0}, Discard: make([][]skipbo.Card, 4)},
		},
		Build:  [][]skipbo.Card{build0, nil, nil, nil},
		Draw:   []skipbo.Card{6, 6, 10, 5, 11, 7, 7},
		Winner: skipbo.NoWinner,
	}
}

func ascending(n int) []skipbo.Card {
	c := make([]skipbo.Card, n)
	for i := range c {
		c[i] = skipbo.Card(i + 1)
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

// moveMsg wraps a Skip-Bo move object in the generic move message.
func moveMsg(move map[string]any) protocol.ClientMessage {
	raw, err := json.Marshal(move)
	if err != nil {
		panic(err) // maps of strings and ints always marshal
	}
	return protocol.ClientMessage{Type: protocol.Move, Move: raw}
}

func playMsg(kind string, index, to int) protocol.ClientMessage {
	from := map[string]any{"kind": kind}
	if kind != "stock" {
		from["index"] = index
	}
	return moveMsg(map[string]any{"kind": "play", "from": from, "to": to})
}

func discardMsg(hand, pile int) protocol.ClientMessage {
	return moveMsg(map[string]any{"kind": "discard", "handIndex": hand, "pile": pile})
}

func passMsg() protocol.ClientMessage { return moveMsg(map[string]any{"kind": "pass"}) }

func TestPlayClearsPileAndBroadcastsEventsBeforeState(t *testing.T) {
	ps := startRigged(t, riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, ascending(11)))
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
	if viewOf(gs).Build[0] != 0 || viewOf(gs).Players[0].HandCount != 1 {
		t.Errorf("view after clear = %+v", viewOf(gs))
	}
}

func TestDiscardEndsTurn(t *testing.T) {
	ps := startRigged(t, riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, nil))
	n := len(ps[1].conn.all())

	ps[0].s.Handle(discardMsg(1, 2))

	want := []string{"event:card_discarded", "event:turn_changed", protocol.TypeGameState}
	if got := kinds(ps[1].conn, n); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	gs, _ := last[protocol.GameState](ps[1].conn)
	if viewOf(gs).Current != 1 || viewOf(gs).Players[0].Discard[2][0] != 2 || len(viewOf(gs).Players[1].Hand) != 5 {
		t.Errorf("view = %+v", viewOf(gs))
	}
}

func TestIllegalIntentsOnlyErrorTheSender(t *testing.T) {
	ps := startRigged(t, riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, ascending(11)))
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
		{"pass with cards in hand", 0, passMsg(), protocol.ErrIllegalMove},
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
	rg := startRiggedWith(t, DefaultConfig(), riggedGame([]skipbo.Card{1}, []skipbo.Card{12, 2}, nil))
	ps := rg.ps
	n := len(ps[1].conn.all())

	ps[0].s.Handle(playMsg("stock", 0, 0))

	if st := rg.m.Stats(); st.GamesStarted != 1 || st.GamesFinished != 1 || st.GamesActive != 0 {
		t.Errorf("stats after win: %+v", st)
	}
	want := []string{"event:card_played", "event:game_over", protocol.TypeRoomState, protocol.TypeGameState}
	if got := kinds(ps[1].conn, n); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if r := roomOf(t, ps[1]); r.Phase != protocol.PhaseFinished {
		t.Errorf("phase = %q", r.Phase)
	}
	if gs, _ := last[protocol.GameState](ps[1].conn); viewOf(gs).Winner == nil || *viewOf(gs).Winner != 0 {
		t.Errorf("winner = %v", viewOf(gs).Winner)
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
		r.game = skipbo.Wrap(riggedGame([]skipbo.Card{1}, []skipbo.Card{12, 2}, nil))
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
	g, err := skipbo.New(skipbo.DefaultConfig(2), 1) // a real game, so the engine has its rng for the reshuffle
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

	ps[0].s.Handle(passMsg())
	ps[1].s.Handle(passMsg())

	want := []string{"event:turn_changed", protocol.TypeGameState, "event:pile_cleared", "event:turn_changed", protocol.TypeGameState}
	if got := kinds(ps[1].conn, n); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// finishedThree starts a three-player game in which Ada (seat 0) took the first
// turn, then lets her win at once.
func finishedThree(t *testing.T) []player {
	t.Helper()
	return finishedThreeWith(t, DefaultConfig())
}

func finishedThreeWith(t *testing.T, cfg Config) []player {
	t.Helper()
	m := newManagerWith(t, cfg)
	code, ps := newLobby(t, m, "Ada", "Bo", "Cy")
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() {
		g := riggedGame([]skipbo.Card{1}, []skipbo.Card{12}, nil)
		g.Players = append(g.Players, skipbo.Player{Stock: []skipbo.Card{4}, Hand: []skipbo.Card{5}, Discard: make([][]skipbo.Card, 4)})
		r.game, r.starter = skipbo.Wrap(g), r.members[0]
		r.broadcastGame()
	})
	ps[0].s.Handle(playMsg("stock", 0, 0)) // Ada wins
	return ps
}

// stillSeated fails if p was told its seat is gone or is shown as disconnected.
func stillSeated(t *testing.T, name string, p player) {
	t.Helper()
	if got := lastError(p.conn); got == protocol.ErrBadToken {
		t.Errorf("%s was dropped from the rematch", name)
	}
	rs := roomOf(t, p)
	if !rs.Players[rs.You].Connected {
		t.Errorf("%s is shown as disconnected: %+v", name, rs.Players)
	}
	p.do(protocol.Rematch, "", "") // a seated player gets a game_started error, a dropped one not_in_room
	if got := lastError(p.conn); got == protocol.ErrNotInRoom {
		t.Errorf("%s no longer has a seat", name)
	}
}

func readyFlags(rs protocol.Room) []bool {
	var out []bool
	for _, p := range rs.Players {
		out = append(out, p.Ready)
	}
	return out
}

func TestRematchStartsOnceEveryoneIsReadyAndRotatesTheStart(t *testing.T) {
	names := []string{"Ada", "Bo"}
	rg := startRiggedWith(t, DefaultConfig(), riggedGame([]skipbo.Card{1}, []skipbo.Card{12, 2}, nil))
	ps := rg.ps
	r := rg.m.find(rg.code)
	r.exec(func() { r.starter = r.members[0] }) // Ada started this game
	ps[0].s.Handle(playMsg("stock", 0, 0))      // Ada wins

	ps[1].do(protocol.Rematch, "", "")
	ps[1].do(protocol.Rematch, "", "") // asking twice changes nothing
	rs := roomOf(t, ps[0])
	if rs.Phase != protocol.PhaseFinished || !slices.Equal(readyFlags(rs), []bool{false, true}) {
		t.Fatalf("after one ask: %+v", rs)
	}

	ps[0].do(protocol.Rematch, "", "")

	for i, p := range ps {
		rs := roomOf(t, p)
		if rs.Phase != protocol.PhasePlaying || len(rs.Players) != 2 || rs.You != i {
			t.Errorf("player %d: room = %+v", i, rs)
		}
		if slices.Contains(readyFlags(rs), true) {
			t.Errorf("player %d: ready flags survived the deal: %+v", i, rs.Players)
		}
		gs, _ := last[protocol.GameState](p.conn)
		if viewOf(gs).Winner != nil || slices.Max(viewOf(gs).Build) != 0 {
			t.Errorf("player %d: second game did not start fresh: %+v", i, viewOf(gs))
		}
		if viewOf(gs).Current != 1 { // Ada started, so Bo goes next
			t.Errorf("player %d: first turn = seat %d, want 1", i, viewOf(gs).Current)
		}
		stillSeated(t, names[i], p)
	}
}

func TestRematchStartsWithoutPlayersWhoWentAway(t *testing.T) {
	ps := finishedThree(t)
	ps[2].s.Handle(protocol.ClientMessage{Type: protocol.Leave}) // Cy leaves
	ps[1].do(protocol.Rematch, "", "")
	if rs := roomOf(t, ps[1]); rs.Phase != protocol.PhaseFinished {
		t.Fatalf("started before Ada asked: %+v", rs)
	}

	ps[0].do(protocol.Rematch, "", "")

	rs := roomOf(t, ps[1])
	if rs.Phase != protocol.PhasePlaying || len(rs.Players) != 2 {
		t.Errorf("room = %+v", rs)
	}
}

func TestRematchWaitsForAPlayerWhoseConnectionDropped(t *testing.T) {
	ps := finishedThreeWith(t, Config{GraceTimeout: time.Minute, IdleTimeout: time.Minute})
	j, _ := last[protocol.Joined](ps[0].conn)
	code := j.Code
	ps[0].do(protocol.Rematch, "", "")
	ps[1].do(protocol.Rematch, "", "")

	ps[2].s.Close() // Cy reloads: still inside the grace period

	if rs := roomOf(t, ps[0]); rs.Phase != protocol.PhaseFinished || len(rs.Players) != 3 {
		t.Fatalf("started without Cy: %+v", rs)
	}
	back := reconnect(t, ps[0].s.mgr, code, ps[2])
	back.do(protocol.Rematch, "", "")
	for i, p := range []player{ps[0], ps[1], back} {
		if rs := roomOf(t, p); rs.Phase != protocol.PhasePlaying || len(rs.Players) != 3 {
			t.Errorf("player %d: room = %+v", i, rs)
		}
		stillSeated(t, []string{"Ada", "Bo", "Cy"}[i], p)
	}
}

func TestRematchStartsOnceAMissingPlayersGraceRunsOut(t *testing.T) {
	ps := finishedThreeWith(t, fastConfig())
	ps[0].do(protocol.Rematch, "", "")
	ps[1].do(protocol.Rematch, "", "")

	ps[2].s.Close() // Cy never comes back

	eventually(t, "the rematch to start without Cy", func() bool {
		rs, ok := last[protocol.RoomState](ps[0].conn)
		return ok && rs.Room.Phase == protocol.PhasePlaying && len(rs.Room.Players) == 2
	})
}

func TestRefusedHostStartDoesNotMarkTheHostReady(t *testing.T) {
	ps := finishedThree(t)
	ps[0].do(protocol.StartGame, "", "") // nobody else is ready
	if got := lastError(ps[0].conn); got != protocol.ErrNotEnoughPlayers {
		t.Fatalf("start with one ready: %q", got)
	}
	ps[1].do(protocol.Rematch, "", "")
	ps[2].do(protocol.Rematch, "", "")
	// Ada never opted in, so the room must still be waiting for her.
	if rs := roomOf(t, ps[1]); rs.Phase != protocol.PhaseFinished || !slices.Equal(readyFlags(rs), []bool{false, true, true}) {
		t.Errorf("room = %+v", rs)
	}
}

func TestRematchStartSkipsSeatsThatAreGone(t *testing.T) {
	ps := finishedThree(t)
	ps[1].s.Handle(protocol.ClientMessage{Type: protocol.Leave}) // Bo, who is next after Ada, leaves
	ps[0].do(protocol.Rematch, "", "")
	ps[2].do(protocol.Rematch, "", "")

	gs, _ := last[protocol.GameState](ps[2].conn)
	if rs := roomOf(t, ps[2]); rs.Phase != protocol.PhasePlaying || rs.You != 1 || viewOf(gs).Current != 1 {
		t.Errorf("want Cy (now seat 1) to start: room %+v, current %d", rs, viewOf(gs).Current)
	}
	stillSeated(t, "Ada", ps[0])
	stillSeated(t, "Cy", ps[2])
}

func TestHostStartsTheRematchWithThoseWhoAreReady(t *testing.T) {
	ps := finishedThree(t)
	ps[1].do(protocol.StartGame, "", "")
	if got := lastError(ps[1].conn); got != protocol.ErrNotHost {
		t.Errorf("non-host start: %q", got)
	}
	ps[0].do(protocol.StartGame, "", "") // only the host is ready
	if got := lastError(ps[0].conn); got != protocol.ErrNotEnoughPlayers {
		t.Errorf("start with one ready: %q", got)
	}

	ps[1].do(protocol.Rematch, "", "")
	ps[0].do(protocol.StartGame, "", "")

	for i, p := range ps[:2] {
		if rs := roomOf(t, p); rs.Phase != protocol.PhasePlaying || len(rs.Players) != 2 {
			t.Errorf("player %d: room = %+v", i, rs)
		}
	}
	if got := lastError(ps[2].conn); got != protocol.ErrBadToken {
		t.Errorf("Cy was not told her seat is gone: %q", got)
	}
	ps[2].do(protocol.Rematch, "", "")
	if got := lastError(ps[2].conn); got != protocol.ErrNotInRoom {
		t.Errorf("Cy can still act: %q", got)
	}
	ps[2].s.Close() // the dropped player's late disconnect must not disturb the room
	if rs := roomOf(t, ps[0]); rs.Phase != protocol.PhasePlaying || len(rs.Players) != 2 {
		t.Errorf("room after Cy closed = %+v", rs)
	}
}

func TestRematchNeedsAFinishedGame(t *testing.T) {
	ps := startRigged(t, riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, nil))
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

// A move object with a field that belongs to another move is refused, and
// nothing is broadcast.
func TestMoveWithForeignFieldIsRefused(t *testing.T) {
	ps := startRigged(t, riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, nil))
	n := len(ps[1].conn.all())
	ps[0].s.Handle(moveMsg(map[string]any{"kind": "discard", "handIndex": 1, "pile": 2, "to": 2}))
	if got := lastError(ps[0].conn); got != protocol.ErrBadRequest {
		t.Errorf("error %q, want %q", got, protocol.ErrBadRequest)
	}
	if got := kinds(ps[1].conn, n); len(got) != 0 {
		t.Errorf("broadcast after a refused move: %v", got)
	}
}
