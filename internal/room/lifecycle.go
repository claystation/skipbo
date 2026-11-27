package room

import (
	"crypto/subtle"
	"slices"
	"time"

	"github.com/claystation/skipbo/internal/protocol"
)

// Connection lifecycle: leaving, dropped connections and their grace period,
// rejoining with a token, and deleting rooms nobody uses. Runs on the room goroutine.

// post queues fn on the room goroutine without waiting; used by timers.
func (r *Room) post(fn func()) {
	select {
	case r.cmds <- fn:
	case <-r.quit:
	}
}

// emit sends events to every connected player.
func (r *Room) emit(events ...protocol.Event) {
	for _, m := range r.members {
		if m.out == nil {
			continue
		}
		for _, e := range events {
			m.out.Send(e)
		}
	}
}

func seatEvent(kind string, seat int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: kind, Seat: &seat}
}

// leave handles an explicit leave. In a lobby the seat is freed; in a game the
// player forfeits it: the server plays their turns and the token stops working.
func (r *Room) leave(m *member, out Sender) {
	i := r.seatOf(m)
	if i < 0 || m.left || m.out != out {
		return // already gone, or a connection that a rejoin has replaced
	}
	m.stopGrace()
	m.out = nil
	r.log.Info("player left", "seat", i)
	if r.phase == protocol.PhaseLobby {
		r.removeFromLobby(m)
		return
	}
	m.left, m.away = true, true
	r.emit(seatEvent(protocol.EventPlayerLeft, i))
	r.afterPresenceChange()
	r.autoplay()
}

// disconnect handles a dropped connection. out identifies the connection, so a
// connection that has already been replaced by a rejoin cannot undo it.
func (r *Room) disconnect(m *member, out Sender) {
	if m.out != out || m.left {
		return
	}
	m.out = nil
	m.stopGrace()
	seat := r.seatOf(m)
	r.log.Info("player disconnected", "seat", seat)
	gen := m.gen
	m.grace = time.AfterFunc(r.mgr.cfg.GraceTimeout, func() {
		r.post(func() {
			if m.gen == gen { // still disconnected: not rejoined or gone since
				r.graceExpired(m)
			}
		})
	})
	if r.phase != protocol.PhaseLobby {
		r.emit(seatEvent(protocol.EventPlayerDisconnected, seat))
	}
	r.afterPresenceChange()
}

func (r *Room) graceExpired(m *member) {
	m.grace = nil
	switch r.phase {
	case protocol.PhaseLobby:
		r.removeFromLobby(m)
	case protocol.PhasePlaying:
		seat := r.seatOf(m)
		if !m.away { // timeouts may have marked the seat away already, and announced and logged it
			r.log.Info("player away", "seat", seat)
			r.emit(seatEvent(protocol.EventPlayerAway, seat))
		}
		m.away = true
		r.afterPresenceChange()
		r.autoplay()
	case protocol.PhaseFinished:
		// No longer waited for: the rest may now all be ready for a rematch.
		r.log.Info("player away", "seat", r.seatOf(m))
		m.away = true
		r.afterPresenceChange()
	}
}

func (r *Room) removeFromLobby(m *member) {
	r.members = slices.DeleteFunc(r.members, func(x *member) bool { return x == m })
	r.afterPresenceChange()
}

// afterPresenceChange refreshes everyone's roster and starts the idle timer if
// nobody is left (see occupied).
func (r *Room) afterPresenceChange() {
	if len(r.members) == 0 {
		r.stop("empty")
		return
	}
	// Someone who had not opted in just left: the rest may now all be ready.
	if r.rematchReady() {
		if err := r.startRematch(); err != nil {
			r.log.Error("rematch", "code", err.Code)
		} else {
			return
		}
	}
	r.broadcastRoom()
	if r.occupied() {
		r.cancelIdle()
		return
	}
	if r.phase == protocol.PhaseFinished {
		r.stop("finished")
		return
	}
	if r.idle == nil {
		r.idle = time.AfterFunc(r.mgr.cfg.IdleTimeout, func() {
			r.post(func() {
				if !r.occupied() {
					r.stop("idle")
				}
			})
		})
	}
}

// occupied reports whether anyone is there: a connected player, and during a
// game one the server is not playing for. A game whose every player went away
// after timeouts is idle like one nobody is connected to, so it cannot hold a
// room slot forever.
func (r *Room) occupied() bool {
	return slices.ContainsFunc(r.members, func(m *member) bool {
		return m.out != nil && (r.phase != protocol.PhasePlaying || !m.away)
	})
}

func (r *Room) cancelIdle() {
	if r.idle != nil {
		r.idle.Stop()
		r.idle = nil
	}
}

// rejoin gives the seat that owns token to a new connection, replacing any
// connection still attached to it.
func (r *Room) rejoin(token string, out Sender) (*member, *protocol.Error) {
	var m *member
	for _, x := range r.members {
		if !x.left && subtle.ConstantTimeCompare([]byte(x.token), []byte(token)) == 1 {
			m = x
		}
	}
	if m == nil {
		return nil, reject(protocol.ErrBadToken, "unknown token")
	}
	old := m.out
	m.out, m.away, m.timeouts = out, false, 0
	m.stopGrace()
	if old != nil {
		old.Close()
	}
	seat := r.seatOf(m)
	r.log.Info("player rejoined", "seat", seat)
	out.Send(protocol.Joined{Type: protocol.TypeJoined, Code: r.code, Token: m.token, Seat: seat})
	if r.phase != protocol.PhaseLobby {
		r.emit(seatEvent(protocol.EventPlayerReconnected, seat))
	}
	r.cancelIdle()
	r.broadcastRoom()
	restarted := false
	if r.turnDeadline.IsZero() { // the clock stopped while everyone was away; restart it before the snapshot goes out
		r.resetTurnTimer()
		restarted = !r.turnDeadline.IsZero()
	}
	switch {
	case r.game == nil:
	case restarted:
		r.broadcastGame() // the others have no turnMs yet either
	default:
		out.Send(r.gameMsg(seat))
	}
	// Seats that went away while nobody was present could not be played for;
	// now that someone is back, catch the game up.
	r.autoplay()
	return m, nil
}

// autoplay plays the turns of away players so the game keeps moving: discard
// the first hand card on the first discard pile, or pass with an empty hand.
// It stops when the current player is present, or when nobody is.
func (r *Room) autoplay() {
	if !slices.ContainsFunc(r.members, func(m *member) bool { return !m.away }) {
		return
	}
	for r.phase == protocol.PhasePlaying && r.members[r.game.Current].away {
		if err := r.playForSeat(r.game.Current); err != nil {
			return
		}
	}
}

// playForSeat ends seat's turn the way the server does for an away player:
// discard the first hand card on the first discard pile, or pass with an empty hand.
func (r *Room) playForSeat(seat int) error {
	g := r.game
	var err error
	if len(g.Players[seat].Hand) > 0 {
		err = r.discardCard(g, seat, 0, 0)
	} else {
		err = r.passTurn(g, seat)
	}
	if err != nil {
		r.log.Error("autoplay", "seat", seat, "err", err)
	}
	return err
}

// stopGrace cancels a pending grace timer; gen also invalidates one that has
// already fired and is queued.
func (m *member) stopGrace() {
	m.gen++
	if m.grace != nil {
		m.grace.Stop()
		m.grace = nil
	}
}
