package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseURLListSkipsCommentsAndBlanks(t *testing.T) {
	input := "# endpoints\n\nhttps://host.test/one\n  https://host.test/two  \n"
	urls, err := ParseURLList(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 2 {
		t.Fatalf("got %d urls", len(urls))
	}
	if urls[0] != "https://host.test/one" || urls[1] != "https://host.test/two" {
		t.Fatalf("unexpected %v", urls)
	}
}

func TestRunReportsFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/ok") {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	dir := t.TempDir()
	list := filepath.Join(dir, "urls.txt")
	content := srv.URL + "/ok\n" + srv.URL + "/boom\n"
	if err := os.WriteFile(list, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	code := run([]string{"--attempts", "2", "--base-delay", "1ms", "--max-delay", "2ms", "--jitter", "0", list}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit = %d, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "ok   ") || !strings.Contains(out.String(), "done: 2 urls, 1 failed") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}

func TestRunRejectsMissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{filepath.Join(t.TempDir(), "absent.txt")}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

func TestValidURL(t *testing.T) {
	if !validURL("https://host.test/x") || validURL("ftp://host.test/x") {
		t.Fatal("scheme check is wrong")
	}
}
