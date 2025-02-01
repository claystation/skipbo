package db

import (
	"github.com/claystation/skipbo/internal/models"
	"github.com/google/uuid"
)

type MemoryDb struct {
	db map[uuid.UUID]*models.Game
}

func NewMemoryDB() MemoryDb {
	return MemoryDb{
		db: make(map[uuid.UUID]*models.Game, 0),
	}
}

func (mdb *MemoryDb) GetGame(id uuid.UUID) *models.Game {
	game, ok := mdb.db[id]
	if !ok {
		return nil
	}
	return game
}

func (mdb *MemoryDb) SaveGame(game *models.Game) {
	mdb.db[game.ID] = game
}

func (mdb *MemoryDb) DeleteGame(id uuid.UUID) {
	delete(mdb.db, id)
}
