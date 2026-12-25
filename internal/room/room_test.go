package room

import (
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

// fakeConn records everything sent to it.
type fakeConn struct {
	mu     sync.Mutex
	msgs   []any
	closed bool
}

func (f *fakeConn) Close() {
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
}

func (f *fakeConn) Send(msg any) {
	f.mu.Lock()
	f.msgs = append(f.msgs, msg)
	f.mu.Unlock()
}

func (f *fakeConn) all() []any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]any(nil), f.msgs...)
}

// last returns the most recent message of type T, or the zero value.
func last[T any](f *fakeConn) (v T, ok bool) {
	for _, m := range f.all() {
		if t, is := m.(T); is {
			v, ok = t, true
		}
	}
	return v, ok
}

func lastError(f *fakeConn) string {
	e, _ := last[protocol.Error](f)
	return e.Code
}

type player struct {
	conn *fakeConn
	s    *Session
}

func newManager(t *testing.T) *Manager {
	return newManagerWith(t, DefaultConfig())
}

func newManagerWith(t *testing.T, cfg Config) *Manager {
	m := NewManager(slog.New(slog.DiscardHandler), cfg)
	t.Cleanup(m.Close)
	return m
}

func connect(m *Manager) player {
	c := &fakeConn{}
	return player{c, m.Connect(c)}
}

func (p player) do(typ, name, code string) {
	p.s.Handle(protocol.ClientMessage{Type: typ, Name: name, Code: code})
}

func newLobby(t *testing.T, m *Manager, names ...string) (string, []player) {
	t.Helper()
	host := connect(m)
	host.do(protocol.CreateRoom, names[0], "")
	j, ok := last[protocol.Joined](host.conn)
	if !ok {
		t.Fatalf("host not joined: %v", host.conn.all())
	}
	ps := []player{host}
	for _, n := range names[1:] {
		p := connect(m)
		p.do(protocol.JoinRoom, n, j.Code)
		ps = append(ps, p)
	}
	return j.Code, ps
}

func roomOf(t *testing.T, p player) protocol.Room {
	t.Helper()
	rs, ok := last[protocol.RoomState](p.conn)
	if !ok {
		t.Fatalf("no room_state: %v", p.conn.all())
	}
	return rs.Room
}

func TestCreateAndJoin(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada", "Bo", "Cy")

	if len(code) != CodeLength {
		t.Errorf("code %q: want %d characters", code, CodeLength)
	}
	for i, p := range ps {
		r := roomOf(t, p)
		if r.Code != code || r.Phase != protocol.PhaseLobby || r.You != i || r.Host != 0 || len(r.Players) != 3 {
			t.Errorf("player %d room = %+v", i, r)
		}
		if j, _ := last[protocol.Joined](p.conn); j.Seat != i || j.Token == "" {
			t.Errorf("player %d joined = %+v", i, j)
		}
	}
	if ps[0].conn.all()[0].(protocol.Joined).Token == ps[1].conn.all()[0].(protocol.Joined).Token {
		t.Error("tokens must be unique per player")
	}
}

func TestJoinCodeIsCaseInsensitive(t *testing.T) {
	m := newManager(t)
	code, _ := newLobby(t, m, "Ada")
	p := connect(m)
	p.do(protocol.JoinRoom, "Bo", " "+strings.ToLower(code)+" ")
	if _, ok := last[protocol.Joined](p.conn); !ok {
		t.Fatalf("join failed: %v", p.conn.all())
	}
}

func TestJoinErrors(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada", "Bo", "Cy", "Di")

	tests := []struct {
		name, typ, nick, code, want string
	}{
		{"unknown room", protocol.JoinRoom, "Ed", "ZZZZZ", protocol.ErrRoomNotFound},
		{"room full", protocol.JoinRoom, "Ed", code, protocol.ErrRoomFull},
		{"empty name", protocol.CreateRoom, "   ", "", protocol.ErrInvalidName},
		{"long name", protocol.CreateRoom, "012345678901234567890", "", protocol.ErrInvalidName},
	}
	for _, tc := range tests {
		p := connect(m)
		p.do(tc.typ, tc.nick, tc.code)
		if got := lastError(p.conn); got != tc.want {
			t.Errorf("%s: error %q, want %q", tc.name, got, tc.want)
		}
	}

	// A connection that already has a seat cannot take another.
	ps[1].do(protocol.CreateRoom, "Bo", "")
	if got := lastError(ps[1].conn); got != protocol.ErrAlreadyInRoom {
		t.Errorf("second create: %q", got)
	}
}

