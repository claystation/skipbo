package models

import "github.com/google/uuid"

type Lobby struct {
	ID   uuid.UUID
	Size int
	Game *Game
}

func NewLobby(size int) *Lobby {
	return &Lobby{
		ID:   uuid.New(),
		Size: size,
	}
}
