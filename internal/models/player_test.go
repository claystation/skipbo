package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPlayer(t *testing.T) {
	p := NewPlayer("Alice")

	assert.Equal(t, "Alice", p.Name)
	assert.Len(t, p.Hand, 0)
	assert.Len(t, p.StockPile, 0)
	assert.Len(t, p.DiscardPiles, 4)
	assert.Len(t, p.DiscardPiles[0].GetCards(), 0)

}
