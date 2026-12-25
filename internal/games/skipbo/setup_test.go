package skipbo

import (
	"reflect"
	"slices"
	"testing"
)

func TestNewDeck(t *testing.T) {
	deck := NewDeck()
	if len(deck) != DeckSize || DeckSize != 162 {
		t.Fatalf("deck size = %d, want 162", len(deck))
	}
	counts := map[Card]int{}
	for _, c := range deck {
		counts[c]++
	}
	for v := Card(1); v <= MaxValue; v++ {
		if counts[v] != 12 {
			t.Errorf("card %d: %d copies, want 12", v, counts[v])
		}
	}
	if counts[Wild] != 18 {
		t.Errorf("wild: %d copies, want 18", counts[Wild])
	}
}

func TestSetup(t *testing.T) {
	for players := MinPlayers; players <= MaxPlayers; players++ {
		cfg := DefaultConfig(players)
		g, err := New(cfg, 1)
		if err != nil {
			t.Fatalf("%d players: %v", players, err)
		}
		if len(g.Players) != players || len(g.Build) != cfg.BuildPiles {
			t.Fatalf("%d players: got %d players, %d build piles", players, len(g.Players), len(g.Build))
		}
		for i, p := range g.Players {
			if len(p.Stock) != cfg.StockSize || len(p.Hand) != cfg.HandSize || len(p.Discard) != cfg.DiscardPiles {
				t.Errorf("player %d: stock=%d hand=%d discard piles=%d", i, len(p.Stock), len(p.Hand), len(p.Discard))
			}
		}
		if want := DeckSize - players*(cfg.StockSize+cfg.HandSize); len(g.Draw) != want {
			t.Errorf("%d players: draw pile = %d, want %d", players, len(g.Draw), want)
		}
		if g.Current < 0 || g.Current >= players {
			t.Errorf("starting player %d out of range", g.Current)
		}
		if err := g.Validate(); err != nil {
			t.Errorf("%d players: %v", players, err)
		}
	}
}

func TestSeedIsDeterministic(t *testing.T) {
	deal := func(seed int64) *Game {
		g, err := New(DefaultConfig(3), seed)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	a, b, c := deal(42), deal(42), deal(43)
	if !reflect.DeepEqual(a.Players, b.Players) || !slices.Equal(a.Draw, b.Draw) || a.Current != b.Current {
		t.Error("same seed produced different games")
	}
	if reflect.DeepEqual(a.Players, c.Players) {
		t.Error("different seeds produced identical games")
	}
}

func TestConfigValidation(t *testing.T) {
	noStock, hugeStock := DefaultConfig(2), DefaultConfig(4)
	noStock.StockSize, hugeStock.StockSize = 0, 40
	// 2 players x (76+5) == DeckSize leaves no draw pile at all.
	exactDeck := DefaultConfig(2)
	exactDeck.StockSize = 76
	bad := []Config{DefaultConfig(1), DefaultConfig(5), noStock, hugeStock, exactDeck}
	for _, cfg := range bad {
		if _, err := New(cfg, 1); err == nil {
			t.Errorf("New(%+v) succeeded, want error", cfg)
		}
	}
	// Variants stay possible.
	cfg := DefaultConfig(2)
	cfg.StockSize = 20
	if _, err := New(cfg, 1); err != nil {
		t.Errorf("custom stock size: %v", err)
	}
}
