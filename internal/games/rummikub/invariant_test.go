package rummikub

import (
	"slices"
	"strings"
	"testing"
)

func newTestGame(t *testing.T) *Game {
	t.Helper()
	g, err := New(DefaultConfig(2), 1)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestValidateAcceptsDeal(t *testing.T) {
	if err := newTestGame(t).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateCatchesDuplicate(t *testing.T) {
	g := newTestGame(t)
	g.Pool[0] = g.Racks[0][0]
	if err := g.Validate(); err == nil {
		t.Error("duplicate tile not caught")
	}
}

func TestValidateCatchesMissingTile(t *testing.T) {
	g := newTestGame(t)
	g.Pool = g.Pool[:len(g.Pool)-1]
	if err := g.Validate(); err == nil {
		t.Error("missing tile not caught")
	}
}

func TestValidateCatchesBadShape(t *testing.T) {
	g := newTestGame(t)
	g.Opened = g.Opened[:1]
	if err := g.Validate(); err == nil {
		t.Error("missing opened flag not caught")
	}

	g = newTestGame(t)
	g.Current = 2
	if err := g.Validate(); err == nil {
		t.Error("out-of-range current seat not caught")
	}

	g = newTestGame(t)
	g.Pool[0] = Tile(TileCount)
	if err := g.Validate(); err == nil {
		t.Error("invalid tile id not caught")
	}
}

func TestValidateCatchesInvalidTableSet(t *testing.T) {
	g := newTestGame(t)
	set := []Tile{tile(red, 3), tile(blue, 4), tile(red, 5)}
	g.Table = [][]Tile{set}
	inSet := func(x Tile) bool { return slices.Contains(set, x) }
	g.Pool = slices.DeleteFunc(g.Pool, inSet)
	for seat := range g.Racks {
		g.Racks[seat] = slices.DeleteFunc(g.Racks[seat], inSet)
	}
	if err := g.Validate(); err == nil || !strings.Contains(err.Error(), "table set 0") {
		t.Errorf("invalid table set: Validate = %v", err)
	}
}
