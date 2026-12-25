package room

import (
	"encoding/json"
	"fmt"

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
		s.move((*Room).start)
	case protocol.Move:
		s.move(func(r *Room, m *member) *protocol.Error { return r.move(m, msg.Move) })
	case protocol.Play, protocol.Discard, protocol.Pass: // deprecated: see legacyMove
		s.move(func(r *Room, m *member) *protocol.Error { return r.move(m, legacyMove(msg)) })
	case protocol.Rematch:
		s.move((*Room).rematch)
	case protocol.SetSettings:
		s.move(func(r *Room, m *member) *protocol.Error { return r.setSettings(m, *msg.Settings) })
	case protocol.Resume:
		s.move((*Room).resume)
	case protocol.React:
		s.move(func(r *Room, m *member) *protocol.Error { return r.react(m, msg.Reaction) })
	case protocol.Rejoin:
		s.rejoin(msg)
	case protocol.Leave:
		s.leave()
	default:
		s.fail(protocol.ErrBadRequest, "unexpected message: "+msg.Type)
	}
}

// Close is called once when the connection ends. The seat is kept for the
// grace period so the player can rejoin.
func (s *Session) Close() {
	if r, m := s.detach(); r != nil {
		r.exec(func() { r.disconnect(m, s.out) })
	}
}

func (s *Session) enter(msg protocol.ClientMessage) {
	if s.room != nil {
		s.fail(protocol.ErrAlreadyInRoom, "already in a room")
		return
	}
	name, ok := cleanName(msg.Name)
	if !ok {
		s.fail(protocol.ErrInvalidName, fmt.Sprintf("nickname must be 1-%d characters", MaxNameRunes))
		return
	}

	var r *Room
	if msg.Type == protocol.CreateRoom {
		var err *protocol.Error
		if r, err = s.mgr.create(msg.Game); err != nil {
			s.fail(err.Code, err.Msg)
			return
		}
	} else if r = s.mgr.find(msg.Code); r == nil {
		s.fail(protocol.ErrRoomNotFound, "no room with that code")
		return
	}

	var m *member
	if s.run(r, protocol.ErrRoomNotFound, func() (err *protocol.Error) { m, err = r.join(name, s.out); return }) {
		s.room, s.me = r, m
	}
}

// run executes fn on r's goroutine. fn returns the error to send, or nil on
// success; stopped is the code used if the room has already shut down. It
// reports success.
func (s *Session) run(r *Room, stopped string, fn func() *protocol.Error) bool {
	err := reject(stopped, "the room no longer exists")
	if !r.exec(func() { err = fn() }) || err != nil {
		s.fail(err.Code, err.Msg)
		return false
	}
	return true
}

// legacyMove rewrites a play, discard or pass message as the move JSON the game
// decodes. Fields that belong to another message are dropped, as they always were.
func legacyMove(msg protocol.ClientMessage) json.RawMessage {
	mv := map[string]any{"kind": msg.Type}
	switch msg.Type {
	case protocol.Play:
		mv["from"], mv["to"] = msg.From, msg.To
	case protocol.Discard:
		mv["handIndex"], mv["pile"] = msg.HandIndex, msg.Pile
	}
	raw, err := json.Marshal(mv)
	if err != nil {
		panic(err) // strings and ints always marshal
	}
	return raw
}

// move runs a gameplay intent on the room goroutine.
func (s *Session) move(fn func(r *Room, m *member) *protocol.Error) {
	if s.room == nil {
		s.fail(protocol.ErrNotInRoom, "not in a room")
		return
	}
	s.run(s.room, protocol.ErrNotInRoom, func() *protocol.Error { return fn(s.room, s.me) })
}

func (s *Session) leave() {
	if r, m := s.detach(); r != nil {
		r.exec(func() { r.leave(m, s.out) })
	}
}

// detach forgets the session's seat and returns it.
func (s *Session) detach() (*Room, *member) {
	r, m := s.room, s.me
	s.room, s.me = nil, nil
	return r, m
}

func (s *Session) rejoin(msg protocol.ClientMessage) {
	if s.room != nil {
		s.fail(protocol.ErrAlreadyInRoom, "already in a room")
		return
	}
	// An unknown room and an unknown token look the same, so codes cannot be probed.
	r := s.mgr.find(msg.Code)
	if r == nil {
		s.fail(protocol.ErrBadToken, "unknown room or token")
		return
	}
	var m *member
	if s.run(r, protocol.ErrBadToken, func() (err *protocol.Error) { m, err = r.rejoin(msg.Token, s.out); return }) {
		s.room, s.me = r, m
	}
}
