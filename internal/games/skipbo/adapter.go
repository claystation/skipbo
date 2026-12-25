package skipbo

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

// This file adapts the Skip-Bo engine to the games contract (docs/PLATFORM.md).
// It turns move JSON into engine calls and engine results into events.

// quickStock is the stock size of the Quick preset.
const quickStock = 15

// turnTime is the length of a turn when the 30 s timer is on.
const turnTime = 30 * time.Second

// maxIndex bounds every client-supplied index.
const maxIndex = 1 << 10

// Definition is Skip-Bo as a kind of game.
type Definition struct{}

var _ games.Definition = Definition{}

// ID is "skipbo".
func (Definition) ID() string { return protocol.GameSkipbo }

// Players returns the supported player counts.
func (Definition) Players() (min, max int) { return MinPlayers, MaxPlayers }

// DefaultSettings are the official rules.
func (Definition) DefaultSettings() protocol.Settings {
	return protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.TimerOff}
}

// ApplySettings merges patch into cur. Skip-Bo has two settings, both presets;
// a tiles setting belongs to Rummikub and is refused.
func (Definition) ApplySettings(cur, patch protocol.Settings) (protocol.Settings, error) {
	s := cur
	if patch.Tiles != "" {
		return cur, fmt.Errorf("skipbo has no tiles setting")
	}
	if patch.Stock != "" {
		s.Stock = patch.Stock
	}
	if patch.Timer != "" {
		s.Timer = patch.Timer
	}
	if !slices.Contains(protocol.StockPresets, s.Stock) {
		return cur, fmt.Errorf("unknown stock preset %q", s.Stock)
	}
	if !slices.Contains(protocol.TimerPresets, s.Timer) {
		return cur, fmt.Errorf("unknown timer preset %q", s.Timer)
	}
	return s, nil
}

// TurnTime is 30 seconds with the 30 s timer, and no timer otherwise.
func (Definition) TurnTime(s protocol.Settings) time.Duration {
	if s.Timer == protocol.Timer30 {
		return turnTime
	}
	return 0
}

// New deals a game. Options.First, when not negative, is applied after the
// shuffle, so the same seed deals the same cards whoever starts.
func (d Definition) New(o games.Options) (games.Game, error) {
	s, err := d.ApplySettings(d.DefaultSettings(), o.Settings)
	if err != nil {
		return nil, err
	}
	cfg := DefaultConfig(o.Players)
	if s.Stock == protocol.StockQuick {
		cfg.StockSize = quickStock
	}
	if o.Testing.SkipboStock > 0 {
		cfg.StockSize = o.Testing.SkipboStock
	}
	g, err := New(cfg, o.Seed)
	if err != nil {
		return nil, err
	}
	if o.First >= 0 {
		if o.First >= len(g.Players) {
			return nil, fmt.Errorf("first seat %d out of range", o.First)
		}
		g.Current = o.First
	}
	return Wrap(g), nil
}

// running is a Skip-Bo game in progress. It implements games.Game.
type running struct {
	g *Game
}

// Wrap returns the games.Game for an engine game. The room tests use it to run
// prepared games.
func Wrap(g *Game) games.Game { return &running{g: g} }

func (r *running) Current() int { return r.g.Current }

func (r *running) Winner() (int, bool) { return r.g.Winner, r.g.Winner != NoWinner }

func (r *running) ViewFor(seat int) any { return r.g.ViewFor(seat) }

// AutoMove plays the turn of a seat the server plays for: discard hand card 0
// on pile 0, or pass with an empty hand.
func (r *running) AutoMove(seat int) ([]protocol.Event, error) {
	if !r.seatOK(seat) {
		return nil, translate(ErrBadPlayer)
	}
	if len(r.g.Players[seat].Hand) > 0 {
		return r.discard(seat, 0, 0)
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
		return r.play(seat, mv)
	case kindDiscard:
		return r.discard(seat, *mv.HandIndex, *mv.Pile)
	default:
		return r.pass(seat)
	}
}

func (r *running) play(seat int, mv move) ([]protocol.Event, error) {
	src := sourceOf(*mv.From)
	var card Card
	if r.seatOK(seat) { // an invalid source is refused by the engine below
		card, _ = r.g.Players[seat].Peek(src)
	}
	build := *mv.To
	if err := r.g.Play(seat, src, build); err != nil {
		return nil, translate(err)
	}
	events := []protocol.Event{event(protocol.EventCardPlayed, seat, build, card)}
	if len(r.g.Build[build]) == 0 { // a play always leaves a card, unless it completed the pile
		events = append(events, protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventPileCleared, Pile: &build})
	}
	if r.g.Winner != NoWinner {
		winner := r.g.Winner
		events = append(events, protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventGameOver, Seat: &winner})
	}
	return events, nil
}

