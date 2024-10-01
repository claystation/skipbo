package engine

import (
	"github.com/google/uuid"
)

type EventManager struct {
	Lobbies map[uuid.UUID]chan interface{}
}
