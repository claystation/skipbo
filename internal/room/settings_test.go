package room

import (
	"testing"

	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

func setStock(p player, stock string) {
	p.s.Handle(protocol.ClientMessage{Type: protocol.SetSettings, Settings: &protocol.Settings{Stock: stock, Timer: protocol.TimerOff}})
}

func stockOf(t *testing.T, p player) int {
	t.Helper()
	gs, ok := last[protocol.GameState](p.conn)
	if !ok {
		t.Fatal("no game_state received")
	}
	return viewOf(gs).Players[viewOf(gs).You].StockCount
}

func TestRoomsStartWithTheClassicRules(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	if got := roomOf(t, ps[1]).Settings.Stock; got != protocol.StockClassic {
		t.Errorf("default stock = %q", got)
	}
	ps[0].do(protocol.StartGame, "", "")
	if got := stockOf(t, ps[0]); got != 30 {
		t.Errorf("classic stock = %d, want 30", got)
	}
}

func TestHostChoosesQuickAndEveryoneSeesIt(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	setStock(ps[0], protocol.StockQuick)
	for i, p := range ps {
		if got := roomOf(t, p).Settings.Stock; got != protocol.StockQuick {
			t.Errorf("player %d sees %q", i, got)
		}
	}
	ps[0].do(protocol.StartGame, "", "")
	if got := stockOf(t, ps[1]); got != 15 {
		t.Errorf("quick stock = %d, want %d", got, 15)
	}
}

func TestOnlyTheHostCanChangeTheRulesAndOnlyInTheLobby(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	setStock(ps[1], protocol.StockQuick)
	if got := lastError(ps[1].conn); got != protocol.ErrNotHost {
		t.Errorf("guest: %q, want not_host", got)
	}
	if got := roomOf(t, ps[0]).Settings.Stock; got != protocol.StockClassic {
		t.Errorf("a refused change was applied: %q", got)
	}
	setStock(ps[0], "huge")
	if got := lastError(ps[0].conn); got != protocol.ErrBadRequest {
		t.Errorf("unknown preset: %q, want bad_request", got)
	}
	ps[0].do(protocol.StartGame, "", "")
	setStock(ps[0], protocol.StockQuick)
	if got := lastError(ps[0].conn); got != protocol.ErrGameStarted {
		t.Errorf("mid-game: %q, want game_started", got)
	}
	nobody := connect(m)
	setStock(nobody, protocol.StockQuick)
	if got := lastError(nobody.conn); got != protocol.ErrNotInRoom {
		t.Errorf("no room: %q", got)
	}
}

func TestStockSizeFlagBeatsTheHostsChoice(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Testing.SkipboStock = 3 // the e2e testing flag
	m := newManagerWith(t, cfg)
	_, ps := newLobby(t, m, "Ada", "Bo")
	setStock(ps[0], protocol.StockQuick)
	ps[0].do(protocol.StartGame, "", "")
	if got := stockOf(t, ps[0]); got != 3 {
		t.Errorf("stock = %d, want the flag's 3", got)
	}
}

func TestRematchKeepsTheRules(t *testing.T) {
	m := newManager(t)
	code, ps := newLobby(t, m, "Ada", "Bo")
	setStock(ps[0], protocol.StockQuick)
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() {
		r.game = skipbo.Wrap(riggedGame([]skipbo.Card{1}, []skipbo.Card{12, 2}, nil))
		r.starter = r.members[0]
		r.broadcastGame()
	})
	ps[0].s.Handle(playMsg("stock", 0, 0)) // Ada wins
	ps[0].do(protocol.Rematch, "", "")
	ps[1].do(protocol.Rematch, "", "")

	if rs := roomOf(t, ps[1]); rs.Phase != protocol.PhasePlaying || rs.Settings.Stock != protocol.StockQuick {
		t.Errorf("rematch room = %+v", rs)
	}
	if got := stockOf(t, ps[1]); got != 15 {
		t.Errorf("rematch stock = %d, want %d", got, 15)
	}
}

func TestSkipboRefusesTheRummikubOnlySettings(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	refused := []protocol.Settings{
		{Tiles: protocol.TilesQuick},
		{Timer: protocol.Timer60},
		{Timer: protocol.Timer120},
	}
	for _, patch := range refused {
		ps[0].s.Handle(protocol.ClientMessage{Type: protocol.SetSettings, Settings: &patch})
		if got := lastError(ps[0].conn); got != protocol.ErrBadRequest {
			t.Errorf("settings %+v: %q, want bad_request", patch, got)
		}
	}
	if got := roomOf(t, ps[1]).Settings; got != (protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.TimerOff}) {
		t.Errorf("a refused change was applied: %+v", got)
	}
}