func TestStartGame(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo", "Cy")

	ps[1].do(protocol.StartGame, "", "")
	if got := lastError(ps[1].conn); got != protocol.ErrNotHost {
		t.Errorf("non-host start: %q", got)
	}
	ps[0].do(protocol.StartGame, "", "")

	for i, p := range ps {
		if r := roomOf(t, p); r.Phase != protocol.PhasePlaying {
			t.Errorf("player %d phase = %q", i, r.Phase)
		}
		gs, ok := last[protocol.GameState](p.conn)
		if !ok || viewOf(gs).You != i || len(viewOf(gs).Players) != 3 {
			t.Fatalf("player %d game_state = %+v", i, gs)
		}
		for seat, pv := range viewOf(gs).Players {
			if (pv.Hand != nil) != (seat == i) {
				t.Errorf("player %d sees hand of seat %d: %v", i, seat, pv.Hand)
			}
		}
	}

	late := connect(m)
	late.do(protocol.JoinRoom, "Late", roomOf(t, ps[0]).Code)
	if got := lastError(late.conn); got != protocol.ErrGameStarted {
		t.Errorf("join after start: %q", got)
	}
	ps[0].do(protocol.StartGame, "", "")
	if got := lastError(ps[0].conn); got != protocol.ErrGameStarted {
		t.Errorf("second start: %q", got)
	}
}

func TestStartNeedsTwoPlayers(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada")
	ps[0].do(protocol.StartGame, "", "")
	if got := lastError(ps[0].conn); got != protocol.ErrNotEnoughPlayers {
		t.Errorf("got %q", got)
	}
}

func TestMessagesNeedARoom(t *testing.T) {
	p := connect(newManager(t))
	p.do(protocol.StartGame, "", "")
	if got := lastError(p.conn); got != protocol.ErrNotInRoom {
		t.Errorf("got %q", got)
	}
}

func TestLeaveInLobbyPromotesNextHost(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo", "Cy")
	ps[0].do(protocol.Leave, "", "")

	r := roomOf(t, ps[1])
	if len(r.Players) != 2 || r.Players[0].Name != "Bo" || r.You != 0 || r.Host != 0 {
		t.Errorf("after host left: %+v", r)
	}
	if r := roomOf(t, ps[2]); r.You != 1 {
		t.Errorf("seat did not compact: %+v", r)
	}
	// The new host can start.
	ps[1].do(protocol.StartGame, "", "")
	if r := roomOf(t, ps[2]); r.Phase != protocol.PhasePlaying {
		t.Errorf("phase = %q", r.Phase)
	}
}

func TestEmptyLobbyIsRemoved(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].do(protocol.Leave, "", "")
	ps[1].do(protocol.Leave, "", "")
	if m.find(code) != nil {
		t.Error("empty room still registered")
	}
	p := connect(m)
	p.do(protocol.JoinRoom, "Cy", code)
	if got := lastError(p.conn); got != protocol.ErrRoomNotFound {
		t.Errorf("join removed room: %q", got)
	}
}

func TestDisconnectInGameKeepsSeat(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].do(protocol.StartGame, "", "")
	ps[1].s.Close()

	r := roomOf(t, ps[0])
	if len(r.Players) != 2 || r.Players[1].Connected {
		t.Errorf("room = %+v", r)
	}
}

