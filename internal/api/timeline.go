// Storm timeline: PublishStep records every scenario step so the page can scrub back through a storm, including one
// opened after it began. GET /api/timeline lists each step's numbers (flood source and version, slow and closed roads,
// calls waiting, units sent and busy), oldest first; GET /api/timeline/{step}/roads redraws that step's flooded roads
// in the GET /api/flood shape. A step keeps its roads as vertex pairs, 8 bytes a road, about 40 kB at a 2022-sized
// peak, and the TimelineLimit most recent steps are kept (30 simulated days), so the timeline stays under 30 MB.

package api

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

const TimelineLimit = 720

type TimelineEntry struct {
	Step         int       `json:"step"`
	SimTime      time.Time `json:"simTime"`
	Mode         sim.Mode  `json:"mode"`
	Label        string    `json:"label"`
	RainHour     int       `json:"rainHour"`
	FloodVersion uint64    `json:"floodVersion"`
	At           time.Time `json:"at"`
	SlowRoads    int       `json:"slowRoads"`
	ClosedRoads  int       `json:"closedRoads"`
	Waiting      int       `json:"waiting"`
	Sent         int       `json:"sent"`
	BusyUnits    int       `json:"busyUnits"`
}

type TimelineResponse struct {
	Entries []TimelineEntry `json:"entries"`
}

type timelineStep struct {
	entry        TimelineEntry
	slow, closed [][2]int32
}

type timeline struct {
	mu    sync.Mutex
	steps []timelineStep
	next  int
}

func (s *Server) recordStep(result sim.StepResult) {
	snap := s.deps.Flood.Load()
	slow, closed := floodedRoads(s.deps.Graph, snap)
	entry := TimelineEntry{
		SimTime: result.SimTime, Mode: result.Flood.Mode, Label: result.Flood.Label, RainHour: result.Flood.Hour,
		FloodVersion: snap.Version, At: snap.At, SlowRoads: len(slow), ClosedRoads: len(closed),
		Waiting: s.deps.Triage.Len(), BusyUnits: busyUnits(s.deps.Fleet.Units()),
	}
	if result.Round != nil {
		entry.Sent = len(result.Round.Assignments)
	}
	t := &s.timeline
	t.mu.Lock()
	defer t.mu.Unlock()
	entry.Step = t.next
	t.next++
	t.steps = append(t.steps, timelineStep{entry: entry, slow: slow, closed: closed})
	if len(t.steps) > TimelineLimit {
		t.steps = append(t.steps[:0], t.steps[len(t.steps)-TimelineLimit:]...)
	}
}

func busyUnits(units []sim.UnitView) int {
	busy := 0
	for _, u := range units {
		if u.Status != sim.Idle {
			busy++
		}
	}
	return busy
}

func (s *Server) handleTimeline(w http.ResponseWriter, _ *http.Request) {
	t := &s.timeline
	t.mu.Lock()
	entries := make([]TimelineEntry, len(t.steps))
	for i, st := range t.steps {
		entries[i] = st.entry
	}
	t.mu.Unlock()
	writeJSON(w, http.StatusOK, TimelineResponse{Entries: entries})
}

func (s *Server) handleTimelineRoads(w http.ResponseWriter, r *http.Request) {
	step, err := strconv.Atoi(r.PathValue("step"))
	st, ok := s.timeline.at(step)
	if err != nil || !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("no recorded step %q", r.PathValue("step")))
		return
	}
	writeJSON(w, http.StatusOK, FloodResponse{
		Version: st.entry.FloodVersion, At: st.entry.At, SlowRoads: len(st.slow), ClosedRoads: len(st.closed),
		Roads: roadsLayer(s.deps.Graph, st.slow, st.closed),
	})
}

func (t *timeline) at(step int) (timelineStep, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.steps) == 0 {
		return timelineStep{}, false
	}
	i := step - t.steps[0].entry.Step
	if i < 0 || i >= len(t.steps) {
		return timelineStep{}, false
	}
	return t.steps[i], true
}
