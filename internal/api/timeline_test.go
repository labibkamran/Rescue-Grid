// Tests for the storm timeline: every published step is kept with its numbers and its flooded roads, oldest first.
// Flooded snapshots are published by hand, as in flood_test.go: testDeps has no hotspots, so rain alone floods nothing.

package api_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

func publishSteps(t *testing.T, deps api.Deps, s *api.Server, n int) {
	t.Helper()
	for range n {
		result, err := deps.Engine.Step(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		s.PublishStep(result)
	}
}

func publishFlood(t *testing.T, deps api.Deps, s *api.Server, multiplier, depth []float32) {
	t.Helper()
	snap := flood.DrySnapshot(deps.Graph.NumEdges(), time.Time{})
	snap.Multiplier, snap.DepthCM = multiplier, depth
	deps.Flood.Publish(snap)
	s.PublishStep(sim.StepResult{Flood: sim.FloodStatus{Mode: sim.Replay, Label: "2022"}})
}

func TestTimelineKeepsEveryPublishedStep(t *testing.T) {
	deps := testDeps(t)
	s := api.New(deps)
	publishFlood(t, deps, s, []float32{5, 5, flood.Closed()}, []float32{30, 30, 60})
	publishFlood(t, deps, s, []float32{1, 1, 1}, []float32{0, 0, 0})
	var tl api.TimelineResponse

	code := get(t, s, "/api/timeline", &tl)

	got := stepRoads(tl.Entries)
	if code != http.StatusOK || !reflect.DeepEqual(got, [][3]int{{0, 1, 1}, {1, 0, 0}}) || tl.Entries[0].Mode != sim.Replay {
		t.Errorf("GET /api/timeline = %d, steps [step slow closed] %v, want [[0 1 1] [1 0 0]] in replay mode", code, got)
	}
}

func TestTimelineRoadsRedrawAStepsFlood(t *testing.T) {
	deps := testDeps(t)
	s := api.New(deps)
	publishFlood(t, deps, s, []float32{5, 5, flood.Closed()}, []float32{30, 30, 60})
	publishFlood(t, deps, s, []float32{1, 1, 1}, []float32{0, 0, 0})
	var roads api.FloodResponse

	code := get(t, s, "/api/timeline/0/roads", &roads)

	if code != http.StatusOK || roads.Version != 1 || roads.SlowRoads != 1 || roads.ClosedRoads != 1 || len(roads.Roads.Features) != 2 {
		t.Errorf("GET /api/timeline/0/roads = %d %+v, want flood version 1 with one slow and one closed road", code, roads)
	}
}

func TestTimelineRoadsOfAStepNotHeld(t *testing.T) {
	tests := []struct{ name, url string }{
		{"step not recorded", "/api/timeline/5/roads"},
		{"not a step number", "/api/timeline/x/roads"},
	}
	s := api.New(testDeps(t))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code := get(t, s, tt.url, nil); code != http.StatusNotFound {
				t.Errorf("GET %s = %d, want 404", tt.url, code)
			}
		})
	}
}

func TestTimelineDropsTheOldestStepsPastItsLimit(t *testing.T) {
	deps := testDeps(t)
	s := api.New(deps)
	publishSteps(t, deps, s, api.TimelineLimit+3)
	var tl api.TimelineResponse

	get(t, s, "/api/timeline", &tl)

	if len(tl.Entries) != api.TimelineLimit || tl.Entries[0].Step != 3 {
		t.Errorf("%d entries from step %d, want the last %d from step 3", len(tl.Entries), tl.Entries[0].Step, api.TimelineLimit)
	}
}

func stepRoads(entries []api.TimelineEntry) [][3]int {
	out := [][3]int{}
	for _, e := range entries {
		out = append(out, [3]int{e.Step, e.SlowRoads, e.ClosedRoads})
	}
	return out
}
