// Command skipbo runs the Skip-Bo server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/claystation/skipbo/internal/room"
	"github.com/claystation/skipbo/internal/server"
	"github.com/claystation/skipbo/web"
)

// settings are the command-line options; each defaults from an environment variable.
type settings struct {
	addr   string
	rooms  room.Config
	server server.Config // includes the allowed origins
}

// parseSettings reads flags, falling back to PORT and SKIPBO_ALLOWED_ORIGINS
// (comma-separated origin host patterns) from the environment.
func parseSettings(args []string, getenv func(string) string) (settings, error) {
	defAddr := ":8080"
	if p := getenv("PORT"); p != "" {
		defAddr = ":" + p
	}
	fs := flag.NewFlagSet("skipbo", flag.ContinueOnError)
	addr := fs.String("addr", defAddr, "listen address (default from PORT)")
	origins := fs.String("origins", getenv("SKIPBO_ALLOWED_ORIGINS"),
		"comma-separated extra origin hosts allowed to open WebSockets, e.g. play.example.com,*.example.org")
	rooms := room.DefaultConfig()
	srv := server.DefaultConfig()
	fs.IntVar(&rooms.MaxRooms, "max-rooms", rooms.MaxRooms, "maximum number of open rooms")
	fs.IntVar(&srv.MaxConns, "max-conns", srv.MaxConns, "maximum number of open WebSocket connections")
	fs.DurationVar(&rooms.GraceTimeout, "grace", rooms.GraceTimeout,
		"how long a disconnected player keeps their seat before the server plays for them")
	fs.DurationVar(&rooms.IdleTimeout, "idle", rooms.IdleTimeout,
		"how long a room with nobody connected is kept")
	if err := fs.Parse(args); err != nil {
		return settings{}, err
	}
	if rooms.GraceTimeout <= 0 || rooms.IdleTimeout <= 0 {
		return settings{}, errors.New("-grace and -idle must be positive")
	}
	if rooms.MaxRooms < 0 || srv.MaxConns < 0 {
		return settings{}, errors.New("-max-rooms and -max-conns must not be negative (0 means unlimited)")
	}
	if fs.NArg() > 0 {
		return settings{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	for o := range strings.SplitSeq(*origins, ",") {
		if o = strings.TrimSpace(o); o != "" {
			srv.AllowedOrigins = append(srv.AllowedOrigins, o)
		}
	}
	return settings{addr: *addr, rooms: rooms, server: srv}, nil
}

func main() {
	set, err := parseSettings(os.Args[1:], os.Getenv)
	if errors.Is(err, flag.ErrHelp) {
		return // usage already printed
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	// JSON logs on stdout for log collectors; rooms log their code and seat numbers, never names or tokens.
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	rooms := room.NewManager(log, set.rooms)
	defer rooms.Close()
	app := server.New(set.server, server.RoomHub(rooms), web.Dist(), log)
	srv := &http.Server{
		Addr:              set.addr,
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("shutdown failed", "err", err)
		}
		// Shutdown does not track upgraded connections; close those ourselves.
		if err := app.Shutdown(shutdownCtx); err != nil {
			log.Error("closing websockets failed", "err", err)
		}
	}()

	log.Info("listening", "addr", set.addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server failed", "err", err)
		os.Exit(1)
	}
	// ListenAndServe returns as soon as Shutdown starts; wait for it to drain.
	<-shutdownDone
}
