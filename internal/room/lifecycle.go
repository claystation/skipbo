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
func (r *Room) leave(m *member) {
	i := r.seatOf(m)
	if i < 0 || m.left {
		return
	}
	m.gen++
	m.out = nil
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
	m.gen++
	gen := m.gen
	time.AfterFunc(r.mgr.cfg.GraceTimeout, func() {
		r.post(func() {
			if m.gen == gen { // still disconnected: not rejoined or gone since
				r.graceExpired(m)
			}
		})
	})
	if r.phase != protocol.PhaseLobby {
		r.emit(seatEvent(protocol.EventPlayerDisconnected, r.seatOf(m)))
	}
	r.afterPresenceChange()
}

func (r *Room) graceExpired(m *member) {
	switch r.phase {
	case protocol.PhaseLobby:
		r.removeFromLobby(m)
	case protocol.PhasePlaying:
		m.away = true
		r.emit(seatEvent(protocol.EventPlayerAway, r.seatOf(m)))
		r.afterPresenceChange()
		r.autoplay()
	}
}

func (r *Room) removeFromLobby(m *member) {
	r.members = slices.DeleteFunc(r.members, func(x *member) bool { return x == m })
	r.afterPresenceChange()
}

// afterPresenceChange refreshes everyone's roster and starts the idle timer if
// nobody is left connected.
func (r *Room) afterPresenceChange() {
	if len(r.members) == 0 {
		r.stop()
		return
	}
	r.broadcastRoom()
	if r.connected() > 0 {
		r.cancelIdle()
		return
	}
	if r.phase == protocol.PhaseFinished {
		r.stop()
		return
	}
	if r.idle == nil {
		r.idle = time.AfterFunc(r.mgr.cfg.IdleTimeout, func() {
			r.post(func() {
				if r.connected() == 0 {
					r.stop()
				}
			})
		})
	}
}

func (r *Room) connected() int {
	n := 0
	for _, m := range r.members {
		if m.out != nil {
			n++
		}
	}
	return n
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
	m.out, m.away = out, false
	m.gen++
	if old != nil {
		old.Close()
	}
	seat := r.seatOf(m)
	out.Send(protocol.Joined{Type: protocol.TypeJoined, Code: r.code, Token: m.token, Seat: seat})
	if r.phase != protocol.PhaseLobby {
		r.emit(seatEvent(protocol.EventPlayerReconnected, seat))
	}
	r.cancelIdle()
	r.broadcastRoom()
	if r.game != nil {
		out.Send(protocol.GameState{Type: protocol.TypeGameState, View: r.game.ViewFor(seat)})
	}
	return m, nil
}

// autoplay plays the turns of away players so the game keeps moving: discard
// the first hand card on the first discard pile, or pass with an empty hand.
// It stops when the current player is present, or when nobody is.
func (r *Room) autoplay() {
	for r.phase == protocol.PhasePlaying && r.members[r.game.Current].away && r.anyPresent() {
		g, seat := r.game, r.game.Current
		var err error
		var events []protocol.Event
		if len(g.Players[seat].Hand) > 0 {
			card := g.Players[seat].Hand[0]
			err = g.Discard(seat, 0, 0)
			events = append(events, event(protocol.EventCardDiscarded, seat, 0, card))
		} else {
			err = g.Pass(seat)
		}
		if err != nil {
			r.mgr.log.Error("autoplay", "seat", seat, "err", err)
			return
		}
		r.publish(append(events, turnChanged(g.Current)))
	}
}

func (r *Room) anyPresent() bool {
	for _, m := range r.members {
		if !m.away {
			return true
		}
	}
	return false
}
