package main

import (
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

// RetryPolicy describes how many times a GET is attempted and how long the
// client waits between attempts.
type RetryPolicy struct {
	Attempts  int
	BaseDelay time.Duration
	MaxDelay  time.Duration
	Jitter    float64
	Rand      *rand.Rand
	Sleep     func(time.Duration)
}

// DefaultPolicy mirrors the documented CLI defaults.
func DefaultPolicy() RetryPolicy {
	return RetryPolicy{
		Attempts:  4,
		BaseDelay: 250 * time.Millisecond,
		MaxDelay:  4 * time.Second,
		Jitter:    0.2,
		Rand:      rand.New(rand.NewSource(1)),
		Sleep:     time.Sleep,
	}
}

// ErrNoAttempts is returned when a policy would never issue a request.
var ErrNoAttempts = errors.New("attempts must be at least 1")

// Validate reports the first inconsistent field in the policy.
func (p RetryPolicy) Validate() error {
	if p.Attempts < 1 {
		return ErrNoAttempts
	}
	if p.BaseDelay <= 0 {
		return errors.New("base delay must be positive")
	}
	if p.MaxDelay < p.BaseDelay {
		return errors.New("max delay must not be shorter than base delay")
	}
	if p.Jitter < 0 || p.Jitter > 1 {
		return errors.New("jitter must be between 0 and 1")
	}
	return nil
}

// Backoff returns the capped exponential delay before the given zero-based
// attempt. Jitter is applied symmetrically so the delay never turns negative.
func (p RetryPolicy) Backoff(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	d := p.BaseDelay
	for i := 0; i < attempt; i++ {
		if d >= p.MaxDelay {
			break
		}
		d *= 2
	}
	if d > p.MaxDelay {
		d = p.MaxDelay
	}
	if p.Jitter > 0 && p.Rand != nil {
		spread := float64(d) * p.Jitter
		offset := (p.Rand.Float64()*2 - 1) * spread
		d = time.Duration(float64(d) + offset)
		if d < 0 {
			d = 0
		}
	}
	return d
}

// RetryableStatus reports whether an HTTP status is worth another attempt.
func RetryableStatus(code int) bool {
	switch code {
	case http.StatusRequestTimeout, http.StatusTooManyRequests:
		return true
	}
	return code >= 500 && code <= 599
}

// Result captures the outcome for a single URL.
type Result struct {
	URL      string
	Status   int
	Attempts int
	Bytes    int64
	Err      error
}

// OK reports whether the final attempt returned a 2xx response.
func (r Result) OK() bool {
	return r.Err == nil && r.Status >= 200 && r.Status < 300
}

// Get performs one GET and drains the body so the connection can be reused.
func Get(client *http.Client, url string) (int, int64, error) {
	resp, err := client.Get(url)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	n, copyErr := io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, n, copyErr
}

// Fetch retries url according to the policy and returns the last outcome.
func (p RetryPolicy) Fetch(client *http.Client, url string) Result {
	res := Result{URL: url}
	var lastErr error
	for attempt := 0; attempt < p.Attempts; attempt++ {
		status, n, err := Get(client, url)
		res.Attempts = attempt + 1
		res.Status = status
		res.Bytes = n
		if err == nil && status >= 200 && status < 300 {
			res.Err = nil
			return res
		}
		if err == nil && !RetryableStatus(status) {
			res.Err = fmt.Errorf("status %d", status)
			return res
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("status %d", status)
		}
		if attempt+1 < p.Attempts && p.Sleep != nil {
			p.Sleep(p.Backoff(attempt))
		}
	}
	res.Err = lastErr
	return res
}
