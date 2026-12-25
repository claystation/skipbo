package rummikub

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/claystation/skipbo/internal/games"
	"github.com/claystation/skipbo/internal/protocol"
)

// This file adapts the Rummikub engine to the games contract (docs/PLATFORM.md).
// It turns move JSON into engine calls and engine results into events.

// quickRack is the rack size of the Quick preset (settings.tiles = quick).
const quickRack = 10

// Move kinds on the wire.
const (
	kindPlay = "play"
	kindDraw = "draw"
	kindPass = "pass"
)

// tilesPresets and timerPresets are the settings values this game accepts.
var (
	tilesPresets = []string{protocol.TilesClassic, protocol.TilesQuick}
	timerPresets = []string{protocol.TimerOff, protocol.Timer60, protocol.Timer120}
)

// Definition is Rummikub as a kind of game.
type Definition struct{}

var _ games.Definition = Definition{}

// ID is "rummikub".
func (Definition) ID() string { return protocol.GameRummikub }

// Players returns the supported player counts.
func (Definition) Players() (min, max int) { return MinPlayers, MaxPlayers }

// DefaultSettings are the official rules with no turn timer.
func (Definition) DefaultSettings() protocol.Settings {
	return protocol.Settings{Tiles: protocol.TilesClassic, Timer: protocol.TimerOff}
}

// ApplySettings merges patch into cur. Rummikub has no stock setting and no
// 30 s timer; both are refused.
func (Definition) ApplySettings(cur, patch protocol.Settings) (protocol.Settings, error) {
	s := cur
	if patch.Stock != "" {
		return cur, fmt.Errorf("rummikub has no stock setting")
	}
	if patch.Tiles != "" {
		s.Tiles = patch.Tiles
	}
	if patch.Timer != "" {
		s.Timer = patch.Timer
	}
	if !slices.Contains(tilesPresets, s.Tiles) {
		return cur, fmt.Errorf("unknown tiles preset %q", s.Tiles)
	}
	if !slices.Contains(timerPresets, s.Timer) {
		return cur, fmt.Errorf("unknown timer preset %q", s.Timer)
	}
	return s, nil
}

// TurnTime is 60 or 120 seconds with the matching timer, and no timer otherwise.
func (Definition) TurnTime(s protocol.Settings) time.Duration {
	switch s.Timer {
	case protocol.Timer60:
		return 60 * time.Second
	case protocol.Timer120:
		return 120 * time.Second
	default:
		return 0
	}
}

// New deals a game. Options.First, when not negative, is both the seat that
// moves now and the starting seat for the final tie-break; it is applied after
// the shuffle, so the same seed deals the same tiles whoever starts. The
// testing overrides win over the settings when they are set.
func (d Definition) New(o games.Options) (games.Game, error) {
	s, err := d.ApplySettings(d.DefaultSettings(), o.Settings)
	if err != nil {
		return nil, err
	}
	cfg := DefaultConfig(o.Players)
	if s.Tiles == protocol.TilesQuick {
		cfg.RackSize = quickRack
	}
	if o.Testing.RummikubRack > 0 {
		cfg.RackSize = o.Testing.RummikubRack
	}
	if o.Testing.RummikubMeld > 0 {
		cfg.InitialMeld = o.Testing.RummikubMeld
	}
	g, err := New(cfg, o.Seed)
	if err != nil {
		return nil, err
	}
	if o.First >= 0 {
		if o.First >= cfg.Players {
			return nil, fmt.Errorf("first seat %d out of range", o.First)
		}
		g.First, g.Current = o.First, o.First
	}
	return Wrap(g), nil
}

// running is a Rummikub game in progress. It implements games.Game.
type running struct {
	g *Game
}

// Wrap returns the games.Game for an engine game. The room tests use it to run
// prepared games.
func Wrap(g *Game) games.Game { return &running{g: g} }

func (r *running) Current() int { return r.g.Current }

func (r *running) Winner() (int, bool) { return r.g.Winner, r.g.Winner != NoWinner }

func (r *running) ViewFor(seat int) any { return r.g.ViewFor(seat) }

// AutoMove plays the turn of a seat the server plays for: draw while the pool
// has tiles, otherwise pass.
func (r *running) AutoMove(seat int) ([]protocol.Event, error) {
	if seat < 0 || seat >= len(r.g.Racks) {
		return nil, ErrBadPlayer
	}
	if len(r.g.Pool) > 0 {
		return r.draw(seat)
	}
	return r.pass(seat)
}

// Move decodes one move and applies it. A malformed move changes nothing.
func (r *running) Move(seat int, raw json.RawMessage) ([]protocol.Event, error) {
	mv, err := decodeMove(raw)
	if err != nil {
		return nil, err
	}
	switch mv.Kind {
	case kindPlay:
		return r.play(seat, mv.Sets)
	case kindDraw:
		return r.draw(seat)
	default:
		return r.pass(seat)
	}
}

