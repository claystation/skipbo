package server

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newLimiter(2, 3, now) // 2 per second, bursts of 3

	for i := range 3 {
		if !l.allow(now) {
			t.Fatalf("message %d of the burst refused", i)
		}
	}
	if l.allow(now) {
		t.Error("message past the burst allowed")
	}
	if l.allow(now.Add(400 * time.Millisecond)) { // 0.8 tokens
		t.Error("allowed before a whole token refilled")
	}
	if !l.allow(now.Add(500 * time.Millisecond)) { // 1 token
		t.Error("refused after a token refilled")
	}
	// Idle time never banks more than the burst.
	later := now.Add(time.Hour)
	for i := range 3 {
		if !l.allow(later) {
			t.Fatalf("message %d after idling refused", i)
		}
	}
	if l.allow(later) {
		t.Error("idle time banked more than the burst")
	}
}

func TestLimiterUnlimited(t *testing.T) {
	l := newLimiter(0, 0, time.Now())
	for range 1000 {
		if !l.allow(time.Now()) {
			t.Fatal("unlimited limiter refused a message")
		}
	}
}
