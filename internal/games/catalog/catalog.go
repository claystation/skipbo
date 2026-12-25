// Package catalog lists the games the server offers. Adding a game means one
// line in the list below (docs/PLATFORM.md). Only this package and the game
// packages it names know about particular games; the room sees games.Definition.
package catalog

import (
	"github.com/claystation/skipbo/internal/games"
	"github.com/claystation/skipbo/internal/games/rummikub"
	"github.com/claystation/skipbo/internal/games/skipbo"
)

// all is the list of games, in the order the lobby shows them.
var all = []games.Definition{
	skipbo.Definition{},
	rummikub.Definition{},
}

// All returns the games the server offers, in display order.
func All() []games.Definition {
	return append([]games.Definition(nil), all...)
}

// Get returns the game with the given id.
func Get(id string) (games.Definition, bool) {
	for _, d := range all {
		if d.ID() == id {
			return d, true
		}
	}
	return nil, false
}