func (r *running) play(seat int, sets [][]Tile) ([]protocol.Event, error) {
	before := 0
	if seat >= 0 && seat < len(r.g.Racks) {
		before = len(r.g.Racks[seat])
	}
	if err := r.g.Play(seat, sets); err != nil {
		return nil, translate(err)
	}
	count := before - len(r.g.Racks[seat])
	return r.end([]protocol.Event{seatCount(protocol.EventTilesPlayed, seat, count)}), nil
}

func (r *running) draw(seat int) ([]protocol.Event, error) {
	if err := r.g.Draw(seat); err != nil {
		return nil, translate(err)
	}
	return r.end([]protocol.Event{seatEvent(protocol.EventTileDrawn, seat)}), nil
}

func (r *running) pass(seat int) ([]protocol.Event, error) {
	if err := r.g.Pass(seat); err != nil {
		return nil, translate(err)
	}
	return r.end([]protocol.Event{seatEvent(protocol.EventTurnPassed, seat)}), nil
}

// end closes a move: game_over with the winner's seat if the move ended the
// game (a blocked game can end on a pass by anyone), else turn_changed.
func (r *running) end(events []protocol.Event) []protocol.Event {
	if r.g.Winner != NoWinner {
		return append(events, seatEvent(protocol.EventGameOver, r.g.Winner))
	}
	return append(events, seatEvent(protocol.EventTurnChanged, r.g.Current))
}

// translate maps the engine's sentinel errors to the games ones. The error text
// is kept, so the room can still send it as the message.
func translate(err error) error {
	switch {
	case errors.Is(err, ErrNotYourTurn):
		return sentinel{err, games.ErrNotYourTurn}
	case errors.Is(err, ErrGameOver):
		return sentinel{err, games.ErrGameOver}
	default:
		return err
	}
}

// sentinel is an engine error that also matches a games sentinel with errors.Is.
type sentinel struct {
	err    error
	target error
}

func (s sentinel) Error() string        { return s.err.Error() }
func (s sentinel) Unwrap() error        { return s.err }
func (s sentinel) Is(target error) bool { return target == s.target }

// seatEvent is an event that says only which seat it concerns.
func seatEvent(kind string, seat int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: kind, Seat: &seat}
}

// seatCount is an event with a seat and a count.
func seatCount(kind string, seat, count int) protocol.Event {
	e := seatEvent(kind, seat)
	e.Count = &count
	return e
}

// move is a decoded and validated move.
type move struct {
	Kind string
	Sets [][]Tile // play only
}

// wireMove is the JSON shape. Sets stays raw so that a missing or null sets
// can be told apart from an empty one, and a draw or pass can be refused when
// it carries sets at all.
type wireMove struct {
	Kind string          `json:"kind"`
	Sets json.RawMessage `json:"sets"`
}

// decodeMove decodes raw strictly and checks it. Every failure is games.ErrBadMove.
//
//	{"kind":"play","sets":[[0,13,39],[1,2,3]]}
//	{"kind":"draw"}
//	{"kind":"pass"}
func decodeMove(raw json.RawMessage) (move, error) {
	bad := func(why string) (move, error) {
		return move{}, fmt.Errorf("%w: %s", games.ErrBadMove, why)
	}
	var w wireMove
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return bad("invalid JSON")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return bad("trailing data")
	}
	switch w.Kind {
	case kindPlay:
		sets, err := decodeSets(w.Sets)
		if err != nil {
			return bad(err.Error())
		}
		return move{Kind: kindPlay, Sets: sets}, nil
	case kindDraw, kindPass:
		if len(w.Sets) > 0 {
			return bad(w.Kind + " takes no sets")
		}
		return move{Kind: w.Kind}, nil
	default:
		return bad("unknown kind")
	}
}

// decodeSets checks the sets of a play. Counts are checked before any tile is
// copied: at most TileCount sets and TileCount tiles in all, no empty set, and
// every id 0-105. A null inside the list is refused, not read as tile 0.
func decodeSets(raw json.RawMessage) ([][]Tile, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("sets required")
	}
	var wire [][]*int
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, errors.New("sets must be lists of tile ids")
	}
	if len(wire) == 0 || len(wire) > TileCount {
		return nil, fmt.Errorf("sets must hold 1 to %d sets", TileCount)
	}
	total := 0
	for _, set := range wire {
		total += len(set)
		if len(set) == 0 {
			return nil, errors.New("a set must not be empty")
		}
		if total > TileCount {
			return nil, fmt.Errorf("sets must hold at most %d tiles", TileCount)
		}
	}
	sets := make([][]Tile, len(wire))
	for i, set := range wire {
		sets[i] = make([]Tile, len(set))
		for j, id := range set {
			if id == nil || !Valid(Tile(*id)) {
				return nil, fmt.Errorf("tile ids are 0-%d", TileCount-1)
			}
			sets[i][j] = Tile(*id)
		}
	}
	return sets, nil
}
