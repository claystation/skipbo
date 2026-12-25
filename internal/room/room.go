// Package room holds the in-memory room registry and the per-room actor that
// owns a lobby and its game. All room state is touched only by the room's own
// goroutine; connections talk to it through Session.
package room

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	mrand "math/rand/v2"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/claystation/skipbo/internal/games"
	"github.com/claystation/skipbo/internal/games/catalog"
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
// Close ends the connection; it is used when a seat is taken over by a newer one.
type Sender interface {
	Send(msg any)
	Close()
}

// Config tunes room lifetimes.
type Config struct {
	// GraceTimeout is how long a disconnected player keeps their seat before
	// they are removed from a lobby, or marked away in a game (when the server
	// plays their turns until they return).
	GraceTimeout time.Duration
	// IdleTimeout is how long a room with nobody present is kept before it is
	// deleted: no connected player, or during a game none the server is not
	// playing for (see Room.occupied). A finished room with nobody connected is
	// deleted at once.
	IdleTimeout time.Duration
	// MaxRooms caps open rooms (0 = unlimited); creating more fails with too_many_rooms.
	MaxRooms int
	// Seed makes every game's shuffle deterministic when non-zero (for end-to-end
	// tests). Zero means a fresh random seed per game.
	Seed int64
	// Testing holds per-game overrides that win over the host's settings (tests
	// use a short game). The room's settings still report the host's choice: the
	// mismatch is deliberate and only exists on test servers.
	Testing games.Testing
	// TurnTimeout overrides the length of a turn in rooms with the turn timer on
	// (zero means the game's own turn length). Tests shorten it.
	TurnTimeout time.Duration
}

// DefaultConfig returns production defaults.
func DefaultConfig() Config {
	return Config{GraceTimeout: time.Minute, IdleTimeout: 10 * time.Minute, MaxRooms: 1000}
}

// Manager is the registry of rooms.
type Manager struct {
	log *slog.Logger
	cfg Config

	mu     sync.Mutex
	rooms  map[string]*Room
	closed bool

	now func() time.Time // replaced in tests

	// order and counts are fixed by NewManager (catalog order); only the
	// counters inside them change.
	order  []string
	counts map[string]*gameCounts
}

// gameCounts are one game's counters. Rooms hold a pointer to their own, so
// the counting never looks a game up by id.
type gameCounts struct {
	started, finished atomic.Int64
	active            atomic.Int64 // dealt and not yet finished or abandoned
}

// Stats is a point-in-time summary for metrics.
type Stats struct {
	Rooms         int         // open rooms
	GamesStarted  int64       // since the process started, all games
	GamesFinished int64       // games that ended with a winner, all games
	GamesActive   int         // games in progress right now, all games
	Games         []GameStats // one per known game, in catalog order
}

// GameStats is the counters of one game.
type GameStats struct {
	ID       string
	Started  int64
	Finished int64
	Active   int
}

// Stats reports how many rooms are open and how many games have run, in total
// and per game.
func (m *Manager) Stats() Stats {
	m.mu.Lock()
	n := len(m.rooms)
	m.mu.Unlock()
	st := Stats{Rooms: n, Games: make([]GameStats, 0, len(m.order))}
	for _, id := range m.order {
		c := m.counts[id]
		g := GameStats{ID: id, Started: c.started.Load(), Finished: c.finished.Load(), Active: int(c.active.Load())}
		st.Games = append(st.Games, g)
		st.GamesStarted += g.Started
		st.GamesFinished += g.Finished
		st.GamesActive += g.Active
	}
	return st
}

// NewManager returns an empty registry that knows every game in the catalog.
func NewManager(log *slog.Logger, cfg Config) *Manager {
	m := &Manager{log: log, cfg: cfg, rooms: map[string]*Room{}, now: time.Now, counts: map[string]*gameCounts{}}
	for _, d := range catalog.All() {
		m.order = append(m.order, d.ID())
		m.counts[d.ID()] = &gameCounts{}
	}
	return m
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
		r.stop("shutdown")
	}
}