func TestManagerCloseStopsRooms(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada")
	m.Close()
	if m.find(code) != nil {
		t.Error("room still registered")
	}
	done := make(chan struct{})
	go func() { ps[0].s.Close(); close(done) }() // must not block on a stopped room
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Close blocked on stopped room")
	}
	p := connect(m)
	p.do(protocol.CreateRoom, "Bo", "")
	if got := lastError(p.conn); got != protocol.ErrServerBusy {
		t.Errorf("create after Close: %q", got)
	}
}

func TestCleanName(t *testing.T) {
	tests := []struct {
		in, want string
		ok       bool
	}{
		{"Ada", "Ada", true},
		{"  Ada   Lovelace\t", "Ada Lovelace", true},
		{"A\u200bd\u202ea", "Ada", true}, // zero-width and bidi override dropped
		{"A\x00d\x07a", "Ada", true},
		{"Zoë 🎲", "Zoë 🎲", true},
		{"", "", false},
		{" \t\n", "", false},
		{"\u200b\u200b", "", false},
		{"\xff\xfe", "", false},
		{strings.Repeat("é", MaxNameRunes), strings.Repeat("é", MaxNameRunes), true},
		{strings.Repeat("é", MaxNameRunes+1), "", false},
	}
	for _, tc := range tests {
		got, ok := cleanName(tc.in)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("cleanName(%q) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestDuplicateNicknameIsRefused(t *testing.T) {
	m := newManager(t)
	code, _ := newLobby(t, m, "Ada")
	p := connect(m)
	p.do(protocol.JoinRoom, "  aDA ", code)
	if got := lastError(p.conn); got != protocol.ErrInvalidName {
		t.Errorf("duplicate name: %q", got)
	}
}

func TestRoomLimit(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRooms = 2
	m := newManagerWith(t, cfg)
	_, ps := newLobby(t, m, "A")
	newLobby(t, m, "B")

	p := connect(m)
	p.do(protocol.CreateRoom, "C", "")
	if got := lastError(p.conn); got != protocol.ErrTooManyRooms {
		t.Fatalf("third room: %q", got)
	}
	// Joining existing rooms still works, and a freed slot can be reused.
	ps[0].do(protocol.Leave, "", "")
	p.do(protocol.CreateRoom, "C", "")
	if _, ok := last[protocol.Joined](p.conn); !ok {
		t.Errorf("room after one closed: %v", p.conn.all())
	}
}

func TestStatsAndLogsCarryNoPersonalData(t *testing.T) {
	var buf strings.Builder
	m := NewManager(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})), DefaultConfig())
	t.Cleanup(m.Close)
	code, ps := newLobby(t, m, "Ada-Secret", "Bo-Secret")
	if got := m.Stats(); got.Rooms != 1 || got.GamesStarted != 0 {
		t.Fatalf("before start: %+v", got)
	}
	ps[0].do(protocol.StartGame, "", "")
	if got := m.Stats(); got.Rooms != 1 || got.GamesStarted != 1 || got.GamesFinished != 0 {
		t.Fatalf("after start: %+v", got)
	}
	ps[1].s.Close()

	logs := buf.String()
	for _, want := range []string{`"room":"` + code + `"`, "room created", "player joined", "game started", "player disconnected"} {
		if !strings.Contains(logs, want) {
			t.Errorf("logs missing %q:\n%s", want, logs)
		}
	}
	token := ps[0].conn.all()[0].(protocol.Joined).Token
	for _, secret := range []string{"Secret", token} {
		if strings.Contains(logs, secret) {
			t.Errorf("logs leak %q:\n%s", secret, logs)
		}
	}
}

func TestSeedAndStockSizeOverrides(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Seed, cfg.Testing.SkipboStock = 99, 4
	start := func() skipbo.View {
		m := newManagerWith(t, cfg)
		_, ps := newLobby(t, m, "Ada", "Bo")
		ps[0].do(protocol.StartGame, "", "")
		gs, ok := last[protocol.GameState](ps[0].conn)
		if !ok {
			t.Fatal("no game_state")
		}
		return viewOf(gs)
	}
	a, b := start(), start()
	if a.Players[0].StockCount != 4 {
		t.Errorf("stock = %d, want 4", a.Players[0].StockCount)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed must deal the same game")
	}
}
