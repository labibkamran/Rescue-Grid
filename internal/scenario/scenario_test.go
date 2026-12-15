// Tests for running a scenario on the two-vertex worldtest road with a frozen clock and seed 1. With bases at both
// ends every call has a unit on the spot. With both bases at one end the far end is not a corridor vertex, so a call
// there is estimated at 6 km of access each way, and seed 1's two-person call is worth less than that trip until it
// has aged one hour; the unit then drives the 400 s road.

package scenario_test

import (
	"context"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/scenario"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/world"
	"github.com/labibkamran/Rescue-Grid/internal/world/worldtest"
)

var (
	basesAtOneEnd = []facility.Facility{
		{ID: 0, Kind: facility.Hospital, Name: "hospital", Lat: 24.90, Lon: 67.05, Capacity: 500},
		{ID: 1, Kind: facility.Camp, Name: "camp", Lat: 24.90, Lon: 67.05, Capacity: 500},
	}
	tinyCamp = []facility.Facility{
		{ID: 0, Kind: facility.Hospital, Name: "hospital", Lat: 24.90, Lon: 67.05, Capacity: 500},
		{ID: 1, Kind: facility.Camp, Name: "camp", Lat: 24.86, Lon: 67.01, Capacity: 1},
	}
)

func loadWorld(t *testing.T, fs []facility.Facility) *world.World {
	t.Helper()
	start := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	w, err := world.Load(worldtest.WriteDir(t, fs), world.Options{Seed: 1, Clock: func() time.Time { return start }})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func runStorm(t *testing.T, fs []facility.Facility, peak float64, m sim.Method) scenario.Report {
	t.Helper()
	opts := scenario.Options{Spec: scenario.Storm("storm", peak), Method: m, Routes: 3, Seed: 1}
	rep, err := scenario.Run(context.Background(), loadWorld(t, fs), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return rep
}

func TestRunStepsOnceForEveryHourOfRain(t *testing.T) {
	rep := runStorm(t, worldtest.Bases, 40, sim.MethodLP)

	if rep.Hours != 18 || rep.Scenario != "storm" || rep.Method != sim.MethodLP {
		t.Errorf("report = %+v, want 18 hours of storm with LP", rep)
	}
}

func TestRunCountsCallsLeftWaitingWithNoRoomForThem(t *testing.T) {
	rep := runStorm(t, tinyCamp, 0, sim.MethodLP)

	if rep.Waiting == 0 || rep.Served+rep.Waiting != rep.Calls {
		t.Errorf("calls %d, served %d, waiting %d; want some waiting and every call counted once",
			rep.Calls, rep.Served, rep.Waiting)
	}
}

func TestRunMeasuresResponseFromCallToArrival(t *testing.T) {
	tests := []struct {
		name      string
		bases     []facility.Facility
		wantWorst time.Duration
	}{
		{"a unit at every vertex responds at once", worldtest.Bases, 0},
		{"a call waits an hour to age, then the unit drives the road", basesAtOneEnd, time.Hour + 400*time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := runStorm(t, tt.bases, 0, sim.MethodLP)

			if rep.Served == 0 || rep.WorstResponse != tt.wantWorst || rep.AvgResponse > rep.WorstResponse {
				t.Errorf("served %d, avg %v, worst %v; want worst %v", rep.Served, rep.AvgResponse, rep.WorstResponse, tt.wantWorst)
			}
		})
	}
}

func TestRunCountsReroutesOnlyWhenTheFloodChanges(t *testing.T) {
	tests := []struct {
		name         string
		peak         float64
		wantRerouted bool
	}{
		{"no rain", 0, false},
		{"40 mm/h storm", 40, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := runStorm(t, worldtest.Bases, tt.peak, sim.MethodLP)

			if rerouted := rep.Reroutes > 0; rerouted != tt.wantRerouted {
				t.Errorf("reroutes = %d, want any: %v", rep.Reroutes, tt.wantRerouted)
			}
		})
	}
}

func TestRunIsReproducibleFromTheSeed(t *testing.T) {
	first := runStorm(t, basesAtOneEnd, 40, sim.MethodLP)
	second := runStorm(t, basesAtOneEnd, 40, sim.MethodLP)

	if first != second {
		t.Errorf("runs differ:\n%+v\n%+v", first, second)
	}
}

func TestRunScoresLPAtLeastAsHighAsGreedy(t *testing.T) {
	rep := runStorm(t, basesAtOneEnd, 40, sim.MethodLP)

	if rep.Objective < rep.GreedyObjective || rep.GapPct() < 0 {
		t.Errorf("LP %v, greedy %v, gap %v%%; want LP at least greedy", rep.Objective, rep.GreedyObjective, rep.GapPct())
	}
}

func TestRunRejectsAnUnknownReplay(t *testing.T) {
	opts := scenario.Options{Spec: scenario.Replay("1999"), Method: sim.MethodLP, Seed: 1}

	_, err := scenario.Run(context.Background(), loadWorld(t, worldtest.Bases), opts)

	if err == nil {
		t.Error("Run with an unknown replay succeeded, want an error")
	}
}

func TestGapPct(t *testing.T) {
	tests := []struct {
		name string
		rep  scenario.Report
		want float64
	}{
		{"LP ten percent above greedy", scenario.Report{Objective: 110, GreedyObjective: 100}, 10},
		{"same score", scenario.Report{Objective: 50, GreedyObjective: 50}, 0},
		{"no rounds", scenario.Report{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rep.GapPct(); got < tt.want-1e-9 || got > tt.want+1e-9 {
				t.Errorf("GapPct = %v, want %v", got, tt.want)
			}
		})
	}
}
