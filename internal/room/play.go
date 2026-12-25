package room

import (
	"errors"

	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

// Gameplay intents. They run on the room goroutine: the engine validates the
// move, then every player gets the resulting events followed by their own view.

func (r *Room) play(m *member, from protocol.SourceRef, build int) *protocol.Error {
	g, seat, err := r.running(m)
	if err != nil {
		return err
	}
	defer r.moving(m)()
	src := gameSource(from)
	card, _ := g.Players[seat].Peek(src) // an invalid source is rejected by the engine below
	if e := g.Play(seat, src, build); e != nil {
		return moveError(e)
	}
	events := []protocol.Event{event(protocol.EventCardPlayed, seat, build, card)}
	if len(g.Build[build]) == 0 { // a play always leaves a card, unless it completed the pile
		events = append(events, protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventPileCleared, Pile: &build})
	}
	if g.Winner != skipbo.NoWinner {
		r.phase = protocol.PhaseFinished
		r.mgr.gamesFinished.Add(1)
		r.endGame()
		r.log.Info("game finished", "winner", seat)
		events = append(events, protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventGameOver, Seat: &seat})
	}
	r.publish(events)
	r.touch(m, seat, true) // after publish: events must reach clients before any snapshot touch may send
	return nil
}

func (r *Room) discard(m *member, handIndex, pile int) *protocol.Error {
	g, seat, err := r.running(m)
	if err != nil {
		return err
	}
	defer r.moving(m)()
	if err := r.discardCard(g, seat, handIndex, pile); err != nil {
		return moveError(err)
	}
	r.touch(m, seat, true)
	r.autoplay()
	return nil
}

// discardCard moves a hand card to a discard pile, ending the turn, and publishes the result.
func (r *Room) discardCard(g *skipbo.Game, seat, handIndex, pile int) error {
	card, _ := g.Players[seat].Peek(skipbo.Source{Kind: skipbo.FromHand, Index: handIndex})
	if err := g.Discard(seat, handIndex, pile); err != nil {
		return err
	}
	r.publish([]protocol.Event{
		event(protocol.EventCardDiscarded, seat, pile, card),
		turnChanged(g.Current),
	})
	return nil
}

func (r *Room) pass(m *member) *protocol.Error {
	g, seat, err := r.running(m)
	if err != nil {
		return err
	}
	defer r.moving(m)()
	if err := r.passTurn(g, seat); err != nil {
		return moveError(err)
	}
	r.touch(m, seat, true)
	r.autoplay()
	return nil
}

// passTurn ends the turn of a player with an empty hand and publishes the
// result, including any build piles that a stalemate break cleared.
func (r *Room) passTurn(g *skipbo.Game, seat int) error {
	var wasBuilt []int // build piles that a stalemate break may clear
	for i, pile := range g.Build {
		if len(pile) > 0 {
			wasBuilt = append(wasBuilt, i)
		}
	}
	if err := g.Pass(seat); err != nil {
		return err
	}
	var events []protocol.Event
	for _, i := range wasBuilt {
		if len(g.Build[i]) == 0 {
			events = append(events, protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventPileCleared, Pile: &i})
		}
	}
	r.publish(append(events, turnChanged(g.Current)))
	return nil
}

// running returns the running game and the member's seat, or the error to send
// if no game is running.
func (r *Room) running(m *member) (*skipbo.Game, int, *protocol.Error) {
	if r.phase != protocol.PhasePlaying {
		return nil, 0, reject(protocol.ErrNotInGame, "no game is running")
	}
	seat := r.seatOf(m)
	if seat < 0 {
		return nil, 0, reject(protocol.ErrNotInRoom, "not in this room")
	}
	return r.game, seat, nil
}

// publish sends events and then each player's view of the state they led to.
func (r *Room) publish(events []protocol.Event) {
	r.emit(events...)
	r.resetTurnTimer() // every card restarts the clock; a finished game stops it
	if r.phase == protocol.PhaseFinished {
		r.afterPresenceChange() // refreshes the roster with the new phase; a finished room nobody watches is deleted
	}
	r.broadcastGame()
}

func moveError(err error) *protocol.Error {
	switch {
	case errors.Is(err, skipbo.ErrNotYourTurn):
		return reject(protocol.ErrNotYourTurn, err.Error())
	case errors.Is(err, skipbo.ErrGameOver):
		return reject(protocol.ErrNotInGame, err.Error())
	default:
		return reject(protocol.ErrIllegalMove, err.Error())
	}
}

func event(kind string, seat, pile int, card skipbo.Card) protocol.Event {
	c := int(card)
	return protocol.Event{Type: protocol.TypeEvent, Kind: kind, Seat: &seat, Pile: &pile, Card: &c}
}

func turnChanged(seat int) protocol.Event {
	return protocol.Event{Type: protocol.TypeEvent, Kind: protocol.EventTurnChanged, Seat: &seat}
}

// gameSource converts a validated play source to the engine's representation.
// Kinds are the wire strings; the engine has its own constants.
func gameSource(from protocol.SourceRef) skipbo.Source {
	switch from.Kind {
	case "stock":
		return skipbo.Source{Kind: skipbo.FromStock}
	case "discard":
		return skipbo.Source{Kind: skipbo.FromDiscard, Index: *from.Index}
	default:
		return skipbo.Source{Kind: skipbo.FromHand, Index: *from.Index}
	}
}
