package protocol_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/claystation/skipbo/internal/games/rummikub"
	"github.com/claystation/skipbo/internal/games/rummikub/rummikubtest"
	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

// The fixtures are real server output handed to the frontend and to Claude
// Design. Run `go test ./internal/protocol -update` after changing the wire
// format; the diff shows exactly what the frontend has to follow.
var update = flag.Bool("update", false, "rewrite the JSON fixtures in web/src/protocol/fixtures")

const fixtureDir = "../../web/src/protocol/fixtures"

func intp(i int) *int { return &i }

// advance plays turns with a simple greedy strategy so fixtures show mid-game data.
func advance(t *testing.T, g *skipbo.Game, turns int) {
	t.Helper()
	for range turns {
		for played := true; played && g.Winner == skipbo.NoWinner; {
			played = false
			p := g.Players[g.Current]
			sources := []skipbo.Source{{Kind: skipbo.FromStock}}
			for i := range p.Discard {
				sources = append(sources, skipbo.Source{Kind: skipbo.FromDiscard, Index: i})
			}
			for i := range p.Hand {
				sources = append(sources, skipbo.Source{Kind: skipbo.FromHand, Index: i})
			}
			for _, s := range sources {
				for b := range g.Build {
					if g.Play(g.Current, s, b) == nil {
						played = true
						break
					}
				}
				if played {
					break
				}
			}
		}
		if g.Winner != skipbo.NoWinner {
			return
		}
		var err error
		if len(g.Players[g.Current].Hand) == 0 { // draw and recycle piles ran dry
			err = g.Pass(g.Current)
		} else {
			err = g.Discard(g.Current, 0, g.Current%g.Config.DiscardPiles)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func midGame(t *testing.T, players int) protocol.GameState {
	g, err := skipbo.New(skipbo.DefaultConfig(players), int64(players))
	if err != nil {
		t.Fatal(err)
	}
	advance(t, g, 3*players)
	return protocol.GameState{Type: protocol.TypeGameState, View: g.ViewFor(0)}
}

// finished plays a seeded game to the end, so the recap carries real stats and awards.
func finished(t *testing.T, players int) *skipbo.Game {
	t.Helper()
	g, err := skipbo.New(skipbo.DefaultConfig(players), int64(players))
	if err != nil {
		t.Fatal(err)
	}
	for turns := 0; g.Winner == skipbo.NoWinner; turns++ {
		if turns > 5000 {
			t.Fatal("fixture game did not finish")
		}
		advance(t, g, 1)
	}
	return g
}

// seekRummikub returns the Rummikub game that match accepts first: seeds 0, 1,
// ... are played by the bot, and match is checked before every turn and after
// the last one. The first seed that has such a state gives the fixture.
func seekRummikub(t *testing.T, players int, match func(g *rummikub.Game) bool) *rummikub.Game {
	t.Helper()
	const maxSeeds, maxTurns = 500, 3000
	for seed := range int64(maxSeeds) {
		g, err := rummikub.New(rummikub.DefaultConfig(players), seed)
		if err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewSource(seed))
		for turns := 0; ; turns++ {
			if match(g) {
				return g
			}
			if g.Winner != rummikub.NoWinner || turns == maxTurns {
				break
			}
			if err := rummikubtest.Turn(g, rng); err != nil {
				t.Fatalf("seed %d: bot turn refused: %v", seed, err)
			}
		}
	}
	t.Fatalf("no seed in 0..%d gives the wanted state for %d players", maxSeeds-1, players)
	return nil
}

// midRummikub is a running game in which seat 0 has opened and is on turn, with a few sets out.
func midRummikub(t *testing.T, players int) *rummikub.Game {
	return seekRummikub(t, players, func(g *rummikub.Game) bool {
		return g.Winner == rummikub.NoWinner && g.Opened[0] && g.Current == 0 && len(g.Table) >= 2
	})
}

// hasJoker reports whether a table set contains a joker.
func hasJoker(table [][]rummikub.Tile) bool {
	for _, set := range table {
		for _, tl := range set {
			if rummikub.IsJoker(tl) {
				return true
			}
		}
	}
	return false
}

func twoPlayer(stock0 []skipbo.Card, hand0 []skipbo.Card, build0 []skipbo.Card) *skipbo.Game {
	return &skipbo.Game{
		Config: skipbo.DefaultConfig(2),
		Players: []skipbo.Player{
			{Stock: stock0, Hand: hand0, Discard: [][]skipbo.Card{nil, {7}, nil, nil}},
			{Stock: []skipbo.Card{3, 8, 2}, Hand: []skipbo.Card{1, 4, 4, 9, 0}, Discard: make([][]skipbo.Card, 4)},
		},
		Build:  [][]skipbo.Card{build0, {1, 2, 3}, nil, nil},
		Draw:   []skipbo.Card{6, 6, 10, 5, 11},
		Winner: skipbo.NoWinner,
	}
}

// rummikubFixtures returns the Rummikub screen states, all from games the bot played.
func rummikubFixtures(t *testing.T) map[string]any {
	gameState := func(g *rummikub.Game, recipient int) protocol.GameState {
		return protocol.GameState{Type: protocol.TypeGameState, View: g.ViewFor(recipient)}
	}
	dealt, err := rummikub.New(rummikub.DefaultConfig(2), 0)
	if err != nil {
		t.Fatal(err)
	}
	full := seekRummikub(t, 4, func(g *rummikub.Game) bool {
		return g.Winner == rummikub.NoWinner && len(g.Table) >= 15 && hasJoker(g.Table)
	})
	over := seekRummikub(t, 4, func(g *rummikub.Game) bool {
		return g.Winner != rummikub.NoWinner && len(g.Racks[g.Winner]) == 0
	})
	blocked := seekRummikub(t, 2, func(g *rummikub.Game) bool {
		return g.Winner != rummikub.NoWinner && len(g.Racks[g.Winner]) > 0
	})
	return map[string]any{
		"rummikub-lobby": protocol.RoomState{Type: protocol.TypeRoomState, Room: protocol.Room{
			Code: "Q8MTR", Game: protocol.GameRummikub, Phase: protocol.PhaseLobby, You: 1, Host: 0, MinPlayers: 2, MaxPlayers: 4,
			Players: []protocol.RoomPlayer{
				{Seat: 0, Name: "Ada", Connected: true},
				{Seat: 1, Name: "Bo", Connected: true},
				{Seat: 2, Name: "Cy", Connected: true},
			},
			Settings: protocol.Settings{Tiles: protocol.TilesQuick, Timer: protocol.Timer60}}},
		"rummikub-start":   gameState(dealt, 0),
		"rummikub-2p":      gameState(midRummikub(t, 2), 0),
		"rummikub-3p":      gameState(midRummikub(t, 3), 0),
		"rummikub-4p":      gameState(midRummikub(t, 4), 0),
		"rummikub-full":    gameState(full, 0),
		"rummikub-over":    gameState(over, 0),
		"rummikub-blocked": gameState(blocked, 0),
	}
}

func fixtures(t *testing.T) map[string]any {
	roster := func(n int) []protocol.RoomPlayer {
		names := []string{"Ada", "Bo", "Cy", "Di"}
		ps := make([]protocol.RoomPlayer, n)
		for i := range ps {
			ps[i] = protocol.RoomPlayer{Seat: i, Name: names[i], Connected: true}
		}
		return ps
	}

	ascending := make([]skipbo.Card, 11)
	for i := range ascending {
		ascending[i] = skipbo.Card(i + 1)
	}
	cleared := twoPlayer([]skipbo.Card{5, 9, 4}, []skipbo.Card{12, 2}, ascending)
	if err := cleared.Play(0, skipbo.Source{Kind: skipbo.FromHand, Index: 0}, 0); err != nil {
		t.Fatal(err)
	}
	won := twoPlayer([]skipbo.Card{1}, []skipbo.Card{12, 2}, nil)
	if err := won.Play(0, skipbo.Source{Kind: skipbo.FromStock}, 0); err != nil {
		t.Fatal(err)
	}

	away := roster(3)
	away[1].Connected = false
	away[2].Connected, away[2].Away = false, true

	ready := roster(3)
	ready[0].Ready = true
	ready[2].Connected = false

	all := map[string]any{
		"hello": protocol.NewHello(),
		"joined": protocol.Joined{Type: protocol.TypeJoined, Code: "K7QWM", Seat: 1,
			Token: "c0ffee00c0ffee00c0ffee00c0ffee00"},
		"lobby": protocol.RoomState{Type: protocol.TypeRoomState, Room: protocol.Room{
			Code: "K7QWM", Game: protocol.GameSkipbo, Phase: protocol.PhaseLobby, You: 1, Host: 0, MinPlayers: 2, MaxPlayers: 4,
			Players: roster(3), Settings: protocol.Settings{Stock: protocol.StockQuick, Timer: protocol.Timer30}}},
		"disconnected": protocol.RoomState{Type: protocol.TypeRoomState, Room: protocol.Room{
			Code: "K7QWM", Game: protocol.GameSkipbo, Phase: protocol.PhasePlaying, You: 0, Host: 0, MinPlayers: 2, MaxPlayers: 4,
			Players: away, Settings: protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.TimerOff}}},
		"rematch": protocol.RoomState{Type: protocol.TypeRoomState, Room: protocol.Room{
			Code: "K7QWM", Game: protocol.GameSkipbo, Phase: protocol.PhaseFinished, You: 1, Host: 0, MinPlayers: 2, MaxPlayers: 4,
			Players: ready, Settings: protocol.Settings{Stock: protocol.StockClassic, Timer: protocol.TimerOff}}},
		"game-2p": midGame(t, 2),
		"game-timed": func() protocol.GameState {
			gs := midGame(t, 2)
			ms := 24000
			gs.TurnMs = &ms
			return gs
		}(),
		"game-3p":      midGame(t, 3),
		"game-4p":      midGame(t, 4),
		"pile-cleared": protocol.GameState{Type: protocol.TypeGameState, View: cleared.ViewFor(0)},
		"game-over":    protocol.GameState{Type: protocol.TypeGameState, View: won.ViewFor(1)},
		"game-over-4p": protocol.GameState{Type: protocol.TypeGameState, View: finished(t, 4).ViewFor(0)},
		"events": []protocol.Event{
			{Type: protocol.TypeEvent, Kind: protocol.EventCardPlayed, Seat: intp(0), Pile: intp(0), Card: intp(12)},
			{Type: protocol.TypeEvent, Kind: protocol.EventPileCleared, Pile: intp(0)},
			{Type: protocol.TypeEvent, Kind: protocol.EventCardDiscarded, Seat: intp(0), Pile: intp(2), Card: intp(4)},
			{Type: protocol.TypeEvent, Kind: protocol.EventTurnChanged, Seat: intp(1)},
			{Type: protocol.TypeEvent, Kind: protocol.EventGameOver, Seat: intp(0)},
			{Type: protocol.TypeEvent, Kind: protocol.EventPlayerDisconnected, Seat: intp(2)},
			{Type: protocol.TypeEvent, Kind: protocol.EventPlayerReconnected, Seat: intp(2)},
			{Type: protocol.TypeEvent, Kind: protocol.EventPlayerAway, Seat: intp(2)},
			{Type: protocol.TypeEvent, Kind: protocol.EventPlayerLeft, Seat: intp(2)},
			{Type: protocol.TypeEvent, Kind: protocol.EventReaction, Seat: intp(1), Reaction: "clap"},
			{Type: protocol.TypeEvent, Kind: protocol.EventTurnTimeout, Seat: intp(1)},
			{Type: protocol.TypeEvent, Kind: protocol.EventTilesPlayed, Seat: intp(0), Count: intp(3)},
			{Type: protocol.TypeEvent, Kind: protocol.EventTileDrawn, Seat: intp(1)},
			{Type: protocol.TypeEvent, Kind: protocol.EventTurnPassed, Seat: intp(2)},
		},
		"error": protocol.NewError(protocol.ErrIllegalMove, "card does not continue the build pile"),
	}
	maps.Copy(all, rummikubFixtures(t))
	return all
}

func TestFixtures(t *testing.T) {
	for name, msg := range fixtures(t) {
		want, err := json.MarshalIndent(msg, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, '\n')
		path := filepath.Join(fixtureDir, name+".json")
		if *update {
			if err := os.WriteFile(path, want, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run with -update to create it)", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is stale: run `go test ./internal/protocol -update`", path)
		}
	}
}

