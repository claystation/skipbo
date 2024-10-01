package datastore

import (
	"github.com/claystation/skipbo/internal/models"
	"github.com/google/uuid"
)

type InmemStore struct {
	lobbies map[uuid.UUID]*models.Lobby
}

func NewInmemStore() *InmemStore {
	return &InmemStore{
		lobbies: make(map[uuid.UUID]*models.Lobby),
	}
}

func (s *InmemStore) StoreLobby(lobby *models.Lobby) error {
	s.lobbies[lobby.ID] = lobby
	return nil
}

func (s *InmemStore) GetLobby(id uuid.UUID) (*models.Lobby, error) {
	lobby, ok := s.lobbies[id]
	if !ok {
		return nil, models.ErrLobbyNotFound
	}
	return lobby, nil
}
