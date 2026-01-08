package skipbo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Game represents an active game session
type Game struct {
	ID           string
	Board        *GameBoard
	Players      map[string]*GamePlayer
	Started      bool
	CurrentTurn  int
	CreatedAt    time.Time
	mu           sync.RWMutex
	broadcast    chan GameStateUpdate
	clients      map[*websocket.Conn]bool
}

// GamePlayer represents a player in an active game
type GamePlayer struct {
	SessionID string
	Name      string
	PlayerID  int
}

// GameStateUpdate represents an update to broadcast to clients
type GameStateUpdate struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// GameManager manages all active games
type GameManager struct {
	games map[string]*Game
	mu    sync.RWMutex
}

// NewGameManager creates a new game manager
func NewGameManager() *GameManager {
	return &GameManager{
		games: make(map[string]*Game),
	}
}

// CreateGame creates a new game
func (gm *GameManager) CreateGame() (*Game, error) {
	gm.mu.Lock()
	defer gm.mu.Unlock()

	gameID := fmt.Sprintf("game-%d", time.Now().Unix())
	game := &Game{
		ID:        gameID,
		Players:   make(map[string]*GamePlayer),
		Started:   false,
		CreatedAt: time.Now(),
		broadcast: make(chan GameStateUpdate, 100),
		clients:   make(map[*websocket.Conn]bool),
	}

	gm.games[gameID] = game
	go game.broadcastLoop()

	return game, nil
}

// GetGame retrieves a game by ID
func (gm *GameManager) GetGame(gameID string) (*Game, error) {
	gm.mu.RLock()
	defer gm.mu.RUnlock()

	game, exists := gm.games[gameID]
	if !exists {
		return nil, fmt.Errorf("game not found")
	}
	return game, nil
}

// GetOrCreateGame gets existing game or creates a new one
func (gm *GameManager) GetOrCreateGame(gameID string) (*Game, error) {
	if gameID != "" {
		game, err := gm.GetGame(gameID)
		if err == nil {
			return game, nil
		}
	}
	return gm.CreateGame()
}

// AddPlayer adds a player to the game
func (g *Game) AddPlayer(sessionID, name string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.Started {
		return fmt.Errorf("game already started")
	}

	if len(g.Players) >= 6 {
		return fmt.Errorf("game is full")
	}

	if _, exists := g.Players[sessionID]; exists {
		return fmt.Errorf("player already in game")
	}

	g.Players[sessionID] = &GamePlayer{
		SessionID: sessionID,
		Name:      name,
		PlayerID:  len(g.Players) + 1,
	}

	g.broadcast <- GameStateUpdate{
		Type: "player_joined",
		Data: g.getStateUnsafe(),
	}

	return nil
}

// StartGame initializes the game board
func (g *Game) StartGame() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.Started {
		return fmt.Errorf("game already started")
	}

	if len(g.Players) < 2 {
		return fmt.Errorf("need at least 2 players to start")
	}

	board, err := NewGameBoard(len(g.Players))
	if err != nil {
		return err
	}

	g.Board = board
	g.Started = true
	g.CurrentTurn = 0

	g.broadcast <- GameStateUpdate{
		Type: "game_started",
		Data: g.getStateUnsafe(),
	}

	return nil
}

// GetState returns the current game state
func (g *Game) GetState() map[string]interface{} {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.getStateUnsafe()
}

func (g *Game) getStateUnsafe() map[string]interface{} {
	players := make([]map[string]interface{}, 0)
	for _, p := range g.Players {
		players = append(players, map[string]interface{}{
			"sessionID": p.SessionID,
			"name":      p.Name,
			"playerID":  p.PlayerID,
		})
	}

	state := map[string]interface{}{
		"gameID":      g.ID,
		"started":     g.Started,
		"players":     players,
		"playerCount": len(g.Players),
	}

	if g.Started && g.Board != nil {
		state["currentTurn"] = g.CurrentTurn
		state["board"] = g.serializeBoardUnsafe()
	}

	return state
}

