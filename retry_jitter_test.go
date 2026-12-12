package main

import (
	"math/rand"
	"testing"
	"time"
)

func TestBackoffJitterBounded(t *testing.T) {
	p := DefaultPolicy()
	p.Jitter = 0.5
	p.Rand = rand.New(rand.NewSource(99))
	for i := 0; i < 200; i++ {
		d := p.Backoff(0)
		if d < 125*time.Millisecond || d > 375*time.Millisecond {
			t.Fatalf("attempt 0 delay out of bounds: %s", d)
		}
	}
}

func TestBackoffWithoutJitterIsExact(t *testing.T) {
	p := DefaultPolicy()
	p.Jitter = 0
	if got := p.Backoff(0); got != p.BaseDelay {
		t.Fatalf("Backoff(0) = %s, want %s", got, p.BaseDelay)
	}
}
