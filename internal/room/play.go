package room

import (
	"encoding/json"
	"errors"

	"github.com/claystation/skipbo/internal/games"
	"github.com/claystation/skipbo/internal/protocol"
)

// Moves. They run on the room goroutine: the game decodes and validates the
// move, then every player gets the resulting events followed by their own view.

// move applies a player's move, passed on unread, to the running game.
func (r *Room) move(m *member, raw json.RawMessage) *protocol.Error {
	seat, err := r.running(m)
	if err != nil {
		return err
	}
	defer r.moving(m)()
	events, e := r.game.Move(seat, raw)
	if e != nil {
		return moveError(e)
	}
	r.applied(events)
	r.touch(m, seat, true) // after publishing: events must reach clients before any snapshot touch may send
	r.autoplay()
	return nil
}

// applied follows up on every move the game accepted, from a player or made by
// the server for one: it closes the game if that move ended it, then publishes.
// Any move can end a game, and the winner need not be the seat that moved.
func (r *Room) applied(events []protocol.Event) {
	if winner, over := r.game.Winner(); over {
		r.phase = protocol.PhaseFinished
		r.counts.finished.Add(1)
		r.endGame()
		r.log.Info("game finished", "game", r.def.ID(), "winner", winner)
	}
	r.publish(events)
}

// running returns the member's seat, or the error to send if no game is running.
func (r *Room) running(m *member) (int, *protocol.Error) {
	if r.phase != protocol.PhasePlaying {
		return 0, reject(protocol.ErrNotInGame, "no game is running")
	}
	seat := r.seatOf(m)
	if seat < 0 {
		return 0, reject(protocol.ErrNotInRoom, "not in this room")
	}
	return seat, nil
}

// publish sends events and then each player's view of the state they led to.
func (r *Room) publish(events []protocol.Event) {
	r.emit(events...)
	r.resetTurnTimer() // every move restarts the clock; a finished game stops it
	if r.phase == protocol.PhaseFinished {
		r.afterPresenceChange() // refreshes the roster with the new phase; a finished room nobody watches is deleted
	}
	r.broadcastGame()
}

func moveError(err error) *protocol.Error {
	switch {
	case errors.Is(err, games.ErrNotYourTurn):
		return reject(protocol.ErrNotYourTurn, err.Error())
	case errors.Is(err, games.ErrGameOver):
		return reject(protocol.ErrNotInGame, err.Error())
	case errors.Is(err, games.ErrBadMove):
		return reject(protocol.ErrBadRequest, err.Error())
	default:
		return reject(protocol.ErrIllegalMove, err.Error())
	}
}
