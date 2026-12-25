package rummikub

import "testing"

// statsOf returns the public and private counters of a seat.
func statsOf(g *Game, seat int) tally { return g.tallyAt(seat) }

// finished returns the result of a finished game, failing the test if there is none.
func finished(t *testing.T, g *Game) *Result {
	t.Helper()
	res := g.ViewFor(-1).Result
	if res == nil {
		t.Fatal("finished game has no result")
	}
	return res
}

func assertScoresSumToZero(t *testing.T, res *Result) {
	t.Helper()
	sum := 0
	for _, s := range res.Stats {
		sum += s.Score
	}
	if sum != 0 {
		t.Errorf("scores sum to %d, want 0: %+v", sum, res.Stats)
	}
}

func TestEmptiedRackScoresLosersAndJoker(t *testing.T) {
	g := buildGame(t,
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3)}, {tile(blue, 7), joker1}, {tile(black, 9)}},
		[][]Tile{redRun(4, 13)})
	accept(t, g, g.Play(0, [][]Tile{redRun(1, 13)}))

	res := finished(t, g)
	if res.Reason != ReasonEmptyRack {
		t.Errorf("reason %q, want %q", res.Reason, ReasonEmptyRack)
	}
	// Loser totals: 7 + 30 (joker) and 9. The winner takes both.
	want := []int{46, -37, -9}
	for seat, w := range want {
		if got := res.Stats[seat].Score; got != w {
			t.Errorf("seat %d score %d, want %d", seat, got, w)
		}
	}
	assertScoresSumToZero(t, res)
	if got := res.Stats[1].TilesLeft; got != 2 {
		t.Errorf("seat 1 tiles left %d, want 2", got)
	}
}

func TestBlockedScoresWinnerNotLastToPassAndJoker(t *testing.T) {
	// Seat 0 holds the lowest total (14) but seat 2 passed last.
	g := buildEmptyPoolGame(t,
		[]Tile{tile(blue, 1), tile(orange, 13)},
		[]Tile{tile(red, 1), joker1},
		[]Tile{tile(black, 13), joker2})
	for range 3 {
		accept(t, g, g.Pass(g.Current))
	}
	if g.Winner != 0 || g.Current != 2 {
		t.Fatalf("winner %d, current %d; want winner 0, current 2", g.Winner, g.Current)
	}

	res := finished(t, g)
	if res.Reason != ReasonBlocked {
		t.Errorf("reason %q, want %q", res.Reason, ReasonBlocked)
	}
	// Differences to the winner's 14: 17 (seat 1, with a joker) and 29 (seat 2, with a joker).
	want := []int{46, -17, -29}
	for seat, w := range want {
		if got := res.Stats[seat].Score; got != w {
			t.Errorf("seat %d score %d, want %d", seat, got, w)
		}
	}
	assertScoresSumToZero(t, res)
}

func TestTilesMovedExtendingSplittingAndDissolving(t *testing.T) {
	t.Run("extending counts 0", func(t *testing.T) {
		g := buildGame(t,
			[][]Tile{{tile(red, 4), tile(blue, 1)}, {tile(black, 9)}},
			[][]Tile{redRun(1, 3)})
		accept(t, g, g.Play(0, [][]Tile{redRun(1, 4)}))
		if got := statsOf(g, 0).TilesMoved; got != 0 {
			t.Errorf("TilesMoved %d, want 0", got)
		}
	})

	t.Run("taking one tile out of a set of four counts 1", func(t *testing.T) {
		g := buildGame(t,
			[][]Tile{{tile(orange, 6), tile(orange, 7), tile(blue, 1)}, {tile(black, 9)}},
			[][]Tile{{tile(red, 5), tile(blue, 5), tile(black, 5), tile(orange, 5)}, redRun(1, 3)})
		accept(t, g, g.Play(0, [][]Tile{
			{tile(red, 5), tile(blue, 5), tile(black, 5)},
			{tile(orange, 5), tile(orange, 6), tile(orange, 7)},
			redRun(1, 3),
		}))
		if got := statsOf(g, 0).TilesMoved; got != 1 {
			t.Errorf("TilesMoved %d, want 1", got)
		}
	})

	t.Run("dissolving a set of three counts 2", func(t *testing.T) {
		g := buildGame(t,
			[][]Tile{
				{tile(blue, 1), tile(black, 1), tile(blue, 2), tile(black, 2), tile(blue, 3), tile(black, 3), tile(blue, 9)},
				{tile(black, 8)},
			},
			[][]Tile{redRun(1, 3)})
		accept(t, g, g.Play(0, [][]Tile{
			{tile(red, 1), tile(blue, 1), tile(black, 1)},
			{tile(red, 2), tile(blue, 2), tile(black, 2)},
			{tile(red, 3), tile(blue, 3), tile(black, 3)},
		}))
		if got := statsOf(g, 0).TilesMoved; got != 2 {
			t.Errorf("TilesMoved %d, want 2", got)
		}
		if got := statsOf(g, 0).SetsLaid; got != 0 {
			t.Errorf("SetsLaid %d, want 0: every new set holds a table tile", got)
		}
	})
}

func TestJokerPlayedAndSetLaid(t *testing.T) {
	g := buildGame(t,
		[][]Tile{{tile(red, 1), tile(red, 2), joker1, tile(blue, 1)}, {tile(black, 9)}},
		nil)
	accept(t, g, g.Play(0, [][]Tile{{tile(red, 1), tile(red, 2), joker1}}))

	s := statsOf(g, 0)
	if s.JokersPlayed != 1 || s.TilesPlayed != 3 || s.SetsLaid != 1 || s.MostInTurn != 3 {
		t.Errorf("counters: jokers %d, tiles %d, sets %d, most %d; want 1, 3, 1, 3",
			s.JokersPlayed, s.TilesPlayed, s.SetsLaid, s.MostInTurn)
	}
}

