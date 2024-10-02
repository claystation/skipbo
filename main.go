package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/claystation/skipbo/internal/renderer"
)

const (
	port = "8080"
)

func main() {
	mux := http.NewServeMux()
	renderer := renderer.NewHTMLRenderer()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		renderer.Render(w, "index")
	})

	mux.HandleFunc("/create-lobby", func(w http.ResponseWriter, r *http.Request) {
		size := r.URL.Query().Get("p")
		fmt.Printf("Creating lobby with %s players\n", size)
		err := renderer.Render(w, "create-lobby")
		if err != nil {
			slog.Error("Error rendering lobby", slog.Any("err", err))
			w.WriteHeader(http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("/lobby", func(w http.ResponseWriter, r *http.Request) {
		// lobbyId := r.URL.Query().Get("id")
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
