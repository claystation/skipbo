// Package protocol defines the WebSocket wire format shared by the server, the
// frontend and the design fixtures. docs/protocol.md is the human-readable
// spec; web/src/protocol/types.ts mirrors these types. Bump Version on any
// breaking change.
package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

// Version is the protocol version, announced in the server's hello message.
const Version = 2

// Game ids. A room plays one of these; see docs/PLATFORM.md.
const (
	GameSkipbo   = "skipbo"
	GameRummikub = "rummikub"
)

// Client → server message types.
const (
	CreateRoom  = "create_room"
	JoinRoom    = "join_room"
	Rejoin      = "rejoin"
	StartGame   = "start_game"
	Move        = "move" // any game's move, in the Move field
	Rematch     = "rematch"
	React       = "react"
	SetSettings = "set_settings"
	Resume      = "resume"
	Leave       = "leave"
)

// Server → client message types.
const (
	TypeHello     = "hello"
	TypeJoined    = "joined"
	TypeRoomState = "room_state"
	TypeGameState = "game_state"
	TypeEvent     = "event"
	TypeError     = "error"
)

// Room phases.
const (
	PhaseLobby    = "lobby"
	PhasePlaying  = "playing"
	PhaseFinished = "finished"
)

// Event kinds.
const (
	EventCardPlayed         = "card_played"
	EventCardDiscarded      = "card_discarded"
	EventPileCleared        = "pile_cleared"
	EventTurnChanged        = "turn_changed"
	EventGameOver           = "game_over"
	EventPlayerDisconnected = "player_disconnected"
	EventPlayerReconnected  = "player_reconnected"
	EventPlayerLeft         = "player_left"
	EventPlayerAway         = "player_away"
	EventReaction           = "reaction"
	EventTurnTimeout        = "turn_timeout"
	EventTilesPlayed        = "tiles_played"
	EventTileDrawn          = "tile_drawn"
	EventTurnPassed         = "turn_passed"
)

// Reactions lists the quick reactions a player can send during a game. The
// client sends one of these IDs, never free text; clients map them to emoji or labels.
var Reactions = []string{"clap", "wow", "upside_down", "nice_one", "hurry_up"}

// Stock presets a host can choose in the lobby. The setting is a named rule, not
// a number, so the stock size can later depend on the player count.
const (
	StockClassic = "classic" // official rules: 30 stock cards
	StockQuick   = "quick"   // short game: 15 stock cards
)

// Rack size presets a host can choose for Rummikub (Settings.Tiles).
const (
	TilesClassic = "classic" // official rules: 106 tiles, 14 each to start
	TilesQuick   = "quick"   // short game: 10 each to start
)

// Turn timer choices for Settings.Timer.
const (
	TimerOff = "off"
	Timer30  = "30s"  // 30 seconds per turn, restarted after every card, for Skip-Bo only
	Timer60  = "60s"  // 60 seconds per turn, for Rummikub only
	Timer120 = "120s" // 120 seconds per turn, for Rummikub only
)

// TimerPresets lists the Settings.Timer values the Skip-Bo adapter accepts.
// Other games accept their own lists; Timer60 and Timer120 are not here.
var TimerPresets = []string{TimerOff, Timer30}

// StockPresets lists the valid values of Settings.Stock.
var StockPresets = []string{StockClassic, StockQuick}

const maxFieldBytes = 256 // sanity bound for client-supplied strings

// Error codes carried by Error messages.
const (
	ErrBadRequest       = "bad_request"
	ErrRateLimited      = "rate_limited"
	ErrInvalidName      = "invalid_name"
	ErrRoomNotFound     = "room_not_found"
	ErrRoomFull         = "room_full"
	ErrGameStarted      = "game_started"
	ErrNotInRoom        = "not_in_room"
	ErrAlreadyInRoom    = "already_in_room"
	ErrNotHost          = "not_host"
	ErrNotEnoughPlayers = "not_enough_players"
	ErrNotInGame        = "not_in_game"
	ErrNotYourTurn      = "not_your_turn"
	ErrIllegalMove      = "illegal_move"
	ErrBadToken         = "bad_token"
	ErrTooManyRooms     = "too_many_rooms"
	ErrServerBusy       = "server_busy"
)

// ClientMessage is any client → server message. Which fields are set depends
// on Type; ParseClient checks that the required ones are present.
type ClientMessage struct {
	Type     string          `json:"type"`
	Name     string          `json:"name,omitempty"`     // create_room, join_room
	Game     string          `json:"game,omitempty"`     // create_room: a game id; empty means skipbo
	Code     string          `json:"code,omitempty"`     // join_room, rejoin
	Token    string          `json:"token,omitempty"`    // rejoin
	Reaction string          `json:"reaction,omitempty"` // react: one of Reactions
	Settings *Settings       `json:"settings,omitempty"` // set_settings
	Move     json.RawMessage `json:"move,omitempty"`     // move: a game's move object, passed on unread
}

// ParseClient decodes and validates one client message. It rejects unknown
// fields, trailing data, unknown types and missing or out-of-range fields.
func ParseClient(data []byte) (ClientMessage, error) {
	var m ClientMessage
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return m, fmt.Errorf("invalid JSON: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return m, errors.New("invalid JSON: trailing data")
	}
	return m, m.validate()
}