// create registers a new room under a fresh code and starts its goroutine.
// An empty gameID means Skip-Bo, so clients that predate the game choice still
// get the game they expect. An unknown id is refused before any room exists.
func (m *Manager) create(gameID string) (*Room, *protocol.Error) {
	if gameID == "" {
		gameID = protocol.GameSkipbo
	}
	def, ok := catalog.Get(gameID)
	if !ok {
		return nil, reject(protocol.ErrBadRequest, "unknown game")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case m.closed:
		return nil, reject(protocol.ErrServerBusy, "server is shutting down")
	case m.cfg.MaxRooms > 0 && len(m.rooms) >= m.cfg.MaxRooms:
		return nil, reject(protocol.ErrTooManyRooms, "the server has too many rooms, try again later")
	}
	for {
		code := newCode()
		if _, taken := m.rooms[code]; taken {
			continue
		}
		r := newRoom(m, code, def)
		m.rooms[code] = r
		go r.run()
		// Logged under the lock so "room created" always precedes any "room closed"
		// (Close collects rooms under the same lock).
		r.log.Info("room created", "game", def.ID())
		return r, nil
	}
}

// find returns the room with the given user-typed code, ignoring case and padding.
func (m *Manager) find(code string) *Room {
	code = strings.ToUpper(strings.TrimSpace(code))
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

// cleanName normalises a nickname: control and invisible formatting characters
// are dropped, whitespace runs become one space, and the result must be 1 to
// MaxNameRunes characters of valid UTF-8.
func cleanName(s string) (string, bool) {
	if !utf8.ValidString(s) {
		return "", false
	}
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Co, unicode.Cs):
			return -1 // also removes zero-width and bidi-override tricks
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	n := utf8.RuneCountInString(s)
	if n == 0 || n > MaxNameRunes {
		return s, false
	}
	return s, true
}

// member is one seat. out is nil while the player is disconnected.
type member struct {
	name  string
	token string
	out   Sender
	away  bool // gone for good or past the grace period: the server plays this seat's turns
	left  bool // left the game on purpose: the token no longer works
	gen   int  // bumped on every disconnect, reconnect and leave, to ignore stale grace timers
	ready bool // opted in to a rematch; cleared whenever a game is dealt
	grace *time.Timer

	timeouts int // turns in a row that ran out of time; two make the seat away

	reactTokens float64   // reaction rate limit: a token bucket, see react
	reactAt     time.Time // when reactTokens was last refilled
}

// Room is a lobby and, once started, a game. Its fields are owned by run.
type Room struct {
	mgr  *Manager
	log  *slog.Logger // tagged with the room code
	code string
	cmds chan func()
	quit chan struct{}
	once sync.Once
	// inGame is true while a dealt game is unfinished. Atomic because stop may
	// run off the room goroutine.
	inGame atomic.Bool

	def     games.Definition // which game this room plays
	counts  *gameCounts      // the counters of def, given at creation; never nil
	members []*member        // index is the seat; see hostSeat
	phase   string
	game    games.Game  // nil until the first deal
	starter *member     // who took the first turn of the current game; the next game starts clockwise from here
	idle    *time.Timer // set while nobody is present (see occupied)

	// settings are the host's rules; changed only in the lobby, kept across rematches.
	settings protocol.Settings

	// Turn timer (see timer.go).
	turnTimer    *time.Timer
	turnGen      int       // bumped on every restart, to ignore a stale timer that already fired
	turnDeadline time.Time // zero when no turn is being timed
	mover        *member   // whose move is being applied; counts as present when it restarts the clock
}

func newRoom(m *Manager, code string, def games.Definition) *Room {
	counts := m.counts[def.ID()]
	if counts == nil { // not in the catalog: count it on its own, so nothing panics
		counts = &gameCounts{}
	}
	return &Room{
		mgr: m, log: m.log.With("room", code), code: code, phase: protocol.PhaseLobby,
		def: def, counts: counts, settings: def.DefaultSettings(),
		cmds: make(chan func()), quit: make(chan struct{}),
	}
}

func (r *Room) run() {
	for {
		select {
		case fn := <-r.cmds:
			fn()
		case <-r.quit:
			r.releaseTimers()
			r.endGame() // also here: a deal queued before an off-goroutine stop may have run after stop's own call
			return
		}
	}
}

