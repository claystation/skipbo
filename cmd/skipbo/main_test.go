package main

import (
	"log/slog"
	"reflect"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/room"
	"github.com/claystation/skipbo/internal/server"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

// want returns the default settings, adjusted by change.
func want(change func(*settings)) settings {
	s := settings{addr: ":8080", rooms: room.DefaultConfig(), server: server.DefaultConfig()}
	if change != nil {
		change(&s)
	}
	return s
}

func TestParseSettings(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  map[string]string
		want settings
	}{
		{"defaults", nil, nil, want(nil)},
		{"PORT", nil, map[string]string{"PORT": "9000"}, want(func(s *settings) { s.addr = ":9000" })},
		{"flag beats PORT", []string{"-addr", "127.0.0.1:1"}, map[string]string{"PORT": "9000"},
			want(func(s *settings) { s.addr = "127.0.0.1:1" })},
		{"origins env", nil, map[string]string{"SKIPBO_ALLOWED_ORIGINS": "a.com, *.b.org ,,"},
			want(func(s *settings) { s.server.AllowedOrigins = []string{"a.com", "*.b.org"} })},
		{"origins flag", []string{"-origins", "c.net"}, map[string]string{"SKIPBO_ALLOWED_ORIGINS": "a.com"},
			want(func(s *settings) { s.server.AllowedOrigins = []string{"c.net"} })},
		{"timeouts", []string{"-grace", "5s", "-idle", "2m"}, nil, want(func(s *settings) {
			s.rooms.GraceTimeout, s.rooms.IdleTimeout = 5*time.Second, 2*time.Minute
		})},
		{"limits", []string{"-max-rooms", "7", "-max-conns", "9"}, nil, want(func(s *settings) {
			s.rooms.MaxRooms, s.server.MaxConns = 7, 9
		})},
		{"metrics off by default", nil, nil, want(nil)},
		{"metrics flag", []string{"-metrics-addr", "127.0.0.1:9090"}, nil,
			want(func(s *settings) { s.metricsAddr = "127.0.0.1:9090" })},
		{"metrics env", nil, map[string]string{"SKIPBO_METRICS_ADDR": "127.0.0.1:9091"},
			want(func(s *settings) { s.metricsAddr = "127.0.0.1:9091" })},
		{"log level flag", []string{"-log-level", "debug"}, nil, want(func(s *settings) { s.logLevel = slog.LevelDebug })},
		{"log level env", nil, map[string]string{"SKIPBO_LOG_LEVEL": "warn"}, want(func(s *settings) { s.logLevel = slog.LevelWarn })},
		{"card backs env", nil, map[string]string{"SKIPBO_CARD_BACKS_DIR": " /card-backs "},
			want(func(s *settings) { s.server.CardBacksDir = "/card-backs" })},
		{"card backs flag", []string{"-card-backs", "/x"}, map[string]string{"SKIPBO_CARD_BACKS_DIR": "/card-backs"},
			want(func(s *settings) { s.server.CardBacksDir = "/x" })},
		{"test knobs", []string{"-seed", "42", "-stock-size", "3", "-turn-timeout", "2s"}, nil, want(func(s *settings) {
			s.rooms.Seed, s.rooms.Testing.SkipboStock, s.rooms.TurnTimeout = 42, 3, 2*time.Second
		})},
		{"rummikub knobs", []string{"-rummikub-rack", "5", "-rummikub-meld", "12"}, nil, want(func(s *settings) {
			s.rooms.Testing.RummikubRack, s.rooms.Testing.RummikubMeld = 5, 12
		})},
		{"test knobs ignore env", nil, map[string]string{"SKIPBO_SEED": "7", "SKIPBO_STOCK_SIZE": "2"}, want(nil)},
		{"malformed test env is ignored", nil, map[string]string{"SKIPBO_SEED": "abc"}, want(nil)},
	}
	for _, tc := range tests {
		got, err := parseSettings(tc.args, env(tc.env))
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, %v; want %+v", tc.name, got, err, tc.want)
		}
	}
	for _, args := range [][]string{{"extra"}, {"-log-level", "loud"}, {"-grace", "0s"}, {"-idle", "-1m"}, {"-stock-size", "-1"}, {"-turn-timeout", "-1s"}, {"-stock-size", "999"}, {"-stock-size", "40"}, {"-rummikub-rack", "-1"}, {"-rummikub-meld", "-1"}, {"-rummikub-rack", "999"}, {"-rummikub-rack", "9223372036854775807"}, {"-addr", ":8080", "-metrics-addr", ":8080"}} {
		if _, err := parseSettings(args, env(nil)); err == nil {
			t.Errorf("%v: want error", args)
		}
	}
}

func TestIgnoredEnv(t *testing.T) {
	if got := ignoredEnv(env(nil)); len(got) != 0 {
		t.Errorf("unset: got %v", got)
	}
	got := ignoredEnv(env(map[string]string{"SKIPBO_SEED": "1", "SKIPBO_STOCK_SIZE": "3", "PORT": "1"}))
	if !reflect.DeepEqual(got, []string{"SKIPBO_SEED", "SKIPBO_STOCK_SIZE"}) {
		t.Errorf("got %v", got)
	}
}
