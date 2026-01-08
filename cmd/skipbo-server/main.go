package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/claystation/skipbo"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := skipbo.NewServer()

	// API endpoints
	http.HandleFunc("/api/game/join", server.HandleJoinGame)
	http.HandleFunc("/api/game/start", server.HandleStartGame)
	http.HandleFunc("/api/game/state", server.HandleGetState)
	http.HandleFunc("/api/game/player-state", server.HandleGetPlayerState)
	http.HandleFunc("/api/game/play/hand", server.HandlePlayFromHand)
	http.HandleFunc("/api/game/play/stockpile", server.HandlePlayFromStockpile)
	http.HandleFunc("/api/game/play/discard", server.HandlePlayFromDiscardPile)
	http.HandleFunc("/api/game/discard-end-turn", server.HandleDiscardAndEndTurn)
	http.HandleFunc("/ws", server.HandleWebSocket)

	// Serve static files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	fmt.Printf("Server starting on port %s...\n", port)
	fmt.Printf("Open http://localhost:%s in your browser\n", port)
	
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
