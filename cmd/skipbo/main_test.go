package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/claystation/skipbo/internal/room"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestParseSettings(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  map[string]string
		want settings
	}{
		{"defaults", nil, nil, settings{addr: ":8080", rooms: room.DefaultConfig(), conns: 2000}},
		{"PORT", nil, map[string]string{"PORT": "9000"}, settings{addr: ":9000", rooms: room.DefaultConfig(), conns: 2000}},
		{"flag beats PORT", []string{"-addr", "127.0.0.1:1"}, map[string]string{"PORT": "9000"}, settings{addr: "127.0.0.1:1", rooms: room.DefaultConfig(), conns: 2000}},
		{"origins env", nil, map[string]string{"SKIPBO_ALLOWED_ORIGINS": "a.com, *.b.org ,,"},
			settings{addr: ":8080", origins: []string{"a.com", "*.b.org"}, rooms: room.DefaultConfig(), conns: 2000}},
		{"origins flag", []string{"-origins", "c.net"}, map[string]string{"SKIPBO_ALLOWED_ORIGINS": "a.com"},
			settings{addr: ":8080", origins: []string{"c.net"}, rooms: room.DefaultConfig(), conns: 2000}},
		{"timeouts", []string{"-grace", "5s", "-idle", "2m"}, nil,
			settings{addr: ":8080", conns: 2000, rooms: room.Config{GraceTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute, MaxRooms: 1000}}},
		{"limits", []string{"-max-rooms", "7", "-max-conns", "9"}, nil,
			settings{addr: ":8080", conns: 9, rooms: room.Config{GraceTimeout: time.Minute, IdleTimeout: 10 * time.Minute, MaxRooms: 7}}},
	}
	for _, tc := range tests {
		got, err := parseSettings(tc.args, env(tc.env))
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, %v; want %+v", tc.name, got, err, tc.want)
		}
	}
	if _, err := parseSettings([]string{"extra"}, env(nil)); err == nil {
		t.Error("positional argument: want error")
	}
}