func (r *running) discard(seat, handIndex, pile int) ([]protocol.Event, error) {
	var card Card
	if r.seatOK(seat) {
		card, _ = r.g.Players[seat].Peek(Source{Kind: FromHand, Index: handIndex})
	}
	if err := r.g.Discard(seat, handIndex, pile); err != nil {
		return nil, translate(err)
	}
	return []protocol.Event{
		event(protocol.EventCardDiscarded, seat, pile, card),
		turnChanged(r.g.Current),
	}, nil
}

func (r *running) pass(seat int) ([]protocol.Event, error) {
	var wasBuilt []int // build piles that a stalemate break may clear
	for i, pile := range r.g.Build {
		if len(pile) > 0 {
			wasBuilt = append(wasBuilt, i)
		}
	}
	if err := r.g.Pass(seat); err != nil {
		return nil, translate(err)
	}
	var events []protocol.Event
	for _, i := range wasBuilt {
		if len(r.g.Build[i]) == 0 {
			events = append(events, protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventPileCleared, Pile: &i})
		}
	}
	return append(events, turnChanged(r.g.Current)), nil
}

// seatOK reports whether seat is a seat of this game.
func (r *running) seatOK(seat int) bool { return seat >= 0 && seat < len(r.g.Players) }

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

func event(kind string, seat, pile int, card Card) protocol.Event {
	c := int(card)
	return protocol.Event{Type: protocol.TypeEvent, Kind: kind, Seat: &seat, Pile: &pile, Card: &c}
}

func turnChanged(seat int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventTurnChanged, Seat: &seat}
}

// Move kinds on the wire.
const (
	kindPlay    = "play"
	kindDiscard = "discard"
	kindPass    = "pass"
)

// move is a decoded and validated move. Pointers are set for the fields the kind needs.
type move struct {
	Kind      string
	From      *source
	To        *int
	HandIndex *int
	Pile      *int
}

type source struct {
	Kind  string
	Index *int
}

// wireMove is the JSON shape; every field is optional until decodeMove checks it.
type wireMove struct {
	Kind      string      `json:"kind"`
	From      *wireSource `json:"from"`
	To        *int        `json:"to"`
	HandIndex *int        `json:"handIndex"`
	Pile      *int        `json:"pile"`
}

type wireSource struct {
	Kind  string `json:"kind"`
	Index *int   `json:"index"`
}

// decodeMove decodes raw strictly and checks it. Every failure is games.ErrBadMove.
//
//	{"kind":"play","from":{"kind":"hand","index":2},"to":1}
//	{"kind":"discard","handIndex":0,"pile":1}
//	{"kind":"pass"}
//
// from.index is required for hand and discard, and ignored for stock.
// Fields that belong to another kind are malformed.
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
	inRange := func(p *int) bool { return p != nil && *p >= 0 && *p < maxIndex }
	switch w.Kind {
	case kindPlay:
		if w.HandIndex != nil || w.Pile != nil {
			return bad("play takes from and to only")
		}
		if w.From == nil {
			return bad("from required")
		}
		switch w.From.Kind {
		case "hand", "discard":
			if !inRange(w.From.Index) {
				return bad("from.index required and in range")
			}
		case "stock":
		default:
			return bad("unknown from.kind")
		}
		if !inRange(w.To) {
			return bad("to required and in range")
		}
		return move{Kind: kindPlay, From: &source{Kind: w.From.Kind, Index: w.From.Index}, To: w.To}, nil
	case kindDiscard:
		if w.From != nil || w.To != nil {
			return bad("discard takes handIndex and pile only")
		}
		if !inRange(w.HandIndex) || !inRange(w.Pile) {
			return bad("handIndex and pile required and in range")
		}
		return move{Kind: kindDiscard, HandIndex: w.HandIndex, Pile: w.Pile}, nil
	case kindPass:
		if w.From != nil || w.To != nil || w.HandIndex != nil || w.Pile != nil {
			return bad("pass takes no other fields")
		}
		return move{Kind: kindPass}, nil
	default:
		return bad("unknown kind")
	}
}

// sourceOf converts a checked play source to the engine's representation.
func sourceOf(from source) Source {
	switch from.Kind {
	case "stock":
		return Source{Kind: FromStock}
	case "discard":
		return Source{Kind: FromDiscard, Index: *from.Index}
	default:
		return Source{Kind: FromHand, Index: *from.Index}
	}
}
