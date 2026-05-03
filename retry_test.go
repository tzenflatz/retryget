package main

import (
	"math/rand"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testPolicy(attempts int) RetryPolicy {
	p := DefaultPolicy()
	p.Attempts = attempts
	p.Rand = rand.New(rand.NewSource(7))
	p.Sleep = func(time.Duration) {}
	return p
}

func TestBackoffGrowsAndCaps(t *testing.T) {
	p := testPolicy(6)
	p.Jitter = 0
	want := []time.Duration{
		250 * time.Millisecond,
		500 * time.Millisecond,
		time.Second,
		2 * time.Second,
		4 * time.Second,
		4 * time.Second,
	}
	for i, w := range want {
		if got := p.Backoff(i); got != w {
			t.Fatalf("Backoff(%d) = %s, want %s", i, got, w)
		}
	}
}

func TestValidateRejectsBadPolicy(t *testing.T) {
	p := testPolicy(0)
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for zero attempts")
	}
	p = testPolicy(2)
	p.MaxDelay = time.Millisecond
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for short max delay")
	}
	p = testPolicy(2)
	p.Jitter = 1.5
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for jitter above one")
	}
}

func TestRetryableStatus(t *testing.T) {
	cases := map[int]bool{200: false, 404: false, 408: true, 429: true, 500: true, 503: true}
	for code, want := range cases {
		if got := RetryableStatus(code); got != want {
			t.Fatalf("RetryableStatus(%d) = %v, want %v", code, got, want)
		}
	}
}

func TestFetchRetriesUntilSuccess(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("payload"))
	}))
	defer srv.Close()

	p := testPolicy(4)
	res := p.Fetch(srv.Client(), srv.URL)
	if !res.OK() {
		t.Fatalf("expected success, got %+v", res)
	}
	if res.Attempts != 3 {
		t.Fatalf("attempts = %d, want 3", res.Attempts)
	}
	if res.Bytes != int64(len("payload")) {
		t.Fatalf("bytes = %d", res.Bytes)
	}
}

func TestFetchStopsOnClientError(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	p := testPolicy(4)
	res := p.Fetch(srv.Client(), srv.URL)
	if res.OK() || res.Err == nil {
		t.Fatalf("expected failure, got %+v", res)
	}
	if hits != 1 {
		t.Fatalf("hits = %d, want 1", hits)
	}
}

func TestFetchGivesUpAfterAttempts(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	p := testPolicy(3)
	res := p.Fetch(srv.Client(), srv.URL)
	if res.Err == nil {
		t.Fatal("expected error")
	}
	if hits != 3 || res.Attempts != 3 {
		t.Fatalf("hits = %d attempts = %d, want 3/3", hits, res.Attempts)
	}
}
