// GET /api/sim reads the scenario clock; POST /api/sim/start starts it and POST /api/sim/stop pauses it (project
// document, API: seed, speed and call rate in, status out). Every start field is optional and keeps its value when
// left out, so an empty body resumes. tickSec is the wall time per simulated hour. A seed or floodCallsPerHour
// restarts the synthetic call stream from that seed; the fleet keeps the stations it was given at load. The body is
// untrusted JSON: capped at maxClockBody bytes, unknown fields rejected, ranges checked by the engine.

package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

const maxClockBody = 1 << 10

type SimStartRequest struct {
	Seed              *uint64  `json:"seed"`
	TickSec           *float64 `json:"tickSec"`
	FloodCallsPerHour *float64 `json:"floodCallsPerHour"`
}

type SimStatus struct {
	Running           bool      `json:"running"`
	TickSec           float64   `json:"tickSec"`
	Seed              uint64    `json:"seed"`
	DryCallsPerHour   float64   `json:"dryCallsPerHour"`
	FloodCallsPerHour float64   `json:"floodCallsPerHour"`
	SimTime           time.Time `json:"simTime"`
}

func (s *Server) handleSimStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.simStatus())
}

func (s *Server) handleSimStart(w http.ResponseWriter, r *http.Request) {
	var req SimStartRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxClockBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, fmt.Errorf("start body: %w", err))
		return
	}
	if err := s.deps.Engine.Start(s.clockSettings(req)); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, s.simStatus())
}

func (s *Server) handleSimStop(w http.ResponseWriter, _ *http.Request) {
	s.deps.Engine.Stop()
	writeJSON(w, http.StatusOK, s.simStatus())
}

func (s *Server) clockSettings(req SimStartRequest) sim.ClockSettings {
	clock := s.deps.Engine.Clock()
	settings := sim.ClockSettings{Interval: clock.Interval}
	if req.TickSec != nil {
		settings.Interval = time.Duration(*req.TickSec * float64(time.Second))
	}
	if req.Seed == nil && req.FloodCallsPerHour == nil {
		return settings
	}
	calls := clock.Calls
	if req.Seed != nil {
		calls.Seed = *req.Seed
	}
	if req.FloodCallsPerHour != nil {
		calls.FloodPerHour = *req.FloodCallsPerHour
	}
	settings.Calls = &calls
	return settings
}

func (s *Server) simStatus() SimStatus {
	c := s.deps.Engine.Clock()
	return SimStatus{
		Running: c.Running, TickSec: c.Interval.Seconds(), Seed: c.Calls.Seed, DryCallsPerHour: c.Calls.DryPerHour,
		FloodCallsPerHour: c.Calls.FloodPerHour, SimTime: c.SimTime,
	}
}
