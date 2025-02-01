package models

import (
	"errors"
)

var (
	// Card is invalid error
	ErrInvalidCard = errors.New("invalid card")
)

type Card struct {
	value  int
	skipbo bool
}

func NewNumberCard(value int) (*Card, error) {
	if value < 1 || value > 12 {
		return nil, ErrInvalidCard
	}
	return &Card{
		value:  value,
		skipbo: false,
	}, nil
}

func NewSkipbo() *Card {
	return &Card{
		value:  0,
		skipbo: true,
	}
}

func (c *Card) GetValue() int {
	return c.value
}

func (c *Card) SetValue(value int) {
	if value < 0 || value > 12 {
		return
	}
	c.value = value
}

func (c *Card) IsSkipbo() bool {
	return c.skipbo
}