// releaseTimers stops the idle and grace timers so a stopped room is not kept
// alive by them. Runs on the room goroutine as it exits.
func (r *Room) releaseTimers() {
	r.cancelIdle()
	for _, m := range r.members {
		m.stopGrace()
	}
	r.stopTurnTimer()
}

// stop shuts the room down and removes it from the registry. reason ("empty",
// "idle", "finished" or "shutdown") is logged. Safe to call from
// any goroutine, including the room's own.
func (r *Room) stop(reason string) {
	r.once.Do(func() {
		close(r.quit)
		r.mgr.remove(r)
		r.endGame()                                 // a game still running is abandoned
		r.log.Info("room closed", "reason", reason) // not r.phase: stop may run off the room goroutine
	})
}

// endGame marks the current game as no longer in progress (finished or abandoned).
func (r *Room) endGame() {
	if r.inGame.CompareAndSwap(true, false) {
		r.counts.active.Add(-1)
	}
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

// minPlayers and maxPlayers are the player limits of the room's game.
func (r *Room) minPlayers() int { n, _ := r.def.Players(); return n }
func (r *Room) maxPlayers() int { _, n := r.def.Players(); return n }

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
	case len(r.members) >= r.maxPlayers():
		return nil, reject(protocol.ErrRoomFull, "the room is full")
	}
	if slices.ContainsFunc(r.members, func(x *member) bool { return strings.EqualFold(x.name, name) }) {
		return nil, reject(protocol.ErrInvalidName, "that nickname is already taken in this room")
	}
	m := &member{name: name, token: newToken(), out: out}
	r.members = append(r.members, m)
	r.cancelIdle()
	r.log.Info("player joined", "seat", len(r.members)-1)
	out.Send(protocol.Joined{Type: protocol.TypeJoined, Code: r.code, Token: m.token, Seat: len(r.members) - 1})
	r.broadcastRoom()
	return m, nil
}

func (r *Room) start(m *member) *protocol.Error {
	switch {
	case !r.isHost(m):
		return reject(protocol.ErrNotHost, "only the host can start the game")
	case r.phase == protocol.PhasePlaying:
		return reject(protocol.ErrGameStarted, "the game has already started")
	case r.phase == protocol.PhaseFinished:
		// The host starts the rematch early, with whoever has opted in.
		wasReady := m.ready
		m.ready = true
		if err := r.startRematch(); err != nil {
			m.ready = wasReady // refused: don't leave a ready mark nobody was told about
			return err
		}
		return nil
	case len(r.members) < r.minPlayers():
		return reject(protocol.ErrNotEnoughPlayers, fmt.Sprintf("at least %d players are needed", r.minPlayers()))
	}
	return r.deal(-1)
}

// deal starts a fresh game for the current members and tells everyone. first is
// the seat that moves first; negative leaves it to the shuffle's seed.
func (r *Room) deal(first int) *protocol.Error {
	seed := r.mgr.cfg.Seed
	if seed == 0 {
		seed = int64(mrand.Uint64())
	}
	g, err := r.def.New(games.Options{
		Players: len(r.members), Seed: seed, First: first,
		Settings: r.settings, Testing: r.mgr.cfg.Testing,
	})
	if err != nil {
		r.log.Error("start game", "err", err)
		return reject(protocol.ErrServerBusy, "could not start the game")
	}
	r.game, r.phase = g, protocol.PhasePlaying
	r.starter = r.members[g.Current()]
	for _, x := range r.members {
		x.ready, x.timeouts = false, 0
		if x.out != nil || x.grace != nil { // a seat the server played for after timeouts is theirs again in a fresh game, also while its owner reconnects
			x.away = false
		}
	}
	r.counts.started.Add(1)
	r.resetTurnTimer()
	if r.inGame.CompareAndSwap(false, true) {
		r.counts.active.Add(1)
	}
	r.log.Info("game started", "game", r.def.ID(), "players", len(r.members), "first", g.Current())
	r.broadcastRoom()
	r.broadcastGame()
	return nil
}

// holdsSeat reports whether m still has a say in a rematch: they have not
// left and are not past the grace period. A player whose connection dropped a
// moment ago still holds their seat, so a reload does not cost them the next
// game. That includes a seat the server was playing for after timeouts (away
// but connected, or inside the grace period after a disconnect).
func holdsSeat(m *member) bool { return !m.left && (!m.away || m.out != nil || m.grace != nil) }

