package room

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games"
	"github.com/claystation/skipbo/internal/protocol"
)

// fakeDef is a tiny game that shares nothing with Skip-Bo: any move passes the
// turn on, and a turn played by the server ends the game with seat 0 as the winner.
type fakeDef struct{}

func (fakeDef) ID() string                         { return "fake" }
func (fakeDef) Players() (int, int)                { return 2, 3 }
func (fakeDef) DefaultSettings() protocol.Settings { return protocol.Settings{} }
func (fakeDef) ApplySettings(cur, _ protocol.Settings) (protocol.Settings, error) {
	return cur, nil
}
func (fakeDef) TurnTime(protocol.Settings) time.Duration { return 0 }
func (fakeDef) New(o games.Options) (games.Game, error) {
	return &fakeGame{players: o.Players, current: max(o.First, 0)}, nil
}

type fakeGame struct {
	players, current int
	over             bool
}

func (g *fakeGame) Current() int { return g.current }
func (g *fakeGame) Winner() (int, bool) {
	if !g.over {
		return -1, false
	}
	return 0, true
}
func (g *fakeGame) Move(seat int, _ json.RawMessage) ([]protocol.Event, error) {
	if seat != g.current {
		return nil, games.ErrNotYourTurn
	}
	g.current = (g.current + 1) % g.players
	return []protocol.Event{seatEvent(protocol.EventTurnChanged, g.current)}, nil
}
func (g *fakeGame) AutoMove(int) ([]protocol.Event, error) {
	g.over = true
	return []protocol.Event{seatEvent(protocol.EventGameOver, 0)}, nil
}
func (g *fakeGame) ViewFor(seat int) any { return map[string]int{"you": seat} }

// A game may end on a turn the server plays, and another seat may win it.
func TestGameEndingInAutoMoveFinishesTheRoomAndAllowsARematch(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada", "Bo", "Cy")
	r := m.find(code)
	r.exec(func() { r.def, r.settings = fakeDef{}, protocol.Settings{} })
	ps[0].do(protocol.StartGame, "", "")
	ps[2].do(protocol.Leave, "", "") // the server plays for Cy from now on
	ps[0].do(protocol.Pass, "", "")
	n := len(ps[0].conn.all())

	ps[1].do(protocol.Pass, "", "") // now it is Cy's turn: the server's move ends the game

	want := []string{"event:turn_changed", protocol.TypeGameState,
		"event:game_over", protocol.TypeRoomState, protocol.TypeGameState}
	if got := kinds(ps[0].conn, n); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !sawEvent(ps[1], protocol.EventGameOver, 0) {
		t.Error("game_over must name the winner, seat 0")
	}
	if rs := roomOf(t, ps[1]); rs.Phase != protocol.PhaseFinished {
		t.Errorf("phase = %q, want finished", rs.Phase)
	}
	if st := m.Stats(); st.GamesFinished != 1 || st.GamesActive != 0 {
		t.Errorf("stats after the game = %+v", st)
	}

	ps[0].do(protocol.Rematch, "", "")
	ps[1].do(protocol.Rematch, "", "")
	if rs := roomOf(t, ps[0]); rs.Phase != protocol.PhasePlaying || len(rs.Players) != 2 {
		t.Errorf("room after the rematch = %+v", rs)
	}
	if st := m.Stats(); st.GamesStarted != 2 || st.GamesActive != 1 {
		t.Errorf("stats after the rematch = %+v", st)
	}
	if got := current(r); got != 1 {
		t.Errorf("rematch starts at seat %d, want 1", got)
	}
}

func TestMoveErrorsMapToProtocolCodes(t *testing.T) {
	for err, want := range map[error]string{
		games.ErrNotYourTurn:       protocol.ErrNotYourTurn,
		games.ErrGameOver:          protocol.ErrNotInGame,
		games.ErrBadMove:           protocol.ErrBadRequest,
		errors.New("no such pile"): protocol.ErrIllegalMove,
	} {
		if got := moveError(err); got.Code != want || got.Msg != err.Error() {
			t.Errorf("%v: got %+v, want code %s", err, got, want)
		}
	}
}
