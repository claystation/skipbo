package rummikub

import (
	"reflect"
	"testing"
)

func TestNewDealsRacksAndPool(t *testing.T) {
	for players := MinPlayers; players <= MaxPlayers; players++ {
		cfg := DefaultConfig(players)
		g, err := New(cfg, 7)
		if err != nil {
			t.Fatalf("New(%d players): %v", players, err)
		}
		if len(g.Racks) != players || len(g.Opened) != players {
			t.Fatalf("%d players: %d racks, %d opened flags", players, len(g.Racks), len(g.Opened))
		}
		for seat, rack := range g.Racks {
			if len(rack) != cfg.RackSize {
				t.Errorf("seat %d has %d tiles, want %d", seat, len(rack), cfg.RackSize)
			}
			if g.Opened[seat] {
				t.Errorf("seat %d opened before playing", seat)
			}
		}
		if want := TileCount - players*cfg.RackSize; len(g.Pool) != want {
			t.Errorf("%d players: pool %d, want %d", players, len(g.Pool), want)
		}
		if len(g.Table) != 0 {
			t.Errorf("table has %d sets before the first move", len(g.Table))
		}
		if g.Winner != NoWinner {
			t.Errorf("winner %d before the game started", g.Winner)
		}
		if g.First < 0 || g.First >= players {
			t.Errorf("First %d out of range", g.First)
		}
		if g.Current != g.First {
			t.Errorf("Current %d, want First %d", g.Current, g.First)
		}
		if err := g.Validate(); err != nil {
			t.Errorf("new game invalid: %v", err)
		}
	}
}

func TestNewIsDeterministic(t *testing.T) {
	cfg := DefaultConfig(3)
	a, err := New(cfg, 42)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(cfg, 42)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("same config and seed gave different games")
	}
	c, err := New(cfg, 43)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(a, c) {
		t.Error("different seeds gave the same game")
	}
}

func TestConfigValidate(t *testing.T) {
	if err := DefaultConfig(4).Validate(); err != nil {
		t.Errorf("default config for 4 players refused: %v", err)
	}
	tests := map[string]Config{
		"one player":        {Players: 1, RackSize: 14, InitialMeld: 30},
		"five players":      {Players: 5, RackSize: 14, InitialMeld: 30},
		"zero rack":         {Players: 2, RackSize: 0, InitialMeld: 30},
		"negative meld":     {Players: 2, RackSize: 14, InitialMeld: -1},
		"empty pool":        {Players: 2, RackSize: 53, InitialMeld: 30},
		"deal exceeds deck": {Players: 4, RackSize: 27, InitialMeld: 30},
	}
	for name, cfg := range tests {
		if err := cfg.Validate(); err == nil {
			t.Errorf("%s: Validate accepted %+v", name, cfg)
		}
		if _, err := New(cfg, 1); err == nil {
			t.Errorf("%s: New accepted %+v", name, cfg)
		}
	}
	// Exactly one tile left in the pool is allowed.
	if err := (Config{Players: 3, RackSize: 35, InitialMeld: 0}).Validate(); err != nil {
		t.Errorf("pool of 1 refused: %v", err)
	}
}
