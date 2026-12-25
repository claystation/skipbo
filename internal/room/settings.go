package room

import (
	"slices"

	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

// quickStock is the stock size of the Quick preset.
const quickStock = 15

// defaultSettings are the official rules.
func defaultSettings() protocol.Settings {
	return protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.TimerOff}
}

// gameConfig returns the rules for a game of the given size. The server's
// -stock-size testing flag wins over the host's choice, so seeded e2e games
// keep their length. The room's settings still report the host's preset: the
// mismatch is deliberate and only exists on test servers.
func (r *Room) gameConfig(players int) skipbo.Config {
	cfg := r.mgr.cfg.GameConfig(players)
	if r.mgr.cfg.StockSize == 0 && r.settings.Stock == protocol.StockQuick {
		cfg.StockSize = quickStock
	}
	return cfg
}

// setSettings lets the host change the rules while the room is still in the lobby.
func (r *Room) setSettings(m *member, s protocol.Settings) *protocol.Error {
	switch {
	case r.seatOf(m) < 0:
		return reject(protocol.ErrNotInRoom, "not in this room")
	case !r.isHost(m):
		return reject(protocol.ErrNotHost, "only the host can change the rules")
	case r.phase != protocol.PhaseLobby:
		return reject(protocol.ErrGameStarted, "the rules can only be changed before the game starts")
	}
	// An omitted field keeps the room's current value.
	if s.Stock == "" {
		s.Stock = r.settings.Stock
	}
	if s.Timer == "" {
		s.Timer = r.settings.Timer
	}
	if !slices.Contains(protocol.StockPresets, s.Stock) || !slices.Contains(protocol.TimerPresets, s.Timer) {
		return reject(protocol.ErrBadRequest, "unknown stock or timer preset")
	}
	if s == r.settings {
		return nil
	}
	r.settings = s
	r.broadcastRoom()
	return nil
}
