package protocol

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/claystation/skipbo/internal/games/skipbo"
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

func midGame(t *testing.T, players int) GameState {
	g, err := skipbo.New(skipbo.DefaultConfig(players), int64(players))
	if err != nil {
		t.Fatal(err)
	}
	advance(t, g, 3*players)
	return GameState{Type: TypeGameState, View: g.ViewFor(0)}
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

func fixtures(t *testing.T) map[string]any {
	roster := func(n int) []RoomPlayer {
		names := []string{"Ada", "Bo", "Cy", "Di"}
		ps := make([]RoomPlayer, n)
		for i := range ps {
			ps[i] = RoomPlayer{Seat: i, Name: names[i], Connected: true}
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

	return map[string]any{
		"hello": NewHello(),
		"joined": Joined{Type: TypeJoined, Code: "K7QWM", Seat: 1,
			Token: "c0ffee00c0ffee00c0ffee00c0ffee00"},
		"lobby": RoomState{Type: TypeRoomState, Room: Room{
			Code: "K7QWM", Phase: PhaseLobby, You: 1, Host: 0, MinPlayers: 2, MaxPlayers: 4,
			Players: roster(3), Settings: Settings{Stock: StockQuick, Timer: Timer30}}},
		"disconnected": RoomState{Type: TypeRoomState, Room: Room{
			Code: "K7QWM", Phase: PhasePlaying, You: 0, Host: 0, MinPlayers: 2, MaxPlayers: 4,
			Players: away, Settings: Settings{Stock: StockClassic, Timer: TimerOff}}},
		"rematch": RoomState{Type: TypeRoomState, Room: Room{
			Code: "K7QWM", Phase: PhaseFinished, You: 1, Host: 0, MinPlayers: 2, MaxPlayers: 4,
			Players: ready, Settings: Settings{Stock: StockClassic, Timer: TimerOff}}},
		"game-2p": midGame(t, 2),
		"game-timed": func() GameState {
			gs := midGame(t, 2)
			ms := 24000
			gs.TurnMs = &ms
			return gs
		}(),
		"game-3p":      midGame(t, 3),
		"game-4p":      midGame(t, 4),
		"pile-cleared": GameState{Type: TypeGameState, View: cleared.ViewFor(0)},
		"game-over":    GameState{Type: TypeGameState, View: won.ViewFor(1)},
		"game-over-4p": GameState{Type: TypeGameState, View: finished(t, 4).ViewFor(0)},
		"events": []Event{
			{Type: TypeEvent, Kind: EventCardPlayed, Seat: intp(0), Pile: intp(0), Card: intp(12)},
			{Type: TypeEvent, Kind: EventPileCleared, Pile: intp(0)},
			{Type: TypeEvent, Kind: EventCardDiscarded, Seat: intp(0), Pile: intp(2), Card: intp(4)},
			{Type: TypeEvent, Kind: EventTurnChanged, Seat: intp(1)},
			{Type: TypeEvent, Kind: EventGameOver, Seat: intp(0)},
			{Type: TypeEvent, Kind: EventPlayerDisconnected, Seat: intp(2)},
			{Type: TypeEvent, Kind: EventPlayerReconnected, Seat: intp(2)},
			{Type: TypeEvent, Kind: EventPlayerAway, Seat: intp(2)},
			{Type: TypeEvent, Kind: EventPlayerLeft, Seat: intp(2)},
			{Type: TypeEvent, Kind: EventReaction, Seat: intp(1), Reaction: "clap"},
			{Type: TypeEvent, Kind: EventTurnTimeout, Seat: intp(1)},
		},
		"error": NewError(ErrIllegalMove, "card does not continue the build pile"),
	}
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
			var dst any
			switch head.Type {
			case TypeHello:
				dst = new(Hello)
			case TypeJoined:
				dst = new(Joined)
			case TypeRoomState:
				dst = new(RoomState)
			case TypeGameState:
				dst = new(GameState)
			case TypeEvent:
				dst = new(Event)
			case TypeError:
				dst = new(Error)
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
		`{"type":"play","from":{"kind":"hand","index":2},"to":1}`,
		`{"type":"play","from":{"kind":"stock"},"to":0}`,
		`{"type":"play","from":{"kind":"discard","index":3},"to":3}`,
		`{"type":"discard","handIndex":0,"pile":0}`,
		`{"type":"pass"}`,
		`{"type":"rematch"}`,
		`{"type":"set_settings","settings":{"stock":"quick","timer":"30s"}}`,
		`{"type":"set_settings","settings":{"stock":"classic","timer":"off"}}`,
		`{"type":"resume"}`,
		`{"type":"set_settings","settings":{"stock":"quick"}}`, // timer omitted: unchanged
		`{"type":"set_settings","settings":{"timer":"30s"}}`,   // stock omitted: unchanged
		`{"type":"react","reaction":"clap"}`,
		`{"type":"react","reaction":"hurry_up"}`,
		`{"type":"leave"}`,
	}
	for _, s := range good {
		if _, err := ParseClient([]byte(s)); err != nil {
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
		`{"type":"play","to":1}`,
		`{"type":"play","from":{"kind":"hand","index":0}}`,
		`{"type":"play","from":{"kind":"moon","index":0},"to":0}`,
		`{"type":"play","from":{"kind":"hand","index":-1},"to":0}`,
		`{"type":"play","from":{"kind":"hand"},"to":0}`,
		`{"type":"play","from":{"kind":"discard"},"to":0}`,
		`{"type":"play","from":{"kind":"hand","index":0},"to":-1}`,
		`{"type":"play","from":{"kind":"hand","index":99999999999},"to":0}`,
		`{"type":"play","from":{"kind":"hand","index":"0"},"to":0}`,
		`{"type":"discard","handIndex":0}`,
		`{"type":"discard","handIndex":5000,"pile":0}`,
		`{"type":"play","from":{"kind":"hand","index":1e999},"to":0}`,
		`{"type":"play","from":{"kind":"hand","index":1.5},"to":0}`,
		`{"type":"play","from":null,"to":null}`,
		`{"type":"create_room","name":"` + strings.Repeat("x", 300) + `"}`,
		`{"type":"discard","handIndex":"0","pile":"0"}`,
		`{"type":"react"}`,
		`{"type":"set_settings"}`,
		`{"type":"set_settings","settings":{"stock":"quick","timer":"1h"}}`,
		`{"type":"set_settings","settings":{"stock":"huge"}}`,
		`{"type":"set_settings","settings":{"stock":"quick","extra":1}}`,
		`{"type":"react","reaction":"hello world"}`,
		`{"type":"react","reaction":"CLAP"}`,
		`{"type":"react","reaction":""}`,
	}
	for _, s := range bad {
		if _, err := ParseClient([]byte(s)); err == nil {
			t.Errorf("%q: want error", s)
		}
	}
}

func TestGameSource(t *testing.T) {
	cases := []struct {
		in   SourceRef
		want skipbo.Source
	}{
		{SourceRef{Kind: "hand", Index: intp(3)}, skipbo.Source{Kind: skipbo.FromHand, Index: 3}},
		{SourceRef{Kind: "stock"}, skipbo.Source{Kind: skipbo.FromStock}},
		{SourceRef{Kind: "stock", Index: intp(9)}, skipbo.Source{Kind: skipbo.FromStock}},
		{SourceRef{Kind: "discard", Index: intp(2)}, skipbo.Source{Kind: skipbo.FromDiscard, Index: 2}},
	}
	for _, c := range cases {
		if got := c.in.GameSource(); got != c.want {
			t.Errorf("%+v: got %v, want %v", c.in, got, c.want)
		}
	}
}
