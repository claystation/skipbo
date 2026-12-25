package room

import (
	"github.com/claystation/skipbo/internal/protocol"
)

// setSettings lets the host change the rules while the room is still in the
// lobby. The room's game decides which settings and values exist.
func (r *Room) setSettings(m *member, patch protocol.Settings) *protocol.Error {
	switch {
	case r.seatOf(m) < 0:
		return reject(protocol.ErrNotInRoom, "not in this room")
	case !r.isHost(m):
		return reject(protocol.ErrNotHost, "only the host can change the rules")
	case r.phase != protocol.PhaseLobby:
		return reject(protocol.ErrGameStarted, "the rules can only be changed before the game starts")
	}
	s, err := r.def.ApplySettings(r.settings, patch) // an omitted field keeps the room's current value
	if err != nil {
		return reject(protocol.ErrBadRequest, err.Error())
	}
	if s == r.settings {
		return nil
	}
	r.settings = s
	r.broadcastRoom()
	return nil
}
