package server

import "github.com/claystation/skipbo/internal/protocol"

// noRooms is a Hub for a server without game rooms: it greets and refuses.
type noRooms struct{}

// NoRooms returns a Hub that answers every message with an error.
func NoRooms() Hub { return noRooms{} }

func (noRooms) Connect(s Sender) Session { return refuser{s} }

type refuser struct{ s Sender }

func (r refuser) Handle(protocol.ClientMessage) {
	r.s.Send(protocol.NewError(protocol.ErrServerBusy, "game rooms are not available yet"))
}
func (refuser) Close() {}