func decodeStrict(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// Every fixture must decode strictly into the Go types, so the wire format
// and the files the frontend sees cannot drift apart.
func TestFixturesDecodeStrictly(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(fixtureDir, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures found: %v", err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var msgs []json.RawMessage
		if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
			err = json.Unmarshal(raw, &msgs)
		} else {
			msgs = []json.RawMessage{raw}
		}
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, m := range msgs {
			var head struct{ Type string }
			if err := json.Unmarshal(m, &head); err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			if head.Type == protocol.TypeGameState {
				// GameState.View is any on the protocol side, so the view is
				// checked here: strict envelope first, then the strict view of
				// the game it names.
				var wire struct {
					Type   string          `json:"type"`
					View   json.RawMessage `json:"view"`
					TurnMs *int            `json:"turnMs,omitempty"`
				}
				if err := decodeStrict(m, &wire); err != nil {
					t.Errorf("%s: %v", f, err)
				}
				var which struct {
					Game string `json:"game"`
				}
				if err := json.Unmarshal(wire.View, &which); err != nil {
					t.Errorf("%s: view: %v", f, err)
					continue
				}
				switch which.Game {
				case protocol.GameSkipbo:
					var view skipbo.View
					if err := decodeStrict(wire.View, &view); err != nil {
						t.Errorf("%s: view: %v", f, err)
					}
				case protocol.GameRummikub:
					var view rummikub.View
					if err := decodeStrict(wire.View, &view); err != nil {
						t.Errorf("%s: view: %v", f, err)
					}
				default:
					t.Errorf("%s: view of unknown game %q", f, which.Game)
				}
				continue
			}
			var dst any
			switch head.Type {
			case protocol.TypeHello:
				dst = new(protocol.Hello)
			case protocol.TypeJoined:
				dst = new(protocol.Joined)
			case protocol.TypeRoomState:
				dst = new(protocol.RoomState)
			case protocol.TypeEvent:
				dst = new(protocol.Event)
			case protocol.TypeError:
				dst = new(protocol.Error)
			default:
				t.Fatalf("%s: unknown message type %q", f, head.Type)
			}
			dec := json.NewDecoder(bytes.NewReader(m))
			dec.DisallowUnknownFields()
			if err := dec.Decode(dst); err != nil {
				t.Errorf("%s: %v", f, err)
			}
		}
	}
}

