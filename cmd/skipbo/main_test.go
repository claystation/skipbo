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
		{"defaults", nil, nil, settings{addr: ":8080", rooms: room.DefaultConfig()}},
		{"PORT", nil, map[string]string{"PORT": "9000"}, settings{addr: ":9000", rooms: room.DefaultConfig()}},
		{"flag beats PORT", []string{"-addr", "127.0.0.1:1"}, map[string]string{"PORT": "9000"}, settings{addr: "127.0.0.1:1", rooms: room.DefaultConfig()}},
		{"origins env", nil, map[string]string{"SKIPBO_ALLOWED_ORIGINS": "a.com, *.b.org ,,"},
			settings{addr: ":8080", origins: []string{"a.com", "*.b.org"}, rooms: room.DefaultConfig()}},
		{"origins flag", []string{"-origins", "c.net"}, map[string]string{"SKIPBO_ALLOWED_ORIGINS": "a.com"},
			settings{addr: ":8080", origins: []string{"c.net"}, rooms: room.DefaultConfig()}},
		{"timeouts", []string{"-grace", "5s", "-idle", "2m"}, nil,
			settings{addr: ":8080", rooms: room.Config{GraceTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute}}},
	}
	for _, tc := range tests {
		got, err := parseSettings(tc.args, env(tc.env))
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, %v; want %+v", tc.name, got, err, tc.want)
		}
	}
	for _, args := range [][]string{{"extra"}, {"-grace", "0s"}, {"-idle", "-1m"}} {
		if _, err := parseSettings(args, env(nil)); err == nil {
			t.Errorf("%v: want error", args)
		}
	}
}
