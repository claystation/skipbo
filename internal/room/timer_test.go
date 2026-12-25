package room

import (
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

// timedRoom starts a two-player game with the turn timer on and a prepared
// state: Ada (seat 0) to move with hand 5, 6 and a stock whose top card is a 1. A long
// timeout keeps the real timer out of the way; tests expire turns by hand.
func timedRoom(t *testing.T, timeout time.Duration) (*Manager, *Room, [2]player) {
	t.Helper()
	m := newManagerWith(t, Config{GraceTimeout: time.Minute, IdleTimeout: time.Minute, TurnTimeout: timeout})
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings,
		Settings: &protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.Timer30}})
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() {
		r.game = skipbo.Wrap(riggedGame([]skipbo.Card{3, 2, 1}, []skipbo.Card{5, 6}, nil))
		r.resetTurnTimer()
		r.broadcastGame()
	})
	return m, r, [2]player{ps[0], ps[1]}
}

func expire(r *Room) {
	r.exec(func() { r.turnExpired(r.turnGen) })
}

func current(r *Room) (seat int) {
	r.exec(func() { seat = r.game.Current() })
	return
}

func sawEvent(p player, kind string, seat int) bool {
	for _, m := range p.conn.all() {
		if e, ok := m.(protocol.Event); ok && e.Kind == kind && e.Seat != nil && *e.Seat == seat {
			return true
		}
	}
	return false
}

func turnMs(t *testing.T, p player) *int {
	t.Helper()
	gs, ok := last[protocol.GameState](p.conn)
	if !ok {
		t.Fatal("no game_state")
	}
	return gs.TurnMs
}

func TestTimedGamesReportTheTimeLeftAndUntimedOnesDoNot(t *testing.T) {
	_, _, ps := timedRoom(t, 30*time.Second)
	if ms := turnMs(t, ps[1]); ms == nil || *ms <= 0 || *ms > 30_000 {
		t.Errorf("turnMs = %v, want within (0, 30000]", ms)
	}
	rg := startRigged(t, riggedGame([]skipbo.Card{1, 2, 3}, []skipbo.Card{5, 6}, nil))
	if ms := turnMs(t, rg[0]); ms != nil {
		t.Errorf("untimed game reports turnMs = %d", *ms)
	}
}

func TestEveryCardRestartsTheClock(t *testing.T) {
	m, r, ps := timedRoom(t, 10*time.Second)
	now := time.Unix(5000, 0)
	m.now = func() time.Time { return now }
	r.exec(func() { r.resetTurnTimer(); r.broadcastGame() })
	now = now.Add(7 * time.Second)
	r.exec(func() { r.broadcastGame() })
	if ms := turnMs(t, ps[0]); ms == nil || *ms != 3000 {
		t.Fatalf("after 7s: turnMs = %v, want 3000", ms)
	}
	ps[0].s.Handle(playMsg("stock", 0, 0)) // plays a 1 on a build pile
	if ms := turnMs(t, ps[0]); ms == nil || *ms != 10_000 {
		t.Errorf("after a card: turnMs = %v, want a fresh 10000", ms)
	}
}

func TestATimedOutTurnIsPlayedByTheServer(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r)
	if !sawEvent(ps[1], protocol.EventTurnTimeout, 0) {
		t.Error("no turn_timeout event for seat 0")
	}
	if got := current(r); got != 1 {
		t.Fatalf("current = %d, want Bo (1) after Ada ran out of time", got)
	}
	gs, _ := last[protocol.GameState](ps[0].conn)
	if p := viewOf(gs).Players[0]; len(p.Discard[0]) != 1 || p.Discard[0][0] != 5 || len(p.Hand) != 1 {
		t.Errorf("Ada's first hand card (5) should be on discard pile 1: %+v", p)
	}
	if roomOf(t, ps[0]).Players[0].Away {
		t.Error("one timeout must not make a seat away")
	}
}

