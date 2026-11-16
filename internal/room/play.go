package room

import (
	"errors"

	"github.com/claystation/skipbo/internal/game"
	"github.com/claystation/skipbo/internal/protocol"
)

// Gameplay intents. They run on the room goroutine: the engine validates the
// move, then every player gets the resulting events followed by their own view.

func (r *Room) play(m *member, from protocol.SourceRef, build int) *protocol.Error {
	g, seat, err := r.turn(m)
	if err != nil {
		return err
	}
	src := from.GameSource()
	card, _ := peek(g.Players[seat], src) // an invalid source is rejected by the engine below
	if e := g.Play(seat, src, build); e != nil {
		return moveError(e)
	}
	events := []protocol.Event{event(protocol.EventCardPlayed, seat, build, card)}
	if len(g.Build[build]) == 0 { // a play always leaves a card, unless it completed the pile
		events = append(events, protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventPileCleared, Pile: &build})
	}
	if g.Winner != game.NoWinner {
		r.phase = protocol.PhaseFinished
		events = append(events, protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventGameOver, Seat: &seat})
	}
	r.publish(events)
	return nil
}

func (r *Room) discard(m *member, handIndex, pile int) *protocol.Error {
	g, seat, err := r.turn(m)
	if err != nil {
		return err
	}
	card, _ := peek(g.Players[seat], game.Source{Kind: game.FromHand, Index: handIndex})
	if e := g.Discard(seat, handIndex, pile); e != nil {
		return moveError(e)
	}
	r.publish([]protocol.Event{
		event(protocol.EventCardDiscarded, seat, pile, card),
		turnChanged(g.Current),
	})
	return nil
}

func (r *Room) pass(m *member) *protocol.Error {
	g, seat, err := r.turn(m)
	if err != nil {
		return err
	}
	if e := g.Pass(seat); e != nil {
		return moveError(e)
	}
	r.publish([]protocol.Event{turnChanged(g.Current)})
	return nil
}

// turn returns the running game and the member's seat, or the error to send
// if no game is running.
func (r *Room) turn(m *member) (*game.Game, int, *protocol.Error) {
	if r.phase != protocol.PhasePlaying {
		return nil, 0, reject(protocol.ErrNotInGame, "no game is running")
	}
	return r.game, r.seatOf(m), nil
}

// publish sends events and then each player's view of the state they led to.
func (r *Room) publish(events []protocol.Event) {
	for _, m := range r.members {
		if m.out == nil {
			continue
		}
		for _, e := range events {
			m.out.Send(e)
		}
	}
	if r.phase == protocol.PhaseFinished {
		r.broadcastRoom() // phase changed
	}
	r.broadcastGame()
}

func moveError(err error) *protocol.Error {
	switch {
	case errors.Is(err, game.ErrNotYourTurn):
		return reject(protocol.ErrNotYourTurn, err.Error())
	case errors.Is(err, game.ErrGameOver):
		return reject(protocol.ErrNotInGame, err.Error())
	default:
		return reject(protocol.ErrIllegalMove, err.Error())
	}
}

// peek returns the card a source refers to, if it exists.
func peek(p game.Player, s game.Source) (game.Card, bool) {
	var pile []game.Card
	switch s.Kind {
	case game.FromHand:
		if s.Index >= 0 && s.Index < len(p.Hand) {
			return p.Hand[s.Index], true
		}
		return 0, false
	case game.FromStock:
		pile = p.Stock
	case game.FromDiscard:
		if s.Index < 0 || s.Index >= len(p.Discard) {
			return 0, false
		}
		pile = p.Discard[s.Index]
	}
	if len(pile) == 0 {
		return 0, false
	}
	return pile[len(pile)-1], true
}

func event(kind string, seat, pile int, card game.Card) protocol.Event {
	c := int(card)
	return protocol.Event{Type: protocol.TypeEvent, Kind: kind, Seat: &seat, Pile: &pile, Card: &c}
}

func turnChanged(seat int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventTurnChanged, Seat: &seat}
}
