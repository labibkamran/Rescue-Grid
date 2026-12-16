// Tracked routes are the active evacuation routes the scenario loop keeps valid as the flood changes (project
// document, section 5). POST /api/routes starts tracking a route given by the same from, to and vehicle query
// parameters as GET /api/route; GET lists them and DELETE stops one. After each scenario step PublishStep sends a
// "flood" event with the new flood status, a "call" event per new call, the fleet's "unit_move" and "assignment"
// events (see dispatch.go) and one "route" event per recomputed route, which is how the map redraws without polling. maxTrackedRoutes bounds the work one client can queue for every step; the check is a soft cap
// (two racing requests can both pass it) because it guards load, not correctness.

package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

const maxTrackedRoutes = 200

type TrackedRoute struct {
	ID            int           `json:"id"`
	Vehicle       flood.Vehicle `json:"vehicle"`
	FloodVersion  uint64        `json:"floodVersion"`
	Reachable     bool          `json:"reachable"`
	TravelTimeSec float64       `json:"travelTimeSec"`
	LengthM       float64       `json:"lengthM"`
	Path          Geometry      `json:"path"`
}

func (s *Server) trackedRoute(r reroute.Route) TrackedRoute {
	t := TrackedRoute{
		ID: r.ID, Vehicle: r.Vehicle, FloodVersion: r.FloodVersion, Reachable: r.Reachable,
		Path: pathLine(s.deps.Graph, r.Vertices),
	}
	if r.Reachable {
		t.TravelTimeSec, t.LengthM = r.CostSec, pathLengthM(s.deps.Graph, r.Edges)
	}
	return t
}

func (s *Server) handleTrack(w http.ResponseWriter, r *http.Request) {
	from, to, err := s.snapPair(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	vehicle, err := flood.ParseVehicle(r.URL.Query().Get("vehicle"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if len(s.deps.Engine.Routes()) >= maxTrackedRoutes {
		writeError(w, http.StatusConflict, fmt.Errorf("already tracking %d routes; delete one first", maxTrackedRoutes))
		return
	}
	writeJSON(w, http.StatusCreated, s.trackedRoute(s.deps.Engine.Track(from, to, vehicle)))
}

func (s *Server) handleTrackedRoutes(w http.ResponseWriter, _ *http.Request) {
	routes := s.deps.Engine.Routes()
	out := make([]TrackedRoute, len(routes))
	for i, r := range routes {
		out[i] = s.trackedRoute(r)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleUntrack(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("route id must be a number, got %q", r.PathValue("id")))
		return
	}
	if !s.deps.Engine.Untrack(id) {
		writeError(w, http.StatusNotFound, errors.New("no tracked route with that id"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) PublishStep(result sim.StepResult) {
	s.recordStep(result)
	if err := s.Publish("flood", result.Flood); err != nil {
		slog.Warn("publish flood event", "err", err)
	}
	for _, c := range result.NewCalls {
		s.publishCall(c)
	}
	for _, u := range result.Moved {
		s.publishUnit(u)
	}
	if result.Round != nil {
		s.publishRound(*result.Round)
	}
	for _, r := range result.Rerouted {
		if err := s.Publish("route", s.trackedRoute(r)); err != nil {
			slog.Warn("publish route event", "route", r.ID, "err", err)
		}
	}
}

func (s *Server) publishCall(c triage.Call) {
	if err := s.Publish("call", c); err != nil {
		slog.Warn("publish call event", "call", c.ID, "err", err)
	}
}
