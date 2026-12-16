// Dispatch and the fleet (project document, API). POST /api/dispatch?method=lp|greedy (lp when left out) runs one
// round now on the waiting calls and makes that method the one later scenario steps use. The response carries the
// assignments, the objective beside greedy's on the same input, the simplex pivots and solves and the runtime; it is
// 503 until the corridor matrix is first built. GET /api/units lists every unit with its position, status and the
// rest of its current leg; a busy unit the water has cut off is marked stuck and has no leg time.
//
// Events: each unit sent sends an "assignment" event and then a "unit_move" event with the unit's new state, and
// after each scenario step every unit that moved sends a "unit_move" event, so the map follows units without polling.
// A round that sent anyone ends with an "occupancy" event mapping every facility id to the people it holds, the same
// count GET /api/facilities reports as occupied, so capacity bars fill as units are sent. Every round, manual or
// from a scenario step, then ends with a "round" event carrying the same body as POST /api/dispatch, so the page can
// keep a running LP-against-greedy total.

package api

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

type DispatchResponse struct {
	Method          sim.Method            `json:"method"`
	Assignments     []dispatch.Assignment `json:"assignments"`
	Objective       float64               `json:"objective"`
	GreedyObjective float64               `json:"greedyObjective"`
	Pivots          int                   `json:"pivots"`
	Solves          int                   `json:"solves"`
	RuntimeMs       float64               `json:"runtimeMs"`
	Unserved        int                   `json:"unserved"`
}

type UnitResponse struct {
	ID         int            `json:"id"`
	Kind       string         `json:"kind"`
	Capacity   int            `json:"capacity"`
	Status     sim.UnitStatus `json:"status"`
	Lat        float64        `json:"lat"`
	Lon        float64        `json:"lon"`
	CallID     int            `json:"callId"`
	FacilityID int            `json:"facilityId"`
	Stuck      bool           `json:"stuck"`
	LegSec     float64        `json:"legSec"`
	Path       Geometry       `json:"path"`
}

func (s *Server) handleDispatch(w http.ResponseWriter, r *http.Request) {
	m, err := sim.ParseMethod(cmp.Or(r.URL.Query().Get("method"), string(sim.MethodLP)))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	res, err := s.deps.Engine.Dispatch(r.Context(), m)
	if errors.Is(err, sim.ErrCorridorNotReady) {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("dispatch round: %w", err))
		return
	}
	s.publishRound(res)
	writeJSON(w, http.StatusOK, dispatchResponse(res))
}

func dispatchResponse(res sim.RoundResult) DispatchResponse {
	return DispatchResponse{
		Method: res.Method, Assignments: append([]dispatch.Assignment{}, res.Assignments...), Objective: res.Objective,
		GreedyObjective: res.GreedyObjective, Pivots: res.Pivots, Solves: res.Solves,
		RuntimeMs: float64(res.Runtime.Microseconds()) / 1000, Unserved: len(res.Unserved),
	}
}

func (s *Server) handleUnits(w http.ResponseWriter, _ *http.Request) {
	units := s.deps.Fleet.Units()
	out := make([]UnitResponse, len(units))
	for i, u := range units {
		out[i] = s.unitResponse(u)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) unitResponse(u sim.UnitView) UnitResponse {
	busy := u.Status != sim.Idle
	out := UnitResponse{
		ID: u.ID, Kind: u.Kind, Capacity: u.Capacity, Status: u.Status, Lat: s.deps.Graph.Lat[u.Vertex],
		Lon: s.deps.Graph.Lon[u.Vertex], CallID: u.CallID, FacilityID: u.FacilityID, Stuck: busy && !u.Leg.Reachable,
		Path: pathLine(s.deps.Graph, u.Leg.Vertices),
	}
	if busy && u.Leg.Reachable {
		out.LegSec = u.Leg.CostSec
	}
	return out
}

func (s *Server) publishRound(res sim.RoundResult) {
	units := s.deps.Fleet.Units()
	for _, a := range res.Assignments {
		if err := s.Publish("assignment", a); err != nil {
			slog.Warn("publish assignment event", "unit", a.UnitID, "err", err)
		}
		if i := slices.IndexFunc(units, func(u sim.UnitView) bool { return u.ID == a.UnitID }); i >= 0 {
			s.publishUnit(units[i])
		}
	}
	if len(res.Assignments) > 0 {
		if err := s.Publish("occupancy", s.deps.Fleet.Occupancy()); err != nil {
			slog.Warn("publish occupancy event", "err", err)
		}
	}
	if err := s.Publish("round", dispatchResponse(res)); err != nil {
		slog.Warn("publish round event", "err", err)
	}
}

func (s *Server) publishUnit(u sim.UnitView) {
	if err := s.Publish("unit_move", s.unitResponse(u)); err != nil {
		slog.Warn("publish unit_move event", "unit", u.ID, "err", err)
	}
}
