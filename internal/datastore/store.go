package datastore

import (
	"github.com/claystation/skipbo/internal/models"
	"github.com/google/uuid"
)

type Store interface {
	StoreLobby(lobby *models.Lobby) error
	GetLobby(id uuid.UUID) (*models.Lobby, error)
}
