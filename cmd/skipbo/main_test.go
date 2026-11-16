package main

import (
	"reflect"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestParseSettings(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  map[string]string
		want settings
	}{
		{"defaults", nil, nil, settings{addr: ":8080"}},
		{"PORT", nil, map[string]string{"PORT": "9000"}, settings{addr: ":9000"}},
		{"flag beats PORT", []string{"-addr", "127.0.0.1:1"}, map[string]string{"PORT": "9000"}, settings{addr: "127.0.0.1:1"}},
		{"origins env", nil, map[string]string{"SKIPBO_ALLOWED_ORIGINS": "a.com, *.b.org ,,"},
			settings{addr: ":8080", origins: []string{"a.com", "*.b.org"}}},
		{"origins flag", []string{"-origins", "c.net"}, map[string]string{"SKIPBO_ALLOWED_ORIGINS": "a.com"},
			settings{addr: ":8080", origins: []string{"c.net"}}},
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
