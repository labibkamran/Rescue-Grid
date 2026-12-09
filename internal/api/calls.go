// Call endpoints (project document, API). GET /api/calls lists waiting calls in triage order, most urgent first and
// earlier calls first on equal scores, sorted with the algorithm named by ?sort= (default merge, the stable
// production choice) and timed, so the panel doubles as a sorting comparison. POST /api/calls adds a call by hand:
// the body is untrusted JSON, capped and strictly decoded, and the location must lie within maxSnapM of a road. A
// new call is stamped with the scenario clock and announced as a "call" event.

package api

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/sorting"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

const maxCallBody = 4 << 10

type CallsResponse struct {
	Sort   string        `json:"sort"`
	SortMs float64       `json:"sortMs"`
	Calls  []triage.Call `json:"calls"`
}

type NewCallRequest struct {
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	People  int     `json:"people"`
	Medical bool    `json:"medical"`
	DepthCM float64 `json:"depthCM"`
}

func triageOrder(a, b triage.Call) int {
	if c := cmp.Compare(b.Score, a.Score); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}

func (s *Server) handleCalls(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("sort")
	if name == "" {
		name = "merge"
	}
	sort, err := sorting.ByName[triage.Call](name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	calls := s.deps.Triage.Waiting()
	start := time.Now()
	sort(calls, triageOrder)
	writeJSON(w, http.StatusOK, CallsResponse{Sort: name, SortMs: milliseconds(time.Since(start)), Calls: calls})
}

func (s *Server) handleAddCall(w http.ResponseWriter, r *http.Request) {
	var req NewCallRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCallBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("call body: %w", err))
		return
	}
	vertex, err := s.snapPoint(geo.Point{Lat: req.Lat, Lon: req.Lon})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	call := triage.Call{
		Vertex: vertex, Lat: s.deps.Graph.Lat[vertex], Lon: s.deps.Graph.Lon[vertex],
		People: req.People, Medical: req.Medical, DepthCM: req.DepthCM, CreatedAt: s.deps.Engine.SimTime(),
	}
	added, err := s.deps.Triage.Add(call, call.CreatedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.publishCall(added)
	writeJSON(w, http.StatusCreated, added)
}
