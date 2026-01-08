# Skip-Bo Web Server

This is the multiplayer web server for the Skip-Bo card game.

## Running the Server

```bash
go run ./cmd/skipbo-server/main.go
```

The server will start on port 8080 by default. You can set a custom port using the `PORT` environment variable:

```bash
PORT=3000 go run ./cmd/skipbo-server/main.go
```

## Building the Server

```bash
go build -o skipbo-server ./cmd/skipbo-server
./skipbo-server
```

## How to Play

1. Open http://localhost:8080 in your browser
2. Enter your name and click "Join Game"
3. Wait for at least 2 players to join (up to 6 players supported)
4. Click "Start Game" to begin
5. The game board will display:
   - 4 build piles in the center (shared by all players)
   - Each player's stockpile, hand, and discard piles
   - Current turn indicator

## API Endpoints

- `POST /api/game/join` - Join the current game
- `POST /api/game/start` - Start the game
- `GET /api/game/state` - Get current game state
- `GET /ws` - WebSocket endpoint for live updates

## Features

- Real-time multiplayer via WebSockets
- Automatic game creation on server startup
- Players can join until the game starts
- Live updates for all players when:
  - A new player joins
  - The game starts
  - Game state changes

## Technology Stack

- **Backend**: Go with gorilla/websocket
- **Frontend**: Vanilla JavaScript (no framework dependencies)
- **Real-time**: WebSocket for live updates