func TestARealTimerEndsTheTurn(t *testing.T) {
	_, r, ps := timedRoom(t, 40*time.Millisecond)
	deadline := time.Now().Add(3 * time.Second)
	for current(r) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if current(r) == 0 || !sawEvent(ps[1], protocol.EventTurnTimeout, 0) {
		t.Error("the turn did not time out on its own")
	}
}

func TestTwoTimeoutsInARowMakeTheSeatAwayUntilTheyResume(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	ada, bo := ps[0], ps[1]

	expire(r) // strike one for Ada
	bo.s.Handle(discardMsg(0, 0))
	if current(r) != 0 {
		t.Fatalf("current = %d, want Ada", current(r))
	}
	expire(r) // strike two
	if !roomOf(t, bo).Players[0].Away || !sawEvent(bo, protocol.EventPlayerAway, 0) {
		t.Fatal("Ada should be away after two timeouts in a row")
	}
	// The server now plays Ada's turns at once: Bo's discard hands the turn straight back.
	bo.s.Handle(discardMsg(0, 0))
	if got := current(r); got != 1 {
		t.Errorf("current = %d, want Bo again because Ada's turn was auto-played", got)
	}

	ada.s.Handle(protocol.ClientMessage{Type: protocol.Resume})
	if roomOf(t, bo).Players[0].Away {
		t.Error("Ada is still away after resuming")
	}
	bo.s.Handle(discardMsg(0, 0))
	if got := current(r); got != 0 {
		t.Errorf("current = %d, want Ada: she is playing again", got)
	}
}

func TestAMoveClearsTheStrikes(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r)                        // strike one for Ada
	ps[1].s.Handle(discardMsg(0, 0)) // Bo's turn
	ps[0].s.Handle(playMsg("stock", 0, 0))
	ps[0].s.Handle(discardMsg(0, 0)) // Ada acted: strikes reset
	ps[1].s.Handle(discardMsg(0, 0))
	expire(r) // strike one again, not two
	if roomOf(t, ps[1]).Players[0].Away {
		t.Error("Ada went away although she moved in between")
	}
}

func TestTheClockRunsWhileAPlayerIsDisconnected(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	ps[0].s.Close() // Ada drops mid-turn; her seat is held
	expire(r)
	if got := current(r); got != 1 {
		t.Errorf("current = %d: the table waited for a disconnected player", got)
	}
	if roomOf(t, ps[1]).Players[0].Away {
		t.Error("one timeout while disconnected must not remove the seat from the grace period")
	}
}

func TestAStaleTimerIsIgnored(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	var old int
	r.exec(func() { old = r.turnGen })
	ps[0].s.Handle(discardMsg(0, 0)) // Ada ends her turn, which restarts the clock
	r.exec(func() { r.turnExpired(old) })
	if got := current(r); got != 1 {
		t.Errorf("current = %d: a stale timer played Bo's turn", got)
	}
}

func TestTimerSettingNeedsAValidValue(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings,
		Settings: &protocol.Settings{Stock: protocol.StockClassic, Timer: "1h"}})
	if got := lastError(ps[0].conn); got != protocol.ErrBadRequest {
		t.Errorf("unknown timer: %q", got)
	}
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings,
		Settings: &protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.Timer30}})
	if got := roomOf(t, ps[1]).Settings.Timer; got != protocol.Timer30 {
		t.Errorf("guest sees timer %q", got)
	}
}

func TestRejoiningClearsTheStrikesAndGetsTheClock(t *testing.T) {
	m, r, ps := timedRoom(t, 30*time.Second)
	expire(r)
	ps[1].s.Handle(discardMsg(0, 0))
	expire(r) // two in a row: Ada is away
	ps[0].s.Close()
	back := reconnect(t, m, r.code, ps[0])
	if roomOf(t, ps[1]).Players[0].Away {
		t.Fatal("Ada is still away after rejoining")
	}
	if ms := turnMs(t, back); ms == nil {
		t.Error("the rejoin snapshot has no turnMs in a timed room")
	}
	ps[1].s.Handle(discardMsg(0, 0))
	expire(r) // her first timeout since coming back
	if roomOf(t, ps[1]).Players[0].Away {
		t.Error("a single timeout after rejoining marked Ada away again")
	}
}

