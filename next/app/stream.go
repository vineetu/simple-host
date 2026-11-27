package app

import (
	"io"
	"net/http"
	"time"
)

// streaming is the client for an answer that arrives bit by bit (an AI
// app's streamed reply): no total time, but the headers must come within
// header and the body may never go quiet for longer than idle. The caller's
// context deadline bounds the whole call. Like HTTP, it may reach any
// address.
func streaming(header, idle time.Duration) *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = header
	return &http.Client{Transport: idleTransport{t, idle}}
}

type idleTransport struct {
	next http.RoundTripper
	idle time.Duration
}

func (t idleTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	res, err := t.next.RoundTrip(r)
	if err != nil {
		return res, err
	}
	b := &idleBody{ReadCloser: res.Body, idle: t.idle}
	b.timer = time.AfterFunc(t.idle, func() { res.Body.Close() })
	res.Body = b
	return res, nil
}

// idleBody closes the body when no byte has come for idle, which ends a
// waiting Read with an error.
type idleBody struct {
	io.ReadCloser
	idle  time.Duration
	timer *time.Timer
}

func (b *idleBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.timer.Reset(b.idle)
	return n, err
}

func (b *idleBody) Close() error {
	b.timer.Stop()
	return b.ReadCloser.Close()
}
