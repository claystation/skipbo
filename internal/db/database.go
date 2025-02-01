package db

import (
	"github.com/claystation/skipbo/internal/models"
	"github.com/google/uuid"
)

type Database interface {
	GetGame(id uuid.UUID) *models.Game
	SaveGame(game *models.Game) *models.Game
	DeleteGame(id uuid.UUID)
}