func TestRejectedMovesDoNotClearTheStrikes(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r)
	ps[1].s.Handle(discardMsg(0, 0))
	ps[0].s.Handle(discardMsg(99, 0)) // an illegal move on Ada's turn
	expire(r)
	if !roomOf(t, ps[1]).Players[0].Away {
		t.Error("a rejected move cleared Ada's strike")
	}
}

func TestStrikesDoNotCarryIntoARematch(t *testing.T) {
	_, r, _ := timedRoom(t, 30*time.Second)
	expire(r) // Ada: one strike
	r.exec(func() {
		if err := r.deal(-1); err != nil {
			t.Fatal(err)
		}
		if got := r.members[0].timeouts; got != 0 {
			t.Errorf("timeouts after a new deal = %d", got)
		}
	})
}

func TestAwayIsAnnouncedOnceWhenTimeoutsAndTheGraceTimerBothApply(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r)
	ps[1].s.Handle(discardMsg(0, 0))
	ps[0].s.Close() // Ada drops, then times out twice while her grace period runs
	expire(r)
	count := func() (n int) {
		for _, m := range ps[1].conn.all() {
			if e, ok := m.(protocol.Event); ok && e.Kind == protocol.EventPlayerAway && *e.Seat == 0 {
				n++
			}
		}
		return
	}
	if count() != 1 {
		t.Fatalf("player_away count = %d after timeouts, want 1", count())
	}
	r.exec(func() { r.graceExpired(r.members[0]) }) // the grace timer fires later
	if count() != 1 {
		t.Errorf("player_away announced %d times, want once", count())
	}
}

func TestResumingCatchesUpAwaySeatsAtOnce(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	r.exec(func() { r.graceExpired(r.members[1]) }) // Bo is away (grace period over) while Ada plays on
	expire(r)                                       // Ada: strike one; Bo's turn is auto-played
	expire(r)                                       // strike two: Ada is away too and the game waits
	if got := current(r); got != 1 {
		t.Fatalf("current = %d, want Bo's turn pending while everyone is away", got)
	}
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.Resume})
	if got := current(r); got != 0 {
		t.Errorf("current = %d after Ada resumed, want 0: Bo's away turn must be played at once", got)
	}
}

func TestSettingsWithoutATimerKeepTheCurrentOne(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings,
		Settings: &protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.Timer30}})
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings,
		Settings: &protocol.Settings{Stock: protocol.StockQuick}}) // an older client: no timer field
	rs := roomOf(t, ps[1]).Settings
	if rs.Stock != protocol.StockQuick || rs.Timer != protocol.Timer30 {
		t.Errorf("settings = %+v, want quick with the timer kept", rs)
	}
}

func TestAFreshDealGivesAConnectedAwaySeatBack(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r)
	ps[1].s.Handle(discardMsg(0, 0))
	expire(r) // Ada is away but still connected
	r.exec(func() {
		if !r.members[0].away {
			t.Fatal("setup: Ada should be away")
		}
		if err := r.deal(-1); err != nil {
			t.Fatal(err)
		}
		if r.members[0].away {
			t.Error("Ada is still away in the new game")
		}
	})
}

func TestResumeAloneDoesNotClearTheStrikes(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r) // strike one
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.Resume})
	ps[1].s.Handle(discardMsg(0, 0))
	expire(r) // strike two: resume did not reset the count
	if !roomOf(t, ps[1]).Players[0].Away {
		t.Error("resume cleared a strike without a move")
	}
}

func TestAnAbandonedGamesClockDoesNotPlayTurns(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	r.exec(func() {
		for _, m := range r.members {
			m.away = true
		}
	})
	before := len(ps[1].conn.all())
	expire(r)
	if len(ps[1].conn.all()) != before {
		t.Error("the clock played a turn in a game nobody is in")
	}
}