func (m *ClientMessage) validate() error {
	if len(m.Name) > maxFieldBytes || len(m.Code) > maxFieldBytes || len(m.Token) > maxFieldBytes || len(m.Reaction) > maxFieldBytes || len(m.Game) > maxFieldBytes {
		return errors.New("field too long")
	}
	if m.Settings != nil && (len(m.Settings.Stock) > maxFieldBytes || len(m.Settings.Tiles) > maxFieldBytes || len(m.Settings.Timer) > maxFieldBytes) {
		return errors.New("field too long")
	}
	switch m.Type {
	case CreateRoom:
		if m.Name == "" {
			return errors.New("name required")
		}
	case JoinRoom:
		if m.Name == "" || m.Code == "" {
			return errors.New("name and code required")
		}
	case Rejoin:
		if m.Code == "" || m.Token == "" {
			return errors.New("code and token required")
		}
	case Move:
		if !isObject(m.Move) {
			return errors.New("move must be a JSON object")
		}
	case SetSettings:
		// Which fields and values exist is up to the room's game (games.Definition
		// ApplySettings), so only the shape is checked here. Every field is optional
		// and an omitted one keeps the room's current value.
		if m.Settings == nil {
			return errors.New("settings required")
		}
	case React:
		if !slices.Contains(Reactions, m.Reaction) {
			return errors.New("unknown reaction")
		}
	case StartGame, Rematch, Resume, Leave:
	default:
		return fmt.Errorf("unknown message type %q", m.Type)
	}
	return nil
}

// isObject reports whether raw is a JSON object. A missing or null move is not.
func isObject(raw json.RawMessage) bool {
	raw = bytes.TrimSpace(raw)
	return len(raw) > 0 && raw[0] == '{'
}

// Hello is the first message on every connection.
type Hello struct {
	Type    string `json:"type"`
	Version int    `json:"version"`
}

// Joined tells a client which seat it took and the secret token that lets it
// rejoin after a refresh or dropped connection.
type Joined struct {
	Type  string `json:"type"`
	Code  string `json:"code"`
	Token string `json:"token"`
	Seat  int    `json:"seat"`
}

// RoomState is the lobby and seat roster, sent per recipient (You is theirs).
type RoomState struct {
	Type string `json:"type"`
	Room Room   `json:"room"`
}

// Room describes a room: its code, phase, host seat and players.
type Room struct {
	Code       string       `json:"code"`
	Game       string       `json:"game"` // the game id this room plays
	Phase      string       `json:"phase"`
	You        int          `json:"you"`
	Host       int          `json:"host"`
	MinPlayers int          `json:"minPlayers"`
	MaxPlayers int          `json:"maxPlayers"`
	Players    []RoomPlayer `json:"players"`
	Settings   Settings     `json:"settings"`
}

// Settings are the rules the host chose for the room. They apply to every game
// in the room, rematches included.
type Settings struct {
	// Which fields a game has, and their values, depend on the game (see
	// docs/protocol.md). A game without a stock option omits stock.
	Stock string `json:"stock,omitempty"` // one of StockPresets, Skip-Bo only
	Tiles string `json:"tiles,omitempty"` // one of TilesClassic or TilesQuick, Rummikub only
	Timer string `json:"timer"`           // a timer constant the room's game accepts
}

// RoomPlayer is one seat in a room. Away means the connection has been gone
// longer than the grace period and the server plays the seat's turns.
type RoomPlayer struct {
	Seat      int    `json:"seat"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
	Away      bool   `json:"away"`
	// Ready is set after a game ends once the player has asked for a rematch.
	Ready bool `json:"ready"`
}

// GameState carries the recipient's redacted view of the game. View is the
// game's own view type (for Skip-Bo, internal/games/skipbo.View); it is kept as
// any so this package does not import an engine.
type GameState struct {
	Type string `json:"type"`
	View any    `json:"view"`
	// TurnMs is the time left in the current turn, in milliseconds, when the room
	// has a turn timer; absent otherwise. Clients count down from the moment they
	// receive it, so device clocks need not agree.
	TurnMs *int `json:"turnMs,omitempty"`
}

// Event is a hint for animations and toasts. Seat, Pile and Card are set only
// where they apply to Kind. Events precede the game_state that results from them.
type Event struct {
	Type  string `json:"type"`
	Kind  string `json:"kind"`
	Seat  *int   `json:"seat,omitempty"`
	Pile  *int   `json:"pile,omitempty"`  // build pile for card_played/pile_cleared, discard pile for card_discarded
	Card  *int   `json:"card,omitempty"`  // 0 is a Skip-Bo wild
	Count *int   `json:"count,omitempty"` // tiles_played: how many tiles the seat put on the table
	// Reaction is one of Reactions, set for kind "reaction" (Seat is the sender).
	Reaction string `json:"reaction,omitempty"`
}

// Error reports a rejected message to its sender only.
type Error struct {
	Type string `json:"type"`
	Code string `json:"code"`
	Msg  string `json:"msg"`
}

// NewHello returns the hello message for this protocol version.
func NewHello() Hello { return Hello{Type: TypeHello, Version: Version} }

// NewError returns an error message.
func NewError(code, msg string) Error { return Error{Type: TypeError, Code: code, Msg: msg} }
