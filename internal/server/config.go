package server

import "time"

// Config tunes the HTTP and WebSocket layer.
type Config struct {
	// AllowedOrigins lists extra origin host patterns (e.g. "play.example.com",
	// "*.example.com") that may open a WebSocket. A browser's own origin, the
	// one matching the Host header, is always allowed. Requests without an
	// Origin header (non-browser clients) are not subject to the check.
	AllowedOrigins []string

	PingInterval time.Duration // how often idle connections are pinged
	PongTimeout  time.Duration // how long a ping may stay unanswered before the connection is dropped
	WriteTimeout time.Duration // per-message write deadline
	SendBuffer   int           // outgoing messages queued per connection before it is dropped as too slow

	MaxMessageBytes int     // largest accepted client message (0 = library default); bigger ones close the connection
	RatePerSecond   float64 // sustained client messages per second, per connection (0 = unlimited)
	RateBurst       int     // client messages a connection may send at once
	MaxConns        int     // open WebSockets (0 = unlimited); further upgrades get 503
}

// DefaultConfig returns production defaults.
func DefaultConfig() Config {
	return Config{
		PingInterval: 20 * time.Second,
		PongTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		SendBuffer:   64,

		MaxMessageBytes: 2 << 10,
		RatePerSecond:   10,
		RateBurst:       30,
		MaxConns:        2000,
	}
}