func (g *Game) serializeBoardUnsafe() map[string]interface{} {
	players := make([]map[string]interface{}, len(g.Board.Players))
	for i, p := range g.Board.Players {
		players[i] = map[string]interface{}{
			"id":               p.ID,
			"stockpileCount":   len(p.Stockpile),
			"handCount":        len(p.Hand),
			"stockpileTop":     g.getTopCard(p.Stockpile),
			"discardPileCounts": g.getDiscardPileCounts(p.DiscardPiles),
		}
	}

	return map[string]interface{}{
		"players":    players,
		"buildPiles": g.getBuildPileTops(),
	}
}

func (g *Game) getTopCard(cards []Card) interface{} {
	if len(cards) == 0 {
		return nil
	}
	return cards[len(cards)-1].Value
}

func (g *Game) getDiscardPileCounts(piles [4][]Card) []int {
	counts := make([]int, 4)
	for i, pile := range piles {
		counts[i] = len(pile)
	}
	return counts
}

func (g *Game) getBuildPileTops() []interface{} {
	tops := make([]interface{}, 4)
	for i, pile := range g.Board.BuildPiles {
		if len(pile) == 0 {
			tops[i] = nil
		} else {
			tops[i] = pile[len(pile)-1].Value
		}
	}
	return tops
}

func (g *Game) broadcastLoop() {
	for update := range g.broadcast {
		g.mu.RLock()
		// Collect clients to remove
		var toRemove []*websocket.Conn
		for client := range g.clients {
			err := client.WriteJSON(update)
			if err != nil {
				toRemove = append(toRemove, client)
			}
		}
		g.mu.RUnlock()
		
		// Remove failed clients
		if len(toRemove) > 0 {
			g.mu.Lock()
			for _, client := range toRemove {
				_ = client.Close()
				delete(g.clients, client)
			}
			g.mu.Unlock()
		}
	}
}

// AddWebSocketClient adds a websocket client to receive updates
func (g *Game) AddWebSocketClient(conn *websocket.Conn) {
	g.mu.Lock()
	g.clients[conn] = true
	g.mu.Unlock()
}

// RemoveWebSocketClient removes a websocket client
func (g *Game) RemoveWebSocketClient(conn *websocket.Conn) {
	g.mu.Lock()
	delete(g.clients, conn)
	g.mu.Unlock()
	_ = conn.Close()
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Server represents the HTTP server
type Server struct {
	gameManager *GameManager
	currentGame *Game
}

// NewServer creates a new server
func NewServer() *Server {
	gm := NewGameManager()
	// Create initial game on startup
	game, _ := gm.CreateGame()
	return &Server{
		gameManager: gm,
		currentGame: game,
	}
}

// HandleJoinGame handles player joining the game
func (s *Server) HandleJoinGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		SessionID string `json:"sessionID"`
		Name      string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		req.Name = fmt.Sprintf("Player %d", len(s.currentGame.Players)+1)
	}

	if req.SessionID == "" {
		req.SessionID = fmt.Sprintf("session-%d-%d", time.Now().Unix(), len(s.currentGame.Players))
	}

	err := s.currentGame.AddPlayer(req.SessionID, req.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"gameID":    s.currentGame.ID,
		"sessionID": req.SessionID,
		"state":     s.currentGame.GetState(),
	})
}

// HandleStartGame handles starting the game
func (s *Server) HandleStartGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := s.currentGame.StartGame()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"state":   s.currentGame.GetState(),
	})
}

// HandleGetState handles getting the current game state
func (s *Server) HandleGetState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.currentGame.GetState())
}

// HandleWebSocket handles websocket connections
func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	s.currentGame.AddWebSocketClient(conn)
	defer s.currentGame.RemoveWebSocketClient(conn)

	// Send initial state
	_ = conn.WriteJSON(GameStateUpdate{
		Type: "initial_state",
		Data: s.currentGame.GetState(),
	})

	// Keep connection alive
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}
