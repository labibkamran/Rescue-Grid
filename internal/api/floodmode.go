// GET and POST /api/flood/mode read and switch where rain comes from: dry, a scripted storm at a chosen peak, a
// cached monsoon replay or live Open-Meteo rain (project document, Flood model). The body is untrusted JSON: it is
// capped at maxModeBody bytes, unknown fields are rejected, and the storm peak and replay name are checked by the
// driver. The new mode takes effect at the scenario's next step.

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

const maxModeBody = 4 << 10

type FloodModeRequest struct {
	Mode          sim.Mode `json:"mode"`
	PeakMMPerHour float64  `json:"peakMMPerHour"`
	Replay        string   `json:"replay"`
}

type FloodModeResponse struct {
	sim.FloodStatus
	Replays []string `json:"replays"`
}

func (s *Server) handleFloodMode(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.floodMode())
}

func (s *Server) handleSetFloodMode(w http.ResponseWriter, r *http.Request) {
	var req FloodModeRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxModeBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("mode body: %w", err))
		return
	}
	if err := s.setFloodMode(req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, s.floodMode())
}

func (s *Server) setFloodMode(req FloodModeRequest) error {
	driver := s.deps.Driver
	switch req.Mode {
	case sim.Dry:
		driver.SetDry()
	case sim.Live:
		driver.SetLive()
	case sim.Storm:
		return driver.SetStorm(req.PeakMMPerHour, time.Now())
	case sim.Replay:
		return driver.SetReplay(req.Replay)
	default:
		return fmt.Errorf("mode must be dry, storm, replay or live, got %q", req.Mode)
	}
	return nil
}

func (s *Server) floodMode() FloodModeResponse {
	return FloodModeResponse{FloodStatus: s.deps.Driver.Status(), Replays: s.deps.Driver.ReplayNames()}
}
