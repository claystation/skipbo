package room

import (
	"github.com/claystation/skipbo/internal/protocol"
)

// Reactions are limited per seat: a burst of reactBurst, refilled at reactRate per second.
const (
	reactBurst = 3
	reactRate  = 1.0
)

// react broadcasts a quick reaction from m's seat to everyone as an event. It
// is only allowed during a running game. A seat the server was playing for after
// timeouts is brought back by reacting. Nothing
// is stored or logged: the event is a transient hint, not part of any snapshot.
func (r *Room) react(m *member, reaction string) *protocol.Error {
	seat := r.seatOf(m)
	if seat >= 0 && r.phase == protocol.PhasePlaying {
		r.touch(m, seat, false) // reacting during a game shows the player is there
	}
	switch {
	case seat < 0:
		return reject(protocol.ErrNotInRoom, "not in this room")
	case r.phase != protocol.PhasePlaying:
		return reject(protocol.ErrNotInGame, "reactions are only available during a game")
	}
	now := r.mgr.now()
	if m.reactAt.IsZero() {
		m.reactTokens = reactBurst
	} else {
		m.reactTokens = min(reactBurst, m.reactTokens+now.Sub(m.reactAt).Seconds()*reactRate)
	}
	m.reactAt = now
	if m.reactTokens < 1 {
		return reject(protocol.ErrRateLimited, "too many reactions, slow down")
	}
	m.reactTokens--
	r.emit(protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventReaction, Seat: &seat, Reaction: reaction})
	return nil
}
