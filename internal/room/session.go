package room

import (
	"strings"

	"github.com/claystation/skipbo/internal/protocol"
)

// Session is one connection's view of the room layer. Its methods must be
// called from a single goroutine (the connection's read loop).
type Session struct {
	mgr  *Manager
	out  Sender
	room *Room
	me   *member
}

// Connect returns the session for a new connection.
func (m *Manager) Connect(out Sender) *Session { return &Session{mgr: m, out: out} }

func (s *Session) fail(code, msg string) { s.out.Send(protocol.NewError(code, msg)) }

// Handle processes one validated client message.
func (s *Session) Handle(msg protocol.ClientMessage) {
	switch msg.Type {
	case protocol.CreateRoom, protocol.JoinRoom:
		s.enter(msg)
	case protocol.StartGame:
		s.startGame()
	case protocol.Leave:
		s.leave()
	default:
		s.fail(protocol.ErrBadRequest, "not supported yet: "+msg.Type)
	}
}

// Close is called once when the connection ends.
func (s *Session) Close() { s.leave() }

func (s *Session) enter(msg protocol.ClientMessage) {
	if s.room != nil {
		s.fail(protocol.ErrAlreadyInRoom, "already in a room")
		return
	}
	name, ok := cleanName(msg.Name)
	if !ok {
		s.fail(protocol.ErrInvalidName, "nickname must be 1-20 characters")
		return
	}

	var r *Room
	if msg.Type == protocol.CreateRoom {
		var ok bool
		if r, ok = s.mgr.create(); !ok {
			s.fail(protocol.ErrServerBusy, "server is shutting down")
			return
		}
	} else if r = s.mgr.find(strings.ToUpper(strings.TrimSpace(msg.Code))); r == nil {
		s.fail(protocol.ErrRoomNotFound, "no room with that code")
		return
	}

	var m *member
	var code string
	if !r.exec(func() { m, code = r.join(name, s.out) }) {
		code = protocol.ErrRoomNotFound
	}
	if code != "" {
		s.fail(code, "cannot join this room")
		return
	}
	s.room, s.me = r, m
}

func (s *Session) startGame() {
	if s.room == nil {
		s.fail(protocol.ErrNotInRoom, "not in a room")
		return
	}
	var code string
	if !s.room.exec(func() { code = s.room.start(s.me) }) {
		code = protocol.ErrNotInRoom
	}
	if code != "" {
		s.fail(code, "cannot start the game")
	}
}

func (s *Session) leave() {
	if s.room == nil {
		return
	}
	r, m := s.room, s.me
	s.room, s.me = nil, nil
	r.exec(func() { r.leave(m) })
}
