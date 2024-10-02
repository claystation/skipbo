package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/claystation/skipbo/internal/datastore"
	"github.com/claystation/skipbo/internal/engine"
	"github.com/claystation/skipbo/internal/models"
	"github.com/claystation/skipbo/internal/renderer"
	"github.com/google/uuid"
)

const (
	port = "8080"
)

var (
	store        datastore.Store
	eventManager engine.EventManager
)

func main() {
	mux := http.NewServeMux()
	renderer := renderer.NewHTMLRenderer()
	store = datastore.NewInmemStore()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		renderer.Render(w, "index", nil)
	})

	mux.HandleFunc("/create-lobby", func(w http.ResponseWriter, r *http.Request) {
		size := r.URL.Query().Get("p")
		fmt.Printf("Creating lobby with %s players\n", size)
		err := renderer.Render(w, "create-lobby", nil)
		if err != nil {
			slog.Error("Error rendering lobby", slog.Any("err", err))
			w.WriteHeader(http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		// Get player amount
		size := r.FormValue("size")
		// Cast size to int
		sizeInt, err := strconv.Atoi(size)
		if err != nil {
			slog.Error("Error parsing player amount", slog.Any("err", err))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		// Get player names
		players := make([]*models.Player, sizeInt)
		for i := 0; i < sizeInt; i++ {
			name := r.FormValue(fmt.Sprintf("player%d", i))
			players[i] = models.NewPlayer(name)
		}
		slog.Info("Creating lobby", slog.Any("players", players))
		// Create a lobby
		lobby := models.NewLobby(players)
		store.StoreLobby(lobby)
		w.Header().Set("Location", "/play?id="+lobby.ID.String())
		w.WriteHeader(http.StatusTemporaryRedirect)
		return
	})

	mux.HandleFunc("/play", func(w http.ResponseWriter, r *http.Request) {
		queryParam := r.URL.Query().Get("id")
		lobbyId, err := uuid.Parse(queryParam)
		if err != nil {
			slog.Error("Error parsing lobby ID", slog.Any("err", err))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		playerSeat := r.URL.Query().Get("p")
		if playerSeat == "" {
			playerSeat = "1"
		}
		playerNumberInt, err := strconv.Atoi(playerSeat)
		if err != nil {
			slog.Error("Error parsing player number", slog.Any("err", err))
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		lobby, err := store.GetLobby(lobbyId)
		if err != nil {
			if errors.Is(err, models.ErrLobbyNotFound) {
				slog.Error("Lobby not found", slog.Any("err", err))
				w.WriteHeader(http.StatusNotFound)
				return
			}
			slog.Error("Error getting lobby", slog.Any("err", err))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if lobby.Game == nil {
			lobby.Game = models.NewGame(lobby.Players)
			lobby.Game.Start()
		}

		err = renderer.Render(w, "game", map[string]interface{}{
			"id":    lobby.ID,
			"board": lobby.Game.GetBoard(),
			"seat":  playerNumberInt,
			"hand":  lobby.Game.GetPlayer(playerNumberInt).Hand,
		})
	})

	mux.HandleFunc("/gamestate", func(w http.ResponseWriter, r *http.Request) {
		queryParam := r.URL.Query().Get("id")
		lobbyId, err := uuid.Parse(queryParam)
		if err != nil {
			slog.Error("Error parsing lobby ID", slog.Any("err", err))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		lobby, err := store.GetLobby(lobbyId)
		if err != nil {
			slog.Error("Error getting lobby", slog.Any("err", err))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		eventChannel := eventManager.Lobbies[lobby.ID]
		for {
			select {
			case <-r.Context().Done():
				return
			case <-eventChannel:
				// fmt.Fprintf(w, "data: %s\n\n", event.ToJSON())
				// if f, ok := w.(http.Flusher); ok {
				// 	f.Flush()
				// }
			default:
			}
		}
	})

	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		for {
			select {
			case <-r.Context().Done():
				return
			default:
			}

			fmt.Fprintf(w, "data: ping\n\n")

			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}

			time.Sleep(10 * time.Second)
		}
	})

	fmt.Printf("Server ready: http://localhost:%s\n", port)
	http.ListenAndServe(":"+port, mux)
}
