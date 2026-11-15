package game

import "errors"

// Errors returned for illegal moves.
var (
	ErrNotYourTurn = errors.New("not your turn")
	ErrBadPlayer   = errors.New("no such player")
	ErrBadSource   = errors.New("no such source")
	ErrEmptySource = errors.New("source is empty")
	ErrBadTarget   = errors.New("no such pile")
	ErrIllegalPlay = errors.New("card does not continue the build pile")
)

// SourceKind says where a played card comes from.
type SourceKind uint8

const (
	FromHand    SourceKind = iota // Index is the hand position
	FromStock                     // top of the player's stock pile
	FromDiscard                   // Index is the discard pile; top card
)

// Source identifies a card the current player may play.
type Source struct {
	Kind  SourceKind
	Index int
}

func (g *Game) checkTurn(player int) error {
	switch {
	case player < 0 || player >= len(g.Players):
		return ErrBadPlayer
	case player != g.Current:
		return ErrNotYourTurn
	}
	return nil
}

// source locates the pile holding the source card and the card's position in it.
func (p *Player) source(s Source) (pile *[]Card, pos int, err error) {
	switch s.Kind {
	case FromHand:
		if s.Index < 0 || s.Index >= len(p.Hand) {
			return nil, 0, ErrBadSource
		}
		return &p.Hand, s.Index, nil
	case FromStock:
		pile = &p.Stock
	case FromDiscard:
		if s.Index < 0 || s.Index >= len(p.Discard) {
			return nil, 0, ErrBadSource
		}
		pile = &p.Discard[s.Index]
	default:
		return nil, 0, ErrBadSource
	}
	if len(*pile) == 0 {
		return nil, 0, ErrEmptySource
	}
	return pile, len(*pile) - 1, nil
}

func removeAt(pile *[]Card, i int) Card {
	c := (*pile)[i]
	*pile = append((*pile)[:i], (*pile)[i+1:]...)
	return c
}

// Play moves a card from the player's hand, stock top or discard top onto a
// build pile. A pile reaching MaxValue is cleared into the recycle pile, and
// an emptied hand is refilled immediately.
func (g *Game) Play(player int, from Source, build int) error {
	if err := g.checkTurn(player); err != nil {
		return err
	}
	if build < 0 || build >= len(g.Build) {
		return ErrBadTarget
	}
	p := &g.Players[player]
	pile, pos, err := p.source(from)
	if err != nil {
		return err
	}
	if c := (*pile)[pos]; c != Wild && int(c) != len(g.Build[build])+1 {
		return ErrIllegalPlay
	}
	g.Build[build] = append(g.Build[build], removeAt(pile, pos))
	if len(g.Build[build]) == MaxValue {
		g.Recycle = append(g.Recycle, g.Build[build]...)
		g.Build[build] = nil
	}
	if len(p.Hand) == 0 {
		g.drawTo(p, g.Config.HandSize)
	}
	return nil
}

// Discard puts a hand card on one of the player's discard piles, ending the
// turn; the next player then draws back up to a full hand.
func (g *Game) Discard(player, handIndex, pile int) error {
	if err := g.checkTurn(player); err != nil {
		return err
	}
	p := &g.Players[player]
	if handIndex < 0 || handIndex >= len(p.Hand) {
		return ErrBadSource
	}
	if pile < 0 || pile >= len(p.Discard) {
		return ErrBadTarget
	}
	p.Discard[pile] = append(p.Discard[pile], removeAt(&p.Hand, handIndex))
	g.endTurn()
	return nil
}

func (g *Game) endTurn() {
	g.Current = (g.Current + 1) % len(g.Players)
	p := &g.Players[g.Current]
	g.drawTo(p, g.Config.HandSize)
}

// drawTo draws cards from the draw pile until the hand holds n cards or the pile runs out.
func (g *Game) drawTo(p *Player, n int) {
	for len(p.Hand) < n && len(g.Draw) > 0 {
		p.Hand = append(p.Hand, g.Draw[len(g.Draw)-1])
		g.Draw = g.Draw[:len(g.Draw)-1]
	}
}
