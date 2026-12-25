package rummikub

import (
	"slices"

	"github.com/claystation/skipbo/internal/protocol"
)

// View is one player's redacted snapshot of the game. It is the only state
// that may be sent to a client: it never contains other players' racks, the
// draw pile, or the order of the pool. Its JSON shape is shared with the
// protocol spec.
type View struct {
	Game    string       `json:"game"`    // always "rummikub"
	You     int          `json:"you"`     // viewer's seat, or -1 for a spectator
	Players []PlayerView `json:"players"` // indexed by seat
	Table   [][]Tile     `json:"table"`   // every set, in order; [] when empty
	Pool    int          `json:"pool"`    // tiles left in the pool
	Current int          `json:"current"`
	Winner  *int         `json:"winner"` // null while the game is running
	// Result is the stats and awards recap; null until the game has a winner.
	Result *Result `json:"result"`
}

// PlayerView is what everyone may see of a player.
type PlayerView struct {
	RackCount int    `json:"rackCount"`
	Rack      []Tile `json:"rack"` // own view: the tiles (possibly []); everyone else's: null
	Opened    bool   `json:"opened"`
}

// Result is the end-of-game recap. It is empty until the stats are added.
type Result struct{}

// ViewFor returns the redacted view for the player in the given seat. An
// out-of-range seat (use -1) yields a spectator view with no racks. ViewFor
// does not change the game. The view shares no memory with the game.
func (g *Game) ViewFor(seat int) View {
	v := View{
		Game:    protocol.GameRummikub,
		You:     -1,
		Players: make([]PlayerView, len(g.Racks)),
		Table:   make([][]Tile, len(g.Table)),
		Pool:    len(g.Pool),
		Current: g.Current,
	}
	if seat >= 0 && seat < len(g.Racks) {
		v.You = seat
	}
	if g.Winner != NoWinner {
		w := g.Winner
		v.Winner = &w
		v.Result = &Result{}
	}
	for i, set := range g.Table {
		v.Table[i] = slices.Clone(set)
		if v.Table[i] == nil {
			v.Table[i] = []Tile{} // non-nil: an empty set marshals as [], not null
		}
	}
	for i, rack := range g.Racks {
		pv := PlayerView{
			RackCount: len(rack),
			Opened:    g.Opened[i],
		}
		if i == v.You {
			pv.Rack = append([]Tile{}, rack...)
		}
		v.Players[i] = pv
	}
	return v
}
