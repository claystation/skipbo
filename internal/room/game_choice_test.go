package room

import (
	"testing"

	"github.com/claystation/skipbo/internal/protocol"
)

// lobbyGame returns the game id in the room_state the connection last received.
func lobbyGame(t *testing.T, p player) string {
	t.Helper()
	rs, ok := last[protocol.RoomState](p.conn)
	if !ok {
		t.Fatal("no room_state received")
	}
	return rs.Room.Game
}

func TestCreateRoomWithoutGameMakesSkipbo(t *testing.T) {
	m := newManager(t)
	p := connect(m)
	p.s.Handle(protocol.ClientMessage{Type: protocol.CreateRoom, Name: "Ada"})
	if got := lobbyGame(t, p); got != protocol.GameSkipbo {
		t.Fatalf("game %q, want %q", got, protocol.GameSkipbo)
	}
}

func TestCreateRoomWithExplicitSkipboMakesSkipbo(t *testing.T) {
	m := newManager(t)
	p := connect(m)
	p.s.Handle(protocol.ClientMessage{Type: protocol.CreateRoom, Name: "Ada", Game: "skipbo"})
	if got := lobbyGame(t, p); got != "skipbo" {
		t.Fatalf("game %q, want skipbo", got)
	}
}

func TestCreateRoomWithUnknownGameIsRefusedBeforeAnyRoomExists(t *testing.T) {
	m := newManager(t)
	p := connect(m)
	p.s.Handle(protocol.ClientMessage{Type: protocol.CreateRoom, Name: "Ada", Game: "chess"})
	if got := lastError(p.conn); got != protocol.ErrBadRequest {
		t.Fatalf("error %q, want %q", got, protocol.ErrBadRequest)
	}
	if n := m.Stats().Rooms; n != 0 {
		t.Fatalf("%d rooms after a refused create, want 0", n)
	}
	if _, ok := last[protocol.RoomState](p.conn); ok {
		t.Fatal("a refused create still sent a room_state")
	}
}

func TestJoinedRoomReportsItsGame(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada", "Bo")
	if got := lobbyGame(t, ps[1]); got != protocol.GameSkipbo {
		t.Fatalf("joiner sees game %q, want %q", got, protocol.GameSkipbo)
	}
	if r := m.find(code); r == nil {
		t.Fatal("room not found")
	}
}
