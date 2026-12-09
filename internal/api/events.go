// Live updates as Server-Sent Events on GET /api/events (project document, API: "live updates use Server-Sent
// Events"). Publish encodes a body once and hands it to every open stream without blocking: each stream has a small
// buffer, and an event that does not fit is dropped for that stream, so one slow browser never stalls the scenario
// loop. Events carry whole state (a flood version, a route), so a dropped one is repaired by the next. A comment
// line every heartbeatInterval keeps idle connections open through proxies and detects closed tabs.

package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

const (
	streamBuffer      = 16
	heartbeatInterval = 15 * time.Second
)

type event struct {
	name string
	data []byte
}

type hub struct {
	mu      sync.Mutex
	streams map[chan event]struct{}
}

func newHub() *hub {
	return &hub{streams: make(map[chan event]struct{})}
}

func (h *hub) subscribe() (<-chan event, func()) {
	ch := make(chan event, streamBuffer)
	h.mu.Lock()
	h.streams[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.streams, ch)
		h.mu.Unlock()
	}
}

func (h *hub) publish(ev event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.streams {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (s *Server) Publish(name string, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode %s event: %w", name, err)
	}
	s.events.publish(event{name: name, data: data})
	return nil
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	stream, unsubscribe := s.events.subscribe()
	defer unsubscribe()
	heartbeat := time.NewTicker(heartbeatInterval)
	defer heartbeat.Stop()
	if !send(rc, w, ": connected\n\n") {
		return
	}
	for {
		var msg string
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			msg = ": heartbeat\n\n"
		case ev := <-stream:
			msg = fmt.Sprintf("event: %s\ndata: %s\n\n", ev.name, ev.data)
		}
		if !send(rc, w, msg) {
			return
		}
	}
}

func send(rc *http.ResponseController, w http.ResponseWriter, msg string) bool {
	if _, err := fmt.Fprint(w, msg); err != nil {
		return false
	}
	if err := rc.Flush(); err != nil {
		slog.Warn("flush event stream", "err", err)
		return false
	}
	return true
}
