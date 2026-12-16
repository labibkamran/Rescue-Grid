// GET /api/route/trace returns a search as its ordered extract and improve events for the visualizer (project
// document, API and Algorithm visualizer). It takes the same from, to, algo and vehicle as GET /api/route plus
// maxSteps, default defaultTraceSteps and at most maxTraceSteps: each step costs about 70 bytes of JSON, so the cap
// keeps a response near 14 MB. A trace cut at the cap says so, and its path, travel time and counters still come from
// the whole search. Steps carry coordinates so the browser can draw them without a vertex table.

package api

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const (
	defaultTraceSteps = 20000
	maxTraceSteps     = 200000
)

type TraceStep struct {
	Kind     route.StepKind `json:"kind"`
	Vertex   int32          `json:"vertex"`
	Lat      float64        `json:"lat"`
	Lon      float64        `json:"lon"`
	Key      float64        `json:"key"`
	HeapSize int            `json:"heapSize"`
}

type TraceResponse struct {
	RouteResponse
	Steps     []TraceStep `json:"steps"`
	Truncated bool        `json:"truncated"`
	Relaxed   int         `json:"relaxed"`
}

func (s *Server) handleTrace(w http.ResponseWriter, r *http.Request) {
	from, to, err := s.snapPair(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	maxSteps, err := parseMaxSteps(r.URL.Query().Get("maxSteps"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	q, weight, err := s.newSearch(r, cmp.Or(r.URL.Query().Get("algo"), "astar"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var trace *route.Trace
	switch q.algo {
	case "astar":
		trace = s.astar.Trace(from, to, weight, maxSteps)
	case "dijkstra":
		trace = route.TraceDijkstra(s.deps.Graph, from, to, weight, maxSteps)
	case "alt":
		trace = s.alt().Trace(from, to, weight, maxSteps)
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("algo must be dijkstra, astar or alt, got %q", q.algo))
		return
	}
	q.tree = trace.Tree
	vertices, edges, ok := q.tree.PathTo(to)
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("no open road connects these points"))
		return
	}
	writeJSON(w, http.StatusOK, TraceResponse{
		RouteResponse: s.routeResponse(q, vertices, edges), Steps: s.traceSteps(trace.Steps),
		Truncated: trace.Truncated, Relaxed: trace.Tree.Relaxed,
	})
}

func parseMaxSteps(raw string) (int, error) {
	if raw == "" {
		return defaultTraceSteps, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxTraceSteps {
		return 0, fmt.Errorf("maxSteps must be a whole number from 1 to %d, got %q", maxTraceSteps, raw)
	}
	return n, nil
}

func (s *Server) traceSteps(steps []route.Step) []TraceStep {
	out := make([]TraceStep, len(steps))
	for i, st := range steps {
		out[i] = TraceStep{
			Kind: st.Kind, Vertex: st.Vertex, Lat: s.deps.Graph.Lat[st.Vertex], Lon: s.deps.Graph.Lon[st.Vertex],
			Key: st.Key, HeapSize: st.HeapSize,
		}
	}
	return out
}
