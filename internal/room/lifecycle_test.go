package room

import (
	"slices"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

func fastConfig() Config {
	return Config{GraceTimeout: 20 * time.Millisecond, IdleTimeout: time.Minute}
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func tokenOf(t *testing.T, p player) string {
	t.Helper()
	j, ok := last[protocol.Joined](p.conn)
	if !ok {
		t.Fatal("player never joined")
	}
	return j.Token
}

// reconnect opens a new connection and rejoins with the old player's token.
func reconnect(t *testing.T, m *Manager, code string, old player) player {
	t.Helper()
	p := connect(m)
	p.s.Handle(protocol.ClientMessage{Type: protocol.Rejoin, Code: code, Token: tokenOf(t, old)})
	return p
}

func view(t *testing.T, p player) skipbo.View {
	t.Helper()
	gs, ok := last[protocol.GameState](p.conn)
	if !ok {
		t.Fatal("no game_state")
	}
	return viewOf(gs)
}

// viewOf returns the engine view a game_state carries. Rooms always send the
// Skip-Bo view, so the assertion cannot fail outside a broken test.
func viewOf(gs protocol.GameState) skipbo.View { return gs.View.(skipbo.View) }

func hasEvent(f *fakeConn, kind string, seat int) bool {
	for _, m := range f.all() {
		if e, ok := m.(protocol.Event); ok && e.Kind == kind && e.Seat != nil && *e.Seat == seat {
			return true
		}
	}
	return false
}

func TestRefreshMidTurnRestoresSeatAndState(t *testing.T) {
	g := riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, ascending(11))
	rg := startRiggedWith(t, DefaultConfig(), g)
	rg.ps[0].s.Close() // browser refresh while it is Ada's turn
	if !hasEvent(rg.ps[1].conn, protocol.EventPlayerDisconnected, 0) {
		t.Error("opponent was not told about the disconnect")
	}
	if r := roomOf(t, rg.ps[1]); r.Players[0].Connected || r.Players[0].Away {
		t.Errorf("seat 0 = %+v, want disconnected but not away", r.Players[0])
	}

	back := reconnect(t, rg.m, rg.code, rg.ps[0])
	if j, ok := last[protocol.Joined](back.conn); !ok || j.Seat != 0 {
		t.Fatalf("joined = %+v, %v; errors %q", j, ok, lastError(back.conn))
	}
	if r := roomOf(t, back); r.You != 0 || r.Phase != protocol.PhasePlaying {
		t.Errorf("room = %+v", r)
	}
	after := view(t, back)
	if !slices.Equal(after.Players[0].Hand, []skipbo.Card{12, 2}) || after.Current != 0 {
		t.Errorf("state after rejoin = %+v, want Ada's hand [12 2] and her turn", after)
	}
	if !hasEvent(rg.ps[1].conn, protocol.EventPlayerReconnected, 0) {
		t.Error("opponent was not told about the reconnect")
	}

	back.s.Handle(playMsg("hand", 0, 0)) // the rejoined player can keep playing
	if gs := view(t, rg.ps[1]); gs.Build[0] != 0 {
		t.Errorf("move after rejoin not applied: %+v", gs.Build)
	}
}

func TestRejoinReplacesLiveConnection(t *testing.T) {
	rg := startRiggedWith(t, DefaultConfig(), riggedGame([]skipbo.Card{5}, []skipbo.Card{12, 2}, nil))
	back := reconnect(t, rg.m, rg.code, rg.ps[0])
	if !rg.ps[0].conn.closed {
		t.Error("old connection was not closed")
	}
	rg.ps[0].s.Close() // the old connection's late close must not undo the takeover
	if r := roomOf(t, back); !r.Players[0].Connected {
		t.Errorf("seat 0 lost after the stale close: %+v", r.Players[0])
	}
}

func TestDroppedConnectionGoesAwayAndServerPlaysItsTurn(t *testing.T) {
	g := riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, nil)
	rg := startRiggedWith(t, fastConfig(), g)

	rg.ps[0].s.Close() // drops on Ada's turn
	eventually(t, "Ada to go away and Bo to get the turn", func() bool {
		return hasEvent(rg.ps[1].conn, protocol.EventPlayerAway, 0) && view(t, rg.ps[1]).Current == 1
	})
	if v := view(t, rg.ps[1]); len(v.Players[0].Discard[0]) != 1 {
		t.Errorf("server did not discard for Ada: %v", v.Players[0].Discard)
	}
	if r := roomOf(t, rg.ps[1]); !r.Players[0].Away || r.Players[0].Connected {
		t.Errorf("seat 0 = %+v", r.Players[0])
	}

	// Ada comes back and is no longer away.
	back := reconnect(t, rg.m, rg.code, rg.ps[0])
	if r := roomOf(t, back); r.Players[0].Away || !r.Players[0].Connected {
		t.Errorf("seat 0 after rejoin = %+v", r.Players[0])
	}
	if v := view(t, back); len(v.Players[0].Discard[0]) != 1 {
		t.Errorf("rejoined view = %+v", v)
	}
}

func TestAwayPlayersDoNotSpinTheGame(t *testing.T) {
	rg := startRiggedWith(t, fastConfig(), riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, nil))
	rg.ps[0].s.Close()
	rg.ps[1].s.Close()
	eventually(t, "both players away", func() bool {
		r := rg.m.find(rg.code)
		if r == nil {
			return true
		}
		away := 0
		r.exec(func() {
			for _, m := range r.members {
				if m.away {
					away++
				}
			}
		})
		return away == 2
	})
}

