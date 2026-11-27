package app

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestStreaming is the client for streamed answers: a reply that keeps
// coming outlasts the idle time, and one that goes quiet is cut off.
func TestStreaming(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gap := 40 * time.Millisecond
		if r.URL.Path == "/quiet" {
			gap = 400 * time.Millisecond
		}
		for i := 0; i < 5; i++ {
			w.Write([]byte("x"))
			w.(http.Flusher).Flush()
			time.Sleep(gap)
		}
	}))
	defer srv.Close()
	c := streaming(time.Second, 150*time.Millisecond)
	read := func(path string) (string, error) {
		res, err := c.Get(srv.URL + path)
		if err != nil {
			return "", err
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		return string(b), err
	}
	if b, err := read("/steady"); err != nil || b != "xxxxx" {
		t.Fatalf("steady: %q %v", b, err)
	}
	if b, err := read("/quiet"); err == nil {
		t.Fatalf("quiet: %q, want an error", b)
	}
}
