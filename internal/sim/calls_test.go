// Tests for the synthetic call generator on the engine test square (4 vertices, 4 edges): reproducibility from the
// seed, call rates, and calls drawn to flooded roads.

package sim_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

func square(t *testing.T) *graph.Graph {
	t.Helper()
	g, err := graph.Build(
		[]graph.Vertex{{Lat: 24.90, Lon: 67.00}, {Lat: 24.90, Lon: 67.01}, {Lat: 24.90, Lon: 67.02}, {Lat: 24.91, Lon: 67.01}},
		[]graph.Edge{{From: 0, To: 1}, {From: 1, To: 2}, {From: 0, To: 3}, {From: 3, To: 2}})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func generate(cg *sim.CallGenerator, snap *flood.Snapshot, hours int) []triage.Call {
	var calls []triage.Call
	for h := range hours {
		calls = append(calls, cg.Next(snap, t0.Add(time.Duration(h)*time.Hour))...)
	}
	return calls
}

func TestSameSeedGivesSameCalls(t *testing.T) {
	g := square(t)
	cfg := sim.CallConfig{Seed: 42, DryPerHour: 4}
	dry := flood.DrySnapshot(g.NumEdges(), t0)

	first, second := generate(sim.NewCallGenerator(g, cfg), dry, 20), generate(sim.NewCallGenerator(g, cfg), dry, 20)

	if len(first) == 0 || !reflect.DeepEqual(first, second) {
		t.Errorf("two runs with seed 42 gave %d and %d calls or different calls", len(first), len(second))
	}
}

func TestDryCityCallsArriveAtTheDryRate(t *testing.T) {
	g := square(t)
	dry := flood.DrySnapshot(g.NumEdges(), t0)

	calls := generate(sim.NewCallGenerator(g, sim.CallConfig{Seed: 1, DryPerHour: 3, FloodPerHour: 50}), dry, 400)

	if mean := float64(len(calls)) / 400; mean < 2.7 || mean > 3.3 || maxDepth(calls) != 0 || !peopleInRange(calls) {
		t.Errorf("mean %.2f calls per hour, max depth %v; want about 3 per hour, all dry, 1 to 10 people", mean, maxDepth(calls))
	}
}

func TestFloodedRoadsDrawMostCalls(t *testing.T) {
	g := square(t)
	snap := flood.DrySnapshot(g.NumEdges(), t0)
	snap.Multiplier[0], snap.DepthCM[0] = 5, 40

	calls := generate(sim.NewCallGenerator(g, sim.CallConfig{Seed: 2, DryPerHour: 5}), snap, 200)

	if share := shareAtDepth(calls, 40); share < 0.75 || share > 0.85 {
		t.Errorf("%.2f of calls came from the flooded road, want about 0.8", share)
	}
}

func maxDepth(calls []triage.Call) float64 {
	deepest := 0.0
	for _, c := range calls {
		deepest = max(deepest, c.DepthCM)
	}
	return deepest
}

func peopleInRange(calls []triage.Call) bool {
	for _, c := range calls {
		if c.People < 1 || c.People > 10 {
			return false
		}
	}
	return true
}

func shareAtDepth(calls []triage.Call, depth float64) float64 {
	at := 0
	for _, c := range calls {
		if c.DepthCM == depth && c.Vertex == 0 {
			at++
		}
	}
	return float64(at) / float64(len(calls))
}
