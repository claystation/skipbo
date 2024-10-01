package models

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrLobbyNotFound = errors.New("lobby not found")
)

type Lobby struct {
	ID         uuid.UUID
	Game       *Game
	Players    []*Player
	LobbyState *chan ([]byte)
}

func NewLobby(players []*Player) *Lobby {
	return &Lobby{
		ID:      uuid.New(),
		Players: players,
	}
}
