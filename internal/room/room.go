// Package room holds the in-memory room registry and the per-room actor that
// owns a lobby and its game. All room state is touched only by the room's own
// goroutine; connections talk to it through Session.
package room

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	mrand "math/rand/v2"
	"slices"
	"strings"
	"sync"
	"unicode"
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

// newCode's byte%len(alphabet) mapping is only unbiased if the alphabet length
// divides 256; this fails to compile (array length 0 vs. non-zero) otherwise.
var _ [256 % len(codeAlphabet)]struct{} = [0]struct{}{}

func newCode() string {
	b := make([]byte, CodeLength)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	for i := range b {
		b[i] = codeAlphabet[b[i]%byte(len(codeAlphabet))] // 32 symbols divide 256, so no modulo bias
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

// cleanName trims a nickname and reports whether it is acceptable: 1 to
// MaxNameRunes characters, none of them control characters.
func cleanName(s string) (string, bool) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	if n == 0 || n > MaxNameRunes || strings.ContainsFunc(s, unicode.IsControl) {
		return s, false
	}
	return s, true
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

	members []*member // index is the seat; see hostSeat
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

func (r *Room) seatOf(m *member) int { return slices.Index(r.members, m) }

// hostSeat is the host's seat: whoever sits first (the creator, or the next
// player when the host leaves the lobby).
const hostSeat = 0

func (r *Room) isHost(m *member) bool { return r.seatOf(m) == hostSeat }

// reject builds a protocol error for a refused request.
func reject(code, msg string) *protocol.Error {
	e := protocol.NewError(code, msg)
	return &e
}

func (r *Room) join(name string, out Sender) (*member, *protocol.Error) {
	switch {
	case r.phase != protocol.PhaseLobby:
		return nil, reject(protocol.ErrGameStarted, "the game has already started")
	case len(r.members) >= game.MaxPlayers:
		return nil, reject(protocol.ErrRoomFull, "the room is full")
	}
	m := &member{name: name, token: newToken(), out: out}
	r.members = append(r.members, m)
	out.Send(protocol.Joined{Type: protocol.TypeJoined, Code: r.code, Token: m.token, Seat: len(r.members) - 1})
	r.broadcastRoom()
	return m, nil
}

// leave removes a lobby member or disconnects an in-game one.
func (r *Room) leave(m *member) {
	if r.phase == protocol.PhaseLobby {
		if i := r.seatOf(m); i >= 0 {
			r.members = slices.Delete(r.members, i, i+1)
		}
		if len(r.members) == 0 {
			r.stop()
			return
		}
	} else {
		m.out = nil
		if r.phase == protocol.PhaseFinished && !slices.ContainsFunc(r.members, func(o *member) bool { return o.out != nil }) {
			r.stop() // nobody can rejoin a finished game, so don't keep the room around
			return
		}
	}
	r.broadcastRoom()
}

func (r *Room) start(m *member) *protocol.Error {
	switch {
	case !r.isHost(m):
		return reject(protocol.ErrNotHost, "only the host can start the game")
	case r.phase != protocol.PhaseLobby:
		return reject(protocol.ErrGameStarted, "the game has already started")
	case len(r.members) < game.MinPlayers:
		return reject(protocol.ErrNotEnoughPlayers, "at least 2 players are needed")
	}
	g, err := game.New(game.DefaultConfig(len(r.members)), int64(mrand.Uint64()))
	if err != nil {
		r.mgr.log.Error("start game", "err", err)
		return reject(protocol.ErrServerBusy, "could not start the game")
	}
	r.game, r.phase = g, protocol.PhasePlaying
	r.broadcastRoom()
	r.broadcastGame()
	return nil
}

func (r *Room) broadcastRoom() {
	players := make([]protocol.RoomPlayer, len(r.members))
	for i, m := range r.members {
		players[i] = protocol.RoomPlayer{Seat: i, Name: m.name, Connected: m.out != nil}
	}
	for i, m := range r.members {
		if m.out != nil {
			m.out.Send(protocol.RoomState{Type: protocol.TypeRoomState, Room: protocol.Room{
				Code: r.code, Phase: r.phase, You: i, Host: hostSeat,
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