func TestOpeningPlayCounters(t *testing.T) {
	g := buildGame(t,
		[][]Tile{{tile(red, 9), tile(red, 10), tile(red, 11), tile(red, 12), tile(red, 13), tile(blue, 1)}, {tile(black, 7)}},
		[][]Tile{{tile(blue, 5), tile(black, 5), tile(orange, 5)}})
	g.Opened[0] = false
	mustValidate(t, g)

	accept(t, g, g.Draw(0)) // own turn 1, no play
	accept(t, g, g.Draw(1))
	accept(t, g, g.Play(0, [][]Tile{{tile(blue, 5), tile(black, 5), tile(orange, 5)}, redRun(9, 13)}))

	s := statsOf(g, 0)
	if s.openingPoints != 55 {
		t.Errorf("opening points %d, want 55: the kept set must not count", s.openingPoints)
	}
	if s.openingTurn != 2 {
		t.Errorf("opening turn %d, want 2 (the second own turn)", s.openingTurn)
	}
	if s.TilesDrawn != 1 || s.TilesPlayed != 5 || s.SetsLaid != 1 || s.MostInTurn != 5 {
		t.Errorf("counters: drawn %d, played %d, sets %d, most %d", s.TilesDrawn, s.TilesPlayed, s.SetsLaid, s.MostInTurn)
	}
	if s.longestRun != 5 {
		t.Errorf("longest run %d, want 5", s.longestRun)
	}
	if s.ownTurns != 2 || s.longestStreak != 1 {
		t.Errorf("own turns %d, longest streak %d; want 2, 1", s.ownTurns, s.longestStreak)
	}
	if got := statsOf(g, 1); got.openingTurn != 0 || got.TilesDrawn != 1 {
		t.Errorf("seat 1 opening turn %d, drawn %d; want 0, 1", got.openingTurn, got.TilesDrawn)
	}
}

func TestStreakBrokenByDrawAndLongestRun(t *testing.T) {
	g := buildGame(t,
		[][]Tile{{tile(red, 1), tile(red, 2), tile(red, 3), tile(red, 4), tile(red, 5), tile(red, 6), tile(red, 7), tile(blue, 1)}, {tile(black, 9)}},
		nil)
	accept(t, g, g.Play(0, [][]Tile{redRun(1, 3)})) // streak 1
	accept(t, g, g.Draw(1))                         // seat 1's turn
	accept(t, g, g.Play(0, [][]Tile{redRun(1, 4)})) // streak 2
	accept(t, g, g.Draw(1))
	accept(t, g, g.Draw(0)) // breaks the streak
	accept(t, g, g.Draw(1))
	accept(t, g, g.Play(0, [][]Tile{redRun(1, 5)})) // streak 1
	accept(t, g, g.Draw(1))
	accept(t, g, g.Play(0, [][]Tile{redRun(1, 6)})) // streak 2
	accept(t, g, g.Draw(1))
	accept(t, g, g.Play(0, [][]Tile{redRun(1, 7)})) // streak 3

	s := statsOf(g, 0)
	if s.longestStreak != 3 {
		t.Errorf("longest streak %d, want 3", s.longestStreak)
	}
	if s.ownTurns != 6 {
		t.Errorf("own turns %d, want 6", s.ownTurns)
	}
	if s.longestRun != 7 {
		t.Errorf("longest run %d, want 7", s.longestRun)
	}
	if s.TilesPlayed != 7 || s.MostInTurn != 3 || s.TilesDrawn != 1 {
		t.Errorf("played %d, most in turn %d, drawn %d; want 7, 3, 1", s.TilesPlayed, s.MostInTurn, s.TilesDrawn)
	}
	if got := statsOf(g, 1).TilesDrawn; got != 5 {
		t.Errorf("seat 1 drew %d, want 5", got)
	}
}

func TestLongestRunIgnoresRunsWithoutPlayedTiles(t *testing.T) {
	g := buildGame(t,
		[][]Tile{{tile(blue, 7), tile(black, 7), tile(orange, 7), tile(red, 9)}, {tile(black, 1)}},
		[][]Tile{redRun(1, 5)})
	accept(t, g, g.Play(0, [][]Tile{
		redRun(1, 5),
		{tile(blue, 7), tile(black, 7), tile(orange, 7)},
	}))
	s := statsOf(g, 0)
	if s.longestRun != 0 {
		t.Errorf("longest run %d, want 0: the run has no tile from this play", s.longestRun)
	}
	if s.SetsLaid != 1 || s.TilesPlayed != 3 {
		t.Errorf("sets laid %d, tiles played %d; want 1, 3", s.SetsLaid, s.TilesPlayed)
	}
}

func TestRefusedMovesCountNothing(t *testing.T) {
	g := buildGame(t,
		[][]Tile{{tile(red, 4), tile(blue, 1)}, {tile(black, 9), tile(blue, 9)}},
		[][]Tile{redRun(1, 3)})
	accept(t, g, g.Draw(0))
	refuse(t, g, ErrTileUnavailable, func() error { return g.Play(1, [][]Tile{redRun(1, 4)}) })
	refuse(t, g, ErrMustDraw, func() error { return g.Pass(1) })
	refuse(t, g, ErrNothingPlayed, func() error { return g.Play(1, [][]Tile{redRun(1, 3)}) })
}
