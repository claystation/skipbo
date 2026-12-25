// Package games is the contract between the room and a game. A game lives in
// its own package under internal/games (for Skip-Bo, internal/games/skipbo)
// and implements Definition and Game. The room never imports a particular game.
// See docs/PLATFORM.md.
package games

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/claystation/skipbo/internal/protocol"
)

// Definition is a kind of game. It is stateless.
type Definition interface {
	ID() string
	Players() (min, max int)
	DefaultSettings() protocol.Settings
	// ApplySettings merges patch into cur: an omitted (empty) field keeps its value.
	// A field or value this game does not have is an error.
	ApplySettings(cur, patch protocol.Settings) (protocol.Settings, error)
	// TurnTime is the length of a turn under these settings; 0 means no timer.
	TurnTime(s protocol.Settings) time.Duration
	New(o Options) (Game, error)
}

// Options describe one game to deal.
type Options struct {
	Players  int
	Seed     int64
	First    int // seat that moves first; negative leaves it to the seed
	Settings protocol.Settings
	Testing  Testing
}

// Testing holds the overrides behind the testing-only server flags. Zero means "not set".
type Testing struct {
	SkipboStock  int
	RummikubRack int
	RummikubMeld int
}

// Game is one running game. The room goroutine is its only caller.
type Game interface {
	Current() int
	Winner() (seat int, over bool)
	// Move decodes, validates and applies one move. On error nothing has changed.
	// The events are in order and include turn_changed or game_over.
	Move(seat int, raw json.RawMessage) ([]protocol.Event, error)
	// AutoMove plays a whole turn for a player who is away or out of time.
	AutoMove(seat int) ([]protocol.Event, error)
	// ViewFor is the redacted snapshot for one seat. It must marshal to JSON with
	// the fields game, you, current, winner, players and result.
	ViewFor(seat int) any
}

var (
	ErrNotYourTurn = errors.New("not your turn")  // -> not_your_turn
	ErrGameOver    = errors.New("game is over")   // -> not_in_game
	ErrBadMove     = errors.New("malformed move") // -> bad_request
)

// Any other error from Move becomes illegal_move, with its text as msg.
