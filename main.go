package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// ParseURLList reads one URL per line, skipping blanks and # comments.
func ParseURLList(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var urls []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}

func validURL(raw string) bool {
	return strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://")
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("retryget", flag.ContinueOnError)
	fs.SetOutput(stderr)
	attempts := fs.Int("attempts", 4, "maximum GET attempts per URL")
	base := fs.Duration("base-delay", 250*time.Millisecond, "delay before the first retry")
	maxDelay := fs.Duration("max-delay", 4*time.Second, "upper bound for any backoff")
	jitter := fs.Float64("jitter", 0.2, "symmetric jitter fraction, 0 disables it")
	timeout := fs.Duration("timeout", 10*time.Second, "per-request timeout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintln(stderr, "usage: retryget [flags] urls.txt")
		return 2
	}

	policy := DefaultPolicy()
	policy.Attempts = *attempts
	policy.BaseDelay = *base
	policy.MaxDelay = *maxDelay
	policy.Jitter = *jitter
	if err := policy.Validate(); err != nil {
		fmt.Fprintf(stderr, "retryget: %v\n", err)
		return 2
	}

	file, err := os.Open(rest[0])
	if err != nil {
		fmt.Fprintf(stderr, "retryget: %v\n", err)
		return 2
	}
	defer file.Close()

	urls, err := ParseURLList(file)
	if err != nil {
		fmt.Fprintf(stderr, "retryget: %v\n", err)
		return 2
	}

	client := &http.Client{Timeout: *timeout}
	failures := 0
	for _, url := range urls {
		if !validURL(url) {
			fmt.Fprintf(stdout, "fail %s error=unsupported scheme\n", url)
			failures++
			continue
		}
		res := policy.Fetch(client, url)
		if res.OK() {
			fmt.Fprintf(stdout, "ok   %s status=%d attempts=%d bytes=%d\n", res.URL, res.Status, res.Attempts, res.Bytes)
			continue
		}
		failures++
		fmt.Fprintf(stdout, "fail %s attempts=%d error=%v\n", res.URL, res.Attempts, res.Err)
	}
	fmt.Fprintf(stdout, "done: %d urls, %d failed\n", len(urls), failures)
	if failures > 0 {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
