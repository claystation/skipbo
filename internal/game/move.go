package game

import (
	"errors"
	"slices"
)

// Errors returned for illegal moves.
var (
	ErrNotYourTurn = errors.New("not your turn")
	ErrMustDiscard = errors.New("must end the turn by discarding")
	ErrGameOver    = errors.New("game is over")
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
	FromStock                     // top of the player's stock pile; Index is ignored
	FromDiscard                   // Index is the discard pile; top card
)

// Source identifies a card the current player may play.
type Source struct {
	Kind  SourceKind
	Index int
}

// current returns the player to move, or an error if player is not them.
func (g *Game) current(player int) (*Player, error) {
	switch {
	case g.Winner != NoWinner:
		return nil, ErrGameOver
	case player < 0 || player >= len(g.Players):
		return nil, ErrBadPlayer
	case player != g.Current:
		return nil, ErrNotYourTurn
	}
	return &g.Players[player], nil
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

// Peek returns the card a source refers to, and false if the source is invalid or empty.
func (p *Player) Peek(s Source) (Card, bool) {
	pile, pos, err := p.source(s)
	if err != nil {
		return 0, false
	}
	return (*pile)[pos], true
}

// nextNeeded is the number a build pile requires next. Piles always hold
// 1..len in order (wilds stand in for the number they replace), so length alone tells.
func nextNeeded(pile []Card) Card { return Card(len(pile) + 1) }

// fits reports whether card c may be played onto the build pile.
func fits(c Card, pile []Card) bool { return c == Wild || c == nextNeeded(pile) }

func removeAt(pile *[]Card, i int) Card {
	c := (*pile)[i]
	*pile = slices.Delete(*pile, i, i+1)
	return c
}

// Play moves a card from the player's hand, stock top or discard top onto a
// build pile. A pile reaching MaxValue is cleared into the recycle pile, and
// an emptied hand is refilled immediately.
func (g *Game) Play(player int, from Source, build int) error {
	p, err := g.current(player)
	if err != nil {
		return err
	}
	if build < 0 || build >= len(g.Build) {
		return ErrBadTarget
	}
	pile, pos, err := p.source(from)
	if err != nil {
		return err
	}
	card := (*pile)[pos]
	if !fits(card, g.Build[build]) {
		return ErrIllegalPlay
	}
	g.passes = 0
	onEmpty := len(g.Build[build]) == 0
	g.Build[build] = append(g.Build[build], removeAt(pile, pos))
	completed := len(g.Build[build]) == MaxValue
	g.recordPlay(player, from.Kind, card, onEmpty, completed)
	if completed {
		g.recycleBuild(build)
	}
	switch {
	case from.Kind == FromStock && len(p.Stock) == 0:
		g.Winner = player // the game ends the instant a stock pile is empty
	case len(p.Hand) == 0:
		g.drawTo(p, g.Config.HandSize)
		if from.Kind == FromHand && len(p.Hand) > 0 { // the hand was emptied by playing and then refilled
			g.tallyFor(player).bonusDraws++
		}
	}
	if g.Winner != NoWinner {
		g.result = g.computeResult()
	}
	return nil
}

// Discard puts a hand card on one of the player's discard piles, ending the
// turn; the next player then draws back up to a full hand.
func (g *Game) Discard(player, handIndex, pile int) error {
	p, err := g.current(player)
	if err != nil {
		return err
	}
	hand, pos, err := p.source(Source{FromHand, handIndex})
	if err != nil {
		return err
	}
	if pile < 0 || pile >= len(p.Discard) {
		return ErrBadTarget
	}
	g.passes = 0
	t := g.tallyFor(player)
	cold := t.turnPlays == 0 && !g.canPlayAny(p) // judged before the card leaves the hand
	t.Discarded++
	p.Discard[pile] = append(p.Discard[pile], removeAt(hand, pos))
	g.closeTurn(player, true, cold)
	g.endTurn()
	return nil
}

// Pass ends the turn of a player who has no hand cards to discard. That only
// happens when the draw and recycle piles are both exhausted, and it keeps
// such a player from blocking the game.
func (g *Game) Pass(player int) error {
	p, err := g.current(player)
	if err != nil {
		return err
	}
	if len(p.Hand) > 0 {
		return ErrMustDiscard
	}
	if g.passes++; g.passes >= len(g.Players) {
		g.breakStalemate()
	}
	g.closeTurn(player, false, false)
	g.endTurn()
	return nil
}

// breakStalemate runs when every player has passed in a row: nobody has a
// card to draw or discard, so the game cannot progress. The unfinished build
// piles are recycled into a new draw pile, which gives everyone cards again.
func (g *Game) breakStalemate() {
	for i := range g.Build {
		g.recycleBuild(i)
	}
	g.passes = 0
}

// recycleBuild moves a build pile's cards to the recycle pile.
func (g *Game) recycleBuild(i int) {
	g.Recycle = append(g.Recycle, g.Build[i]...)
	g.Build[i] = nil
}

func (g *Game) endTurn() {
	g.Current = (g.Current + 1) % len(g.Players)
	p := &g.Players[g.Current]
	g.drawTo(p, g.Config.HandSize)
}

// drawTo draws cards from the draw pile until the hand holds n cards or no
// cards are left. When the draw pile runs out, the completed build piles in
// Recycle are shuffled to form a new one.
func (g *Game) drawTo(p *Player, n int) {
	for len(p.Hand) < n {
		if len(g.Draw) == 0 {
			if len(g.Recycle) == 0 {
				return
			}
			g.Draw, g.Recycle = g.Recycle, nil
			shuffle(g.rng, g.Draw)
		}
		p.Hand = append(p.Hand, g.Draw[len(g.Draw)-1])
		g.Draw = g.Draw[:len(g.Draw)-1]
	}
}