func TestARoomWhereEveryoneIsAwayAfterTimeoutsIdlesOut(t *testing.T) {
	m := newManagerWith(t, Config{GraceTimeout: time.Minute, IdleTimeout: 50 * time.Millisecond, TurnTimeout: 30 * time.Second})
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings,
		Settings: &protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.Timer30}})
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() { // both players went away after timeouts but their tabs are open
		for _, x := range r.members {
			x.away = true
		}
		r.afterPresenceChange()
	})
	deadline := time.Now().Add(3 * time.Second)
	for m.find(code) != nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if m.find(code) != nil {
		t.Error("a room nobody is playing in was kept forever")
	}
}

func TestComingBackCancelsTheIdleTimer(t *testing.T) {
	m := newManagerWith(t, Config{GraceTimeout: time.Minute, IdleTimeout: 80 * time.Millisecond, TurnTimeout: 30 * time.Second})
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings,
		Settings: &protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.Timer30}})
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() {
		for _, x := range r.members {
			x.away = true
		}
		r.afterPresenceChange()
	})
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.Resume})
	time.Sleep(250 * time.Millisecond)
	if m.find(code) == nil {
		t.Error("the room idled out although Ada came back")
	}
}

func TestReactingBringsBackASeatTheServerWasPlayingFor(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r)
	ps[1].s.Handle(discardMsg(0, 0))
	expire(r) // Ada is away
	react(ps[0], "wow")
	if roomOf(t, ps[1]).Players[0].Away {
		t.Error("Ada is still away after reacting")
	}
	if !sawEvent(ps[1], protocol.EventReaction, 0) {
		t.Error("the reaction was not delivered")
	}
}

func TestResumeOutsideAGameIsHarmless(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.Resume})
	if got := lastError(ps[0].conn); got != "" {
		t.Errorf("resume in a lobby: error %q", got)
	}
}

func TestSettingsChangeOneRuleAtATime(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	// Two quick clicks, each built from a stale view of the room: neither may undo the other.
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings, Settings: &protocol.Settings{Stock: protocol.StockQuick}})
	ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings, Settings: &protocol.Settings{Timer: protocol.Timer30}})
	if rs := roomOf(t, ps[1]).Settings; rs.Stock != protocol.StockQuick || rs.Timer != protocol.Timer30 {
		t.Errorf("settings = %+v, want quick with the timer on", rs)
	}
}

func TestAMoveByAnAwayPlayerSendsOneSnapshotWithTheClock(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r)
	ps[1].s.Handle(discardMsg(0, 0))
	expire(r)                                                                                             // Ada away and connected
	r.exec(func() { r.members[1].away = true; r.resetTurnTimer(); r.broadcastGame() })                    // Bo away too: the clock stops
	r.exec(func() { r.game = skipbo.Wrap(riggedGame([]skipbo.Card{3, 2, 1}, []skipbo.Card{5, 6}, nil)) }) // Ada to move again
	before := len(ps[1].conn.all())

	ps[0].s.Handle(discardMsg(0, 0)) // Ada, away, makes a move

	// Every snapshot must follow its own events: two game_state messages in a
	// row would make the client drop the events of the first one.
	sinceState, snapshots := 0, 0
	for _, m := range ps[1].conn.all()[before:] {
		switch v := m.(type) {
		case protocol.Event:
			sinceState++
		case protocol.GameState:
			if sinceState == 0 {
				t.Error("a game_state arrived without events of its own")
			}
			if snapshots == 0 && v.TurnMs == nil {
				t.Error("the move's snapshot has no clock")
			}
			sinceState = 0
			snapshots++
		}
	}
	if snapshots == 0 {
		t.Fatal("no snapshot after the move")
	}
}

func TestARateLimitedReactionDoesNotBringASeatBack(t *testing.T) {
	_, r, ps := timedRoom(t, 30*time.Second)
	expire(r)
	ps[1].s.Handle(discardMsg(0, 0))
	expire(r) // Ada away
	r.exec(func() { r.members[0].reactTokens, r.members[0].reactAt = 0, r.mgr.now() })
	react(ps[0], "wow") // refused: no tokens
	if !roomOf(t, ps[1]).Players[0].Away {
		t.Error("a refused reaction brought Ada back")
	}
}