// rematchReady reports whether a finished game's rematch can start by itself:
// at least the minimum number of players still hold a seat and all of them
// opted in. Players inside their grace period are waited for.
func (r *Room) rematchReady() bool {
	if r.phase != protocol.PhaseFinished {
		return false
	}
	present := 0
	for _, x := range r.members {
		if !holdsSeat(x) {
			continue
		}
		if !x.ready {
			return false
		}
		present++
	}
	return present >= r.minPlayers()
}

// rematch records that m wants another game. Once every connected player has
// asked, the next game starts at once; until then the room shows who is ready.
// Asking twice is harmless.
func (r *Room) rematch(m *member) *protocol.Error {
	switch {
	case r.seatOf(m) < 0:
		return reject(protocol.ErrNotInRoom, "not in this room")
	case r.phase == protocol.PhaseLobby:
		return nil // no game has been played yet
	case r.phase != protocol.PhaseFinished:
		return reject(protocol.ErrGameStarted, "the game is still running")
	}
	r.touch(m, r.seatOf(m), false) // asking for a rematch shows the player is there
	m.ready = true
	if r.rematchReady() {
		return r.startRematch()
	}
	r.broadcastRoom()
	return nil
}

// startRematch deals the next game to the players who opted in, in the same
// seat order. Everyone else is dropped: seats that left or went away, and
// players who did not opt in before the host started (they are told their seat
// is gone). The first turn goes to the next remaining seat clockwise from
// whoever started the previous game. Nothing changes if the deal fails.
func (r *Room) startRematch() *protocol.Error {
	keep := func(x *member) bool { return holdsSeat(x) && x.ready }
	next := slices.DeleteFunc(slices.Clone(r.members), func(x *member) bool { return !keep(x) })
	if len(next) < r.minPlayers() {
		return reject(protocol.ErrNotEnoughPlayers, fmt.Sprintf("at least %d players must be ready for a rematch", r.minPlayers()))
	}
	var starter *member
	from := slices.Index(r.members, r.starter)
	for i := 1; i <= len(r.members); i++ {
		if x := r.members[(from+i)%len(r.members)]; keep(x) {
			starter = x
			break
		}
	}
	dropped := slices.DeleteFunc(slices.Clone(r.members), keep) // before deal clears the ready marks
	var keptSeats, droppedSeats []int                           // seat numbers in the previous game
	for i, x := range r.members {
		if keep(x) {
			keptSeats = append(keptSeats, i)
		} else {
			droppedSeats = append(droppedSeats, i)
		}
	}
	old := r.members
	r.members = next
	if err := r.deal(slices.Index(next, starter)); err != nil {
		r.members = old
		return err
	}
	// New seat i was previous seat keptSeats[i]; seat numbers shift when someone drops out.
	r.log.Info("rematch", "previousSeats", keptSeats, "dropped", droppedSeats)
	for _, x := range dropped {
		x.stopGrace()
		if x.out != nil {
			x.out.Send(protocol.NewError(protocol.ErrBadToken, "the rematch started without you"))
		}
		x.left, x.out = true, nil // a late disconnect or leave from this connection is now a no-op
	}
	return nil
}

func (r *Room) broadcastRoom() {
	players := make([]protocol.RoomPlayer, len(r.members))
	for i, m := range r.members {
		players[i] = protocol.RoomPlayer{Seat: i, Name: m.name, Connected: m.out != nil, Away: m.away, Ready: m.ready}
	}
	for i, m := range r.members {
		if m.out != nil {
			m.out.Send(protocol.RoomState{Type: protocol.TypeRoomState, Room: protocol.Room{
				Code: r.code, Game: r.def.ID(), Phase: r.phase, You: i, Host: hostSeat, Settings: r.settings,
				MinPlayers: r.minPlayers(), MaxPlayers: r.maxPlayers(), Players: players,
			}})
		}
	}
}

func (r *Room) broadcastGame() {
	for i, m := range r.members {
		if m.out != nil {
			m.out.Send(r.gameMsg(i))
		}
	}
}