func TestParseClient(t *testing.T) {
	good := []string{
		`{"type":"create_room","name":"Ada"}`,
		`{"type":"join_room","name":"Bo","code":"K7QWM"}`,
		`{"type":"rejoin","code":"K7QWM","token":"abc"}`,
		`{"type":"start_game"}`,
		`{"type":"rematch"}`,
		`{"type":"set_settings","settings":{"stock":"quick","timer":"30s"}}`,
		`{"type":"set_settings","settings":{"tiles":"quick","timer":"120s"}}`,
		`{"type":"set_settings","settings":{"tiles":"any game value"}}`, // presets are checked by the game
		`{"type":"set_settings","settings":{"timer":"60s"}}`,
		`{"type":"set_settings","settings":{"stock":"classic","timer":"off"}}`,
		`{"type":"resume"}`,
		`{"type":"set_settings","settings":{"stock":"any game value"}}`, // presets are checked by the game
		`{"type":"set_settings","settings":{"timer":"1h"}}`,             // ditto
		`{"type":"set_settings","settings":{"stock":"quick"}}`,          // timer omitted: unchanged
		`{"type":"set_settings","settings":{"timer":"30s"}}`,            // stock omitted: unchanged
		`{"type":"react","reaction":"clap"}`,
		`{"type":"react","reaction":"hurry_up"}`,
		`{"type":"leave"}`,
		`{"type":"move","move":{"kind":"play","from":{"kind":"hand","index":2},"to":1}}`,
		`{"type":"move","move":{"kind":"discard","handIndex":0,"pile":1}}`,
		`{"type":"move","move":{"kind":"pass"}}`,
		`{"type":"move","move":{}}`, // the game decides what an object means
	}
	for _, s := range good {
		if _, err := protocol.ParseClient([]byte(s)); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
	bad := []string{
		``, `{`, `[]`, `null`, `"play"`, `{"type":"nope"}`, `{}`,
		`{"type":"start_game"} {"type":"leave"}`,
		`{"type":"start_game","extra":1}`,
		`{"type":"create_room"}`,
		`{"type":"join_room","name":"Bo"}`,
		`{"type":"rejoin","code":"K7QWM"}`,
		`{"type":"play","from":{"kind":"hand","index":2},"to":1}`, // removed: the message type is unknown
		`{"type":"discard","handIndex":0,"pile":0}`,
		`{"type":"pass"}`,
		`{"type":"create_room","name":"` + strings.Repeat("x", 300) + `"}`,
		`{"type":"react"}`,
		`{"type":"set_settings"}`,
		`{"type":"set_settings","settings":{"stock":"` + strings.Repeat("x", 300) + `"}}`,
		`{"type":"set_settings","settings":{"timer":"` + strings.Repeat("x", 300) + `"}}`,
		`{"type":"set_settings","settings":{"tiles":"` + strings.Repeat("x", 300) + `"}}`,
		`{"type":"set_settings","settings":{"stock":"quick","extra":1}}`,
		`{"type":"react","reaction":"hello world"}`,
		`{"type":"react","reaction":"CLAP"}`,
		`{"type":"react","reaction":""}`,
		`{"type":"move"}`,
		`{"type":"move","move":null}`,
		`{"type":"move","move":"pass"}`,
		`{"type":"move","move":[]}`,
		`{"type":"move","move":5}`,
		`{"type":"move","move":true}`,
		`{"type":"move","move":{"kind":"pass"}} {"type":"leave"}`,
		`{"type":"move","move":{"kind":"pass"},"to":1}`,
	}
	for _, s := range bad {
		if _, err := protocol.ParseClient([]byte(s)); err == nil {
			t.Errorf("%q: want error", s)
		}
	}
}

// Every Rummikub game fixture shows the recipient's rack and nobody else's, and
// no tile id appears twice over the table and that rack.
func TestRummikubFixturesShowOnlyTheRecipientsRack(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(fixtureDir, "rummikub-*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no Rummikub fixtures found: %v", err)
	}
	states := 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var msg struct {
			Type string        `json:"type"`
			View rummikub.View `json:"view"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if msg.Type != protocol.TypeGameState {
			continue
		}
		states++
		v := msg.View
		seen := map[rummikub.Tile]bool{}
		for _, set := range v.Table {
			for _, tl := range set {
				if seen[tl] {
					t.Errorf("%s: tile %d twice on the table", f, tl)
				}
				seen[tl] = true
			}
		}
		for seat, p := range v.Players {
			switch {
			case seat == v.You:
				if p.Rack == nil || len(p.Rack) != p.RackCount {
					t.Errorf("%s: recipient's rack is %v, want %d tiles", f, p.Rack, p.RackCount)
				}
				for _, tl := range p.Rack {
					if seen[tl] {
						t.Errorf("%s: tile %d both on the table and in the rack", f, tl)
					}
					seen[tl] = true
				}
			case p.Rack != nil:
				t.Errorf("%s: seat %d's rack is visible to seat %d", f, seat, v.You)
			}
		}
	}
	if states == 0 {
		t.Fatal("no Rummikub game_state fixtures")
	}
}
