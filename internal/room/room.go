// Package room holds the in-memory room registry and the per-room actor that
// owns a lobby and its game. All room state is touched only by the room's own
// goroutine; connections talk to it through Session.
package room

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"math/big"
	mrand "math/rand/v2"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/claystation/skipbo/internal/game"
	"github.com/claystation/skipbo/internal/protocol"
)

const (
	// CodeLength is the length of a room code.
	CodeLength = 5
	// MaxNameRunes is the longest accepted nickname.
	MaxNameRunes = 20

	// Room codes avoid look-alikes (0/O, 1/I).
	codeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
)

// Sender delivers server messages to one connection. Send must never block.
type Sender interface {
	Send(msg any)
}

// Manager is the registry of rooms.
type Manager struct {
	log *slog.Logger

	mu     sync.Mutex
	rooms  map[string]*Room
	closed bool
}

// NewManager returns an empty registry.
func NewManager(log *slog.Logger) *Manager {
	return &Manager{log: log, rooms: map[string]*Room{}}
}

// Close stops every room. New rooms are refused afterwards.
func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	rooms := make([]*Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		rooms = append(rooms, r)
	}
	m.mu.Unlock()
	for _, r := range rooms {
		r.stop()
	}
}

// create registers a new room under a fresh code and starts its goroutine.
func (m *Manager) create() (*Room, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, false
	}
	for {
		code := newCode()
		if _, taken := m.rooms[code]; taken {
			continue
		}
		r := newRoom(m, code)
		m.rooms[code] = r
		go r.run()
		return r, true
	}
}

func (m *Manager) find(code string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rooms[code]
}

func (m *Manager) remove(r *Room) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rooms[r.code] == r {
		delete(m.rooms, r.code)
	}
}

func newCode() string {
	b := make([]byte, CodeLength)
	n := big.NewInt(int64(len(codeAlphabet)))
	for i := range b {
		v, err := rand.Int(rand.Reader, n)
		if err != nil {
			panic(err) // crypto/rand does not fail on supported platforms
		}
		b[i] = codeAlphabet[v.Int64()]
	}
	return string(b)
}

func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// cleanName trims a nickname and reports whether it is acceptable.
func cleanName(s string) (string, bool) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	return s, n > 0 && n <= MaxNameRunes
}

// member is one seat. out is nil while the player is disconnected.
type member struct {
	name  string
	token string
	out   Sender
}

// Room is a lobby and, once started, a game. Its fields are owned by run.
type Room struct {
	mgr  *Manager
	code string
	cmds chan func()
	quit chan struct{}
	once sync.Once

	members []*member // index is the seat; the host is always members[0]
	phase   string
	game    *game.Game
}

func newRoom(m *Manager, code string) *Room {
	return &Room{
		mgr: m, code: code, phase: protocol.PhaseLobby,
		cmds: make(chan func()), quit: make(chan struct{}),
	}
}

func (r *Room) run() {
	for {
		select {
		case fn := <-r.cmds:
			fn()
		case <-r.quit:
			return
		}
	}
}

// stop shuts the room down and removes it from the registry. Safe to call from
// any goroutine, including the room's own.
func (r *Room) stop() {
	r.once.Do(func() {
		close(r.quit)
		r.mgr.remove(r)
	})
}

// exec runs fn on the room goroutine and waits for it. It reports false if the
// room has stopped, in which case fn did not run.
func (r *Room) exec(fn func()) bool {
	done := make(chan struct{})
	select {
	case r.cmds <- func() { fn(); close(done) }:
		<-done
		return true
	case <-r.quit:
		return false
	}
}

// ---- everything below runs on the room goroutine ----

func (r *Room) seatOf(m *member) int {
	for i, x := range r.members {
		if x == m {
			return i
		}
	}
	return -1
}

func (r *Room) join(name string, out Sender) (*member, string) {
	switch {
	case r.phase != protocol.PhaseLobby:
		return nil, protocol.ErrGameStarted
	case len(r.members) >= game.MaxPlayers:
		return nil, protocol.ErrRoomFull
	}
	m := &member{name: name, token: newToken(), out: out}
	r.members = append(r.members, m)
	out.Send(protocol.Joined{Type: protocol.TypeJoined, Code: r.code, Token: m.token, Seat: len(r.members) - 1})
	r.broadcastRoom()
	return m, ""
}

// leave removes a lobby member or disconnects an in-game one.
func (r *Room) leave(m *member) {
	if r.phase == protocol.PhaseLobby {
		if i := r.seatOf(m); i >= 0 {
			r.members = append(r.members[:i], r.members[i+1:]...)
		}
		if len(r.members) == 0 {
			r.stop()
			return
		}
	} else {
		m.out = nil
	}
	r.broadcastRoom()
}

func (r *Room) start(m *member) string {
	switch {
	case r.seatOf(m) != 0:
		return protocol.ErrNotHost
	case r.phase != protocol.PhaseLobby:
		return protocol.ErrGameStarted
	case len(r.members) < game.MinPlayers:
		return protocol.ErrNotEnoughPlayers
	}
	g, err := game.New(game.DefaultConfig(len(r.members)), int64(mrand.Uint64()))
	if err != nil {
		r.mgr.log.Error("start game", "err", err)
		return protocol.ErrServerBusy
	}
	r.game, r.phase = g, protocol.PhasePlaying
	r.broadcastRoom()
	r.broadcastGame()
	return ""
}

func (r *Room) broadcastRoom() {
	players := make([]protocol.RoomPlayer, len(r.members))
	for i, m := range r.members {
		players[i] = protocol.RoomPlayer{Seat: i, Name: m.name, Connected: m.out != nil}
	}
	for i, m := range r.members {
		if m.out != nil {
			m.out.Send(protocol.RoomState{Type: protocol.TypeRoomState, Room: protocol.Room{
				Code: r.code, Phase: r.phase, You: i, Host: 0,
				MinPlayers: game.MinPlayers, MaxPlayers: game.MaxPlayers, Players: players,
			}})
		}
	}
}

func (r *Room) broadcastGame() {
	for i, m := range r.members {
		if m.out != nil {
			m.out.Send(protocol.GameState{Type: protocol.TypeGameState, View: r.game.ViewFor(i)})
		}
	}
}
