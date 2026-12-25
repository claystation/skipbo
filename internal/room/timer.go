package room

import (
	"slices"
	"time"

	"github.com/claystation/skipbo/internal/protocol"
)

// Turn timer. When the settings call for one (see turnTimeout) the clock
// restarts after every move. When it runs out the server plays the turn like
// it does for an away player; two such turns in a row make the seat away until
// the player is back (any move, a reaction, a rematch request or resume).
// The clock keeps running while a player is disconnected.

const timeoutStrikes = 2

// turnTimeout is the length of a turn under the room's settings; 0 means the
// room has no turn timer. Config.TurnTimeout changes the length, not whether there is one.
func (r *Room) turnTimeout() time.Duration {
	d := r.def.TurnTime(r.settings)
	if d > 0 && r.mgr.cfg.TurnTimeout > 0 {
		return r.mgr.cfg.TurnTimeout
	}
	return d
}

// gameMsg is seat's game_state message, with the time left in the turn when it is timed.
func (r *Room) gameMsg(seat int) protocol.GameState {
	msg := protocol.GameState{Type: protocol.TypeGameState, View: r.game.ViewFor(seat)}
	if !r.turnDeadline.IsZero() {
		ms := int(max(0, r.turnDeadline.Sub(r.mgr.now())).Milliseconds())
		msg.TurnMs = &ms
	}
	return msg
}

func (r *Room) stopTurnTimer() {
	r.turnGen++ // also invalidates a timer that already fired and is queued
	if r.turnTimer != nil {
		r.turnTimer.Stop()
		r.turnTimer = nil
	}
	r.turnDeadline = time.Time{}
}

// resetTurnTimer (re)starts the clock for the current turn, or stops it when the
// room has no timer, no game is running, or nobody is left to play.
func (r *Room) resetTurnTimer() {
	r.stopTurnTimer()
	d, gen := r.turnTimeout(), r.turnGen
	if d <= 0 || r.phase != protocol.PhasePlaying || r.game == nil ||
		!slices.ContainsFunc(r.members, func(m *member) bool { return !m.away || m == r.mover }) {
		return
	}
	r.turnDeadline = r.mgr.now().Add(d)
	r.turnTimer = time.AfterFunc(d, func() { r.post(func() { r.turnExpired(gen) }) })
}

// turnExpired plays the current seat's turn because it ran out of time.
func (r *Room) turnExpired(gen int) {
	if gen != r.turnGen || r.phase != protocol.PhasePlaying {
		return
	}
	if !slices.ContainsFunc(r.members, func(m *member) bool { return !m.away }) {
		r.stopTurnTimer() // everyone went away while the clock ran: nobody is left to play for
		return
	}
	seat := r.game.Current()
	m := r.members[seat]
	r.log.Info("turn timed out", "seat", seat)
	r.emit(seatEvent(protocol.EventTurnTimeout, seat))
	if m.timeouts++; m.timeouts >= timeoutStrikes && !m.away {
		r.log.Info("player away", "seat", seat, "reason", "timeouts")
		m.away = true
		r.emit(seatEvent(protocol.EventPlayerAway, seat))
		r.afterPresenceChange() // refreshes the roster, and starts the idle timer if nobody is left
	}
	if r.playForSeat(seat) != nil {
		// The engine refused the server's own move, which is a bug, not something
		// to retry every 30 seconds. playForSeat logged it; the next human move
		// publishes and restarts the clock.
		r.stopTurnTimer()
		return
	}
	r.autoplay()
}

// touch records that m is there: a seat the server was playing for because of
// timeouts is theirs again. moved is set for a move the engine accepted, which
// also clears the strikes; a reaction or rematch request only shows presence.
// A seat whose connection is gone stays away until it rejoins.
func (r *Room) touch(m *member, seat int, moved bool) {
	if moved {
		m.timeouts = 0
	}
	if !m.away || m.left || m.out == nil {
		return
	}
	m.away, m.timeouts = false, 0
	r.log.Info("player back", "seat", seat)
	r.afterPresenceChange()
	if r.turnDeadline.IsZero() && r.phase == protocol.PhasePlaying { // the clock stopped while everyone was away
		if r.resetTurnTimer(); !r.turnDeadline.IsZero() { // restarted: tell everyone how long is left
			r.broadcastGame()
		}
	}
	// Seats that went away while nobody else was present could not be played for.
	r.autoplay()
}

// resume tells the server a player who was marked away after timeouts is back.
func (r *Room) resume(m *member) *protocol.Error {
	seat := r.seatOf(m)
	switch {
	case seat < 0:
		return reject(protocol.ErrNotInRoom, "not in this room")
	case r.phase != protocol.PhasePlaying:
		return nil // the game ended while the click was on its way: nothing to resume
	}
	r.touch(m, seat, false) // only a move the engine accepted clears the strikes
	return nil
}

// moving marks m as the player whose move is being applied, until the returned
// function is called. A seat the server was playing for after timeouts is about
// to be marked present by that move (see touch), so the clock restarted by the
// move's own snapshot already counts it, and no second snapshot has to follow.
func (r *Room) moving(m *member) func() {
	r.mover = m
	return func() { r.mover = nil }
}
