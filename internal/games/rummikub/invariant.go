package rummikub

import "fmt"

// Validate checks the tile-conservation invariant: every tile id occurs exactly
// once over the racks, the table and the pool, and the per-seat slices and
// Current agree with the config. Every set on the table must also be valid.
func (g *Game) Validate() error {
	seats := g.Config.Players
	if len(g.Racks) != seats || len(g.Opened) != seats {
		return fmt.Errorf("racks %d and opened %d, want one per seat (%d)", len(g.Racks), len(g.Opened), seats)
	}
	if g.Current < 0 || g.Current >= seats {
		return fmt.Errorf("current seat %d out of range", g.Current)
	}

	var seen [TileCount]int
	count := func(tiles []Tile) error {
		for _, t := range tiles {
			if !Valid(t) {
				return fmt.Errorf("invalid tile %d", t)
			}
			seen[t]++
		}
		return nil
	}
	for _, rack := range g.Racks {
		if err := count(rack); err != nil {
			return err
		}
	}
	for _, set := range g.Table {
		if err := count(set); err != nil {
			return err
		}
	}
	if err := count(g.Pool); err != nil {
		return err
	}
	for t, n := range seen {
		if n != 1 {
			return fmt.Errorf("tile %d occurs %d times, want 1", t, n)
		}
	}
	for i, set := range g.Table {
		if kind, _ := Evaluate(set); kind == Invalid {
			return fmt.Errorf("table set %d is not a valid set", i)
		}
	}
	return nil
}
