// Command skipbo runs the Clays Spellen Planeet server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/claystation/skipbo/internal/games"
	"github.com/claystation/skipbo/internal/games/rummikub"
	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/room"
	"github.com/claystation/skipbo/internal/server"
	"github.com/claystation/skipbo/web"
)

// settings are the command-line options; some default from an environment variable.
type settings struct {
	addr        string
	metricsAddr string // empty = no metrics listener
	logLevel    slog.Level
	rooms       room.Config
	server      server.Config // includes the allowed origins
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
	metricsAddr := fs.String("metrics-addr", getenv("SKIPBO_METRICS_ADDR"),
		"serve /metrics on this separate listen address, e.g. 127.0.0.1:9090 (default off)")
	cardBacks := fs.String("card-backs", getenv("SKIPBO_CARD_BACKS_DIR"),
		"directory of your own card-back images (png, jpg, webp, gif, avif, svg); one is picked at random each time a card back is shown (default: built-in design)")
	logLevel := fs.String("log-level", getenv("SKIPBO_LOG_LEVEL"), "log level: debug, info, warn or error (default info)")
	rooms := room.DefaultConfig()
	srv := server.DefaultConfig()
	fs.IntVar(&rooms.MaxRooms, "max-rooms", rooms.MaxRooms, "maximum number of open rooms")
	fs.IntVar(&srv.MaxConns, "max-conns", srv.MaxConns, "maximum number of open WebSocket connections")
	fs.DurationVar(&rooms.GraceTimeout, "grace", rooms.GraceTimeout,
		"how long a disconnected player keeps their seat before the server plays for them")
	fs.DurationVar(&rooms.IdleTimeout, "idle", rooms.IdleTimeout,
		"how long a room with nobody present is kept (a connected player counts only while the server is not playing for them)")
	// Test knobs are flags only: an environment variable could leak into a
	// production deployment (shared env file, copied compose file) unnoticed.
	fs.Int64Var(&rooms.Seed, "seed", 0, "testing only: fixed shuffle seed for every game (0 = random)")
	fs.IntVar(&rooms.Testing.SkipboStock, "stock-size", 0, "testing only: stock pile size for every game, overriding the host's rules preset (0 = use the preset)")
	fs.IntVar(&rooms.Testing.RummikubRack, "rummikub-rack", 0, "testing only: tiles per rack at the deal in every Rummikub game, overriding the host's tiles preset (0 = use the preset)")
	fs.IntVar(&rooms.Testing.RummikubMeld, "rummikub-meld", 0, "testing only: opening meld points in every Rummikub game (0 = the rules' 30)")
	fs.DurationVar(&rooms.TurnTimeout, "turn-timeout", 0, "testing only: turn length in rooms with the turn timer on (0 = the game's own)")
	if err := fs.Parse(args); err != nil {
		return settings{}, err
	}
	if rooms.GraceTimeout <= 0 || rooms.IdleTimeout <= 0 {
		return settings{}, errors.New("-grace and -idle must be positive")
	}
	if rooms.Testing.RummikubRack < 0 {
		return settings{}, errors.New("-rummikub-rack must not be negative")
	}
	if rooms.Testing.RummikubMeld < 0 {
		return settings{}, errors.New("-rummikub-meld must not be negative")
	}
	if rooms.TurnTimeout < 0 {
		return settings{}, errors.New("-turn-timeout must not be negative")
	}
	if rooms.Testing.SkipboStock < 0 {
		return settings{}, errors.New("-stock-size must not be negative")
	}
	// Fail at startup, not at the first game: the deck must cover every player count.
	if rooms.Testing.SkipboStock > 0 {
		def := skipbo.Definition{}
		lo, hi := def.Players()
		for n := lo; n <= hi; n++ {
			o := games.Options{Players: n, First: -1, Settings: def.DefaultSettings(), Testing: rooms.Testing}
			if _, err := def.New(o); err != nil {
				return settings{}, fmt.Errorf("-stock-size %d: %w", rooms.Testing.SkipboStock, err)
			}
		}
	}
	if rooms.Testing.RummikubRack > 0 || rooms.Testing.RummikubMeld > 0 {
		def := rummikub.Definition{}
		lo, hi := def.Players()
		for n := lo; n <= hi; n++ {
			o := games.Options{Players: n, First: -1, Settings: def.DefaultSettings(), Testing: rooms.Testing}
			if _, err := def.New(o); err != nil {
				return settings{}, fmt.Errorf("-rummikub-rack %d -rummikub-meld %d: %w", rooms.Testing.RummikubRack, rooms.Testing.RummikubMeld, err)
			}
		}
	}
	if rooms.MaxRooms < 0 || srv.MaxConns < 0 {
		return settings{}, errors.New("-max-rooms and -max-conns must not be negative (0 means unlimited)")
	}
	if *metricsAddr != "" && strings.TrimSpace(*metricsAddr) == *addr {
		return settings{}, errors.New("-metrics-addr must differ from -addr")
	}
	srv.CardBacksDir = strings.TrimSpace(*cardBacks)
	var level slog.Level
	if *logLevel != "" {
		if err := level.UnmarshalText([]byte(*logLevel)); err != nil {
			return settings{}, fmt.Errorf("-log-level: %w", err)
		}
	}
	if fs.NArg() > 0 {
		return settings{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	for o := range strings.SplitSeq(*origins, ",") {
		if o = strings.TrimSpace(o); o != "" {
			srv.AllowedOrigins = append(srv.AllowedOrigins, o)
		}
	}
	return settings{addr: *addr, metricsAddr: strings.TrimSpace(*metricsAddr), logLevel: level, rooms: rooms, server: srv}, nil
}

// ignoredEnv lists removed test-knob variables that are still set, so a stale
// deployment or test harness learns why its games are no longer deterministic.
func ignoredEnv(getenv func(string) string) []string {
	var set []string
	for _, k := range []string{"SKIPBO_SEED", "SKIPBO_STOCK_SIZE"} {
		if getenv(k) != "" {
			set = append(set, k)
		}
	}
	return set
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
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: set.logLevel}))
	slog.SetDefault(log)

	if set.rooms.Seed != 0 || set.rooms.Testing.SkipboStock != 0 || set.rooms.Testing.RummikubRack != 0 ||
		set.rooms.Testing.RummikubMeld != 0 || set.rooms.TurnTimeout != 0 {
		log.Warn("test settings active: games use a fixed shuffle seed, a non-standard stock size, rack size or opening meld and/or a shortened turn timer",
			"seed", set.rooms.Seed, "stockSize", set.rooms.Testing.SkipboStock,
			"rummikubRack", set.rooms.Testing.RummikubRack, "rummikubMeld", set.rooms.Testing.RummikubMeld,
			"turnTimeout", set.rooms.TurnTimeout)
	}
	for _, name := range ignoredEnv(os.Getenv) {
		log.Warn("ignoring removed environment variable; use the -seed / -stock-size / -turn-timeout flags (testing only)", "name", name)
	}
	if d := set.server.CardBacksDir; d != "" {
		if info, err := os.Stat(d); errors.Is(err, fs.ErrNotExist) {
			log.Info("card-back directory not found; using the built-in card back", "dir", d)
		} else if err != nil || !info.IsDir() {
			log.Warn("card-back directory is not usable; using the built-in card back", "dir", d, "err", err)
		}
	}
	rooms := room.NewManager(log, set.rooms)
	defer rooms.Close()
	app := server.New(set.server, server.RoomHub(rooms), web.Dist(), log)
	srv := &http.Server{
		Addr:              set.addr,
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Bind before serving anything, so a bad address fails startup cleanly.
	var metricsSrv *http.Server
	if set.metricsAddr != "" {
		ln, err := net.Listen("tcp", set.metricsAddr)
		if err != nil {
			log.Error("metrics listen failed", "err", err)
			os.Exit(1)
		}
		metricsSrv = &http.Server{
			Handler:           app.MetricsHandler(),
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       30 * time.Second,
		}
		log.Info("metrics listening", "addr", set.metricsAddr)
		go func() {
			if err := metricsSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Error("metrics server stopped", "err", err)
			}
		}()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		if metricsSrv != nil {
			_ = metricsSrv.Close() // nothing to drain; keep the budget for the sockets
		}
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