func TestRejoinResumesAutoplayForAwaySeats(t *testing.T) {
	rg := startRiggedWith(t, fastConfig(), riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, nil))
	rg.ps[0].s.Close() // Ada, who is to move, and Bo both drop and go away
	rg.ps[1].s.Close()
	eventually(t, "both players away", func() bool {
		r := rg.m.find(rg.code)
		if r == nil {
			return false
		}
		away := 0
		r.exec(func() {
			for _, m := range r.members {
				if m.away {
					away++
				}
			}
		})
		return away == 2
	})
	back := reconnect(t, rg.m, rg.code, rg.ps[1])
	if v := view(t, back); v.Current != 1 {
		t.Errorf("game stalled on Ada's away seat: current = %d", v.Current)
	}
}

func TestRejoinInLobbyWithinGrace(t *testing.T) {
	m := newManagerWith(t, Config{GraceTimeout: time.Minute, IdleTimeout: time.Minute})
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[1].s.Close()
	if r := roomOf(t, ps[0]); len(r.Players) != 2 || r.Players[1].Connected {
		t.Errorf("lobby = %+v", r)
	}
	back := reconnect(t, m, code, ps[1])
	if r := roomOf(t, back); r.You != 1 || !r.Players[1].Connected {
		t.Errorf("after rejoin = %+v", r)
	}
	if _, ok := last[protocol.GameState](back.conn); ok {
		t.Error("lobby rejoin must not send game_state")
	}
}

func TestLobbySeatIsFreedAfterGrace(t *testing.T) {
	m := newManagerWith(t, fastConfig())
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[1].s.Close()
	eventually(t, "Bo's seat to be freed", func() bool { return len(roomOf(t, ps[0]).Players) == 1 })

	late := reconnect(t, m, code, ps[1])
	if got := lastError(late.conn); got != protocol.ErrBadToken {
		t.Errorf("rejoin after grace: %q", got)
	}
}

func TestLeaveDuringGameForfeitsSeat(t *testing.T) {
	rg := startRiggedWith(t, DefaultConfig(), riggedGame([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, nil))
	rg.ps[0].do(protocol.Leave, "", "") // Ada leaves on her own turn
	if !hasEvent(rg.ps[1].conn, protocol.EventPlayerLeft, 0) {
		t.Error("opponent was not told")
	}
	if v := view(t, rg.ps[1]); v.Current != 1 {
		t.Errorf("server did not play Ada's turn: current = %d", v.Current)
	}
	if r := roomOf(t, rg.ps[1]); !r.Players[0].Away {
		t.Errorf("seat 0 = %+v", r.Players[0])
	}
	back := reconnect(t, rg.m, rg.code, rg.ps[0])
	if got := lastError(back.conn); got != protocol.ErrBadToken {
		t.Errorf("rejoin after leaving: %q", got)
	}
}

func TestRejoinErrors(t *testing.T) {
	rg := startRiggedWith(t, DefaultConfig(), riggedGame([]skipbo.Card{5}, []skipbo.Card{12}, nil))
	rejoin := func(p player, code, token string) string {
		p.s.Handle(protocol.ClientMessage{Type: protocol.Rejoin, Code: code, Token: token})
		return lastError(p.conn)
	}
	if got := rejoin(connect(rg.m), rg.code, "nope"); got != protocol.ErrBadToken {
		t.Errorf("wrong token: %q", got)
	}
	if got := rejoin(connect(rg.m), "ZZZZZ", tokenOf(t, rg.ps[0])); got != protocol.ErrBadToken {
		t.Errorf("unknown room: %q", got)
	}
	if got := rejoin(rg.ps[0], rg.code, tokenOf(t, rg.ps[0])); got != protocol.ErrAlreadyInRoom {
		t.Errorf("already seated: %q", got)
	}
}

func TestFinishedRoomIsRemovedOnceEmpty(t *testing.T) {
	rg := startRiggedWith(t, DefaultConfig(), riggedGame([]skipbo.Card{1}, []skipbo.Card{12}, nil))
	rg.ps[0].s.Handle(playMsg("stock", 0, 0)) // Ada wins
	if rg.m.find(rg.code) == nil {
		t.Fatal("finished room removed while players are still looking at it")
	}
	rg.ps[0].s.Close()
	rg.ps[1].s.Close()
	if rg.m.find(rg.code) != nil {
		t.Error("finished room with nobody connected was kept")
	}
}

func TestIdleRoomIsRemoved(t *testing.T) {
	cfg := Config{GraceTimeout: time.Minute, IdleTimeout: 30 * time.Millisecond}
	rg := startRiggedWith(t, cfg, riggedGame([]skipbo.Card{5}, []skipbo.Card{12}, nil))
	rg.ps[0].s.Close()
	rg.ps[1].s.Close()
	eventually(t, "idle room to be removed", func() bool { return rg.m.find(rg.code) == nil })
}

func TestReconnectCancelsIdleCleanup(t *testing.T) {
	cfg := Config{GraceTimeout: time.Minute, IdleTimeout: 60 * time.Millisecond}
	rg := startRiggedWith(t, cfg, riggedGame([]skipbo.Card{5}, []skipbo.Card{12}, nil))
	rg.ps[0].s.Close()
	rg.ps[1].s.Close()
	reconnect(t, rg.m, rg.code, rg.ps[0])
	time.Sleep(150 * time.Millisecond)
	if rg.m.find(rg.code) == nil {
		t.Error("room removed although a player came back")
	}
}
