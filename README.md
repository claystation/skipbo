# skipbo
A Skipbo Game implementation in Go and SSE.


### Base rules

Stockpile: 30 cards
Players: 2-6
Deck: Standard Skipbo deck (162 cards)
Max cards in hand: 5
Max discard piles: 4 per player
Build piles: 4 shared piles (1-12) | Alternative rule is 2x 1-12 and 2x 12-1


### Setup

1. Shuffle the deck.
2. Deal 30 cards to each player to form their stockpile (facedown).
3. Each player draws 5 cards to form their hand.
4. Create 4 empty build piles in the center.
5. Each player can create up to 4 discard piles next to their stockpile.
