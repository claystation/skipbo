package server

import "github.com/claystation/skipbo/internal/room"

// RoomHub serves WebSocket connections from a room registry.
func RoomHub(m *room.Manager) Hub { return roomHub{m} }

type roomHub struct{ m *room.Manager }

func (h roomHub) Connect(s Sender) Session { return h.m.Connect(s) }

// Stats implements StatsSource.
func (h roomHub) Stats() room.Stats { return h.m.Stats() }
