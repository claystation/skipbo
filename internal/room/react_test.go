package room

import (
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/game"
	"github.com/claystation/skipbo/internal/protocol"
)

func react(p player, id string) {
	p.s.Handle(protocol.ClientMessage{Type: protocol.React, Reaction: id})
}

func reactionsSeen(p player) (seats []int) {
	for _, m := range p.conn.all() {
		if e, ok := m.(protocol.Event); ok && e.Kind == protocol.EventReaction {
			seats = append(seats, *e.Seat)
		}
	}
	return seats
}

func TestReactionReachesEverySeatIncludingTheSender(t *testing.T) {
	ps := startRigged(t, riggedGame([]game.Card{1, 2, 3}, []game.Card{5, 6}, nil))

	react(ps[1], "clap") // reacting does not need the turn

	for i, p := range ps {
		if got := reactionsSeen(p); len(got) != 1 || got[0] != 1 {
			t.Errorf("player %d saw reactions from %v, want [1]", i, got)
		}
	}
	for _, m := range ps[0].conn.all() {
		if e, ok := m.(protocol.Event); ok && e.Kind == protocol.EventReaction && e.Reaction != "clap" {
			t.Errorf("reaction = %q", e.Reaction)
		}
	}
}

func TestReactionNeedsARunningGame(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	react(ps[0], "clap")
	if got := lastError(ps[0].conn); got != protocol.ErrNotInGame {
		t.Errorf("in lobby: %q", got)
	}
	nobody := connect(m)
	react(nobody, "clap")
	if got := lastError(nobody.conn); got != protocol.ErrNotInRoom {
		t.Errorf("no room: %q", got)
	}
}

func TestReactionsAreRateLimitedPerSeat(t *testing.T) {
	rg := startRiggedWith(t, DefaultConfig(), riggedGame([]game.Card{1, 2, 3}, []game.Card{5, 6}, nil))
	now := time.Unix(1000, 0)
	rg.m.now = func() time.Time { return now }
	ada, bo := rg.ps[0], rg.ps[1]

	for range reactBurst {
		react(ada, "wow")
	}
	if got := lastError(ada.conn); got == protocol.ErrRateLimited {
		t.Fatalf("burst of %d was limited", reactBurst)
	}
	react(ada, "wow")
	if got := lastError(ada.conn); got != protocol.ErrRateLimited {
		t.Errorf("past the burst: %q, want rate_limited", got)
	}
	react(bo, "wow") // another seat has its own budget
	if got := lastError(bo.conn); got == protocol.ErrRateLimited {
		t.Error("Bo was limited by Ada's reactions")
	}

	now = now.Add(1100 * time.Millisecond) // one token refilled
	before := len(reactionsSeen(bo))
	react(ada, "nice_one")
	if got := len(reactionsSeen(bo)); got != before+1 {
		t.Errorf("reaction after the refill was not delivered (%d -> %d)", before, got)
	}
}

func TestAwayPlayersCannotReact(t *testing.T) {
	rg := startRiggedWith(t, fastConfig(), riggedGame([]game.Card{1, 2, 3}, []game.Card{5, 6}, nil))
	rg.ps[1].s.Close() // Bo drops; the short grace period makes the seat away
	r := rg.m.find(rg.code)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		away := false
		r.exec(func() { away = r.members[1].away })
		if away {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	var err *protocol.Error
	r.exec(func() { err = r.react(r.members[1], "clap") })
	if err == nil || err.Code != protocol.ErrIllegalMove {
		t.Errorf("away seat reacted: %+v", err)
	}
}
