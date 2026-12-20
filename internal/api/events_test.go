// Tests for the Server-Sent Events stream, read over a real connection from httptest.Server. Streams give up after
// streamTimeout, so a lost event fails its test instead of hanging it.

package api_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
)

const streamTimeout = 10 * time.Second

func openStream(t *testing.T, srv *httptest.Server) *bufio.Reader {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), streamTimeout)
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}
	stream := bufio.NewReader(resp.Body)
	if got := readEvent(t, stream); got != ": connected\n" {
		t.Fatalf("first message = %q, want the connected comment", got)
	}
	return stream
}

func readEvent(t *testing.T, stream *bufio.Reader) string {
	t.Helper()
	var msg strings.Builder
	for {
		line, err := stream.ReadString('\n')
		if err != nil {
			t.Fatalf("read event: %v", err)
		}
		if line == "\n" {
			return msg.String()
		}
		msg.WriteString(line)
	}
}

func TestEventsStreamDeliversPublishedEventsToEverySubscriber(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	first, second := openStream(t, srv), openStream(t, srv)

	if err := s.Publish("flood", map[string]int{"version": 3}); err != nil {
		t.Fatal(err)
	}

	want := "event: flood\ndata: {\"version\":3}\n"
	if got := readEvent(t, first); got != want {
		t.Errorf("first stream got %q, want %q", got, want)
	}
	if got := readEvent(t, second); got != want {
		t.Errorf("second stream got %q, want %q", got, want)
	}
}

func TestPublishNeverBlocksOnASlowSubscriber(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)

	for range 10_000 {
		if err := s.Publish("tick", 1); err != nil {
			t.Fatal(err)
		}
	}

	if got := readEvent(t, stream); got != "event: tick\ndata: 1\n" {
		t.Errorf("stream got %q after a burst, want a tick event", got)
	}
}

func TestStreamKeepsEveryEventOfABusyStep(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)

	const busyStep = 900
	for i := range busyStep {
		if err := s.Publish("unit_move", i); err != nil {
			t.Fatal(err)
		}
	}

	for i := range busyStep {
		if got, want := readEvent(t, stream), fmt.Sprintf("event: unit_move\ndata: %d\n", i); got != want {
			t.Fatalf("event %d = %q, want %q", i, got, want)
		}
	}
}

func TestStreamThatFallsBehindIsClosedSoTheBrowserReconnects(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)
	body := strings.Repeat("x", 4096)

	for range 10_000 {
		if err := s.Publish("route", body); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := io.Copy(io.Discard, stream); err != nil {
		t.Errorf("stream that lost events stayed open: %v", err)
	}
}

func TestPublishRejectsUnencodableBody(t *testing.T) {
	s := api.New(testDeps(t))

	if err := s.Publish("bad", func() {}); err == nil {
		t.Error("Publish accepted a function body")
	}
}
