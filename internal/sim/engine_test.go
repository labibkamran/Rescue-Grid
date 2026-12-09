// Tests for the scenario engine on a square: 0 -> 1 -> 2 is the fast way (100 s per edge) and 0 -> 3 -> 2 the
// detour (300 s per edge). An underpass on 1 -> 2 closes at 20 mm, and the replay "monsoon" rains 0 then 30 mm.

package sim_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

func newEngine(t *testing.T) (*sim.Engine, *flood.Store) {
	t.Helper()
	g, err := graph.Build(
		[]graph.Vertex{{Lat: 24.90, Lon: 67.00}, {Lat: 24.90, Lon: 67.01}, {Lat: 24.90, Lon: 67.02}, {Lat: 24.91, Lon: 67.01}},
		[]graph.Edge{
			{From: 0, To: 1, LengthM: 1000, BaseTimeS: 100}, {From: 1, To: 2, LengthM: 1000, BaseTimeS: 100},
			{From: 0, To: 3, LengthM: 1500, BaseTimeS: 300}, {From: 3, To: 2, LengthM: 1500, BaseTimeS: 300},
		})
	if err != nil {
		t.Fatal(err)
	}
	underpass := flood.Hotspot{Kind: flood.Underpass, Point: geo.Point{Lat: 24.90, Lon: 67.015}, SlowAtMM: 8, CloseAtMM: 20, RadiusM: 150}
	store := flood.NewStore(flood.DrySnapshot(g.NumEdges(), t0))
	driver := sim.NewFloodDriver(sim.FloodConfig{
		Model: flood.NewModel(g, grid, []flood.Hotspot{underpass}), Store: store, Grid: grid,
		Replays: map[string]*flood.RainSeries{"monsoon": series(0, 30)},
	})
	if err := driver.SetReplay("monsoon"); err != nil {
		t.Fatal(err)
	}
	return sim.NewEngine(sim.EngineConfig{
		Driver: driver, Store: store, Planner: reroute.NewPlanner(g, reroute.Options{Workers: 2, Refresh: time.Hour}),
		Clock: func() time.Time { return t0 },
	}), store
}

func step(t *testing.T, e *sim.Engine) sim.StepResult {
	t.Helper()
	result, err := e.Step(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestStepReroutesAroundAClosedUnderpass(t *testing.T) {
	e, _ := newEngine(t)
	tracked := e.Track(0, 2, flood.Car)
	step(t, e)

	result := step(t, e)

	if len(result.Rerouted) != 1 || !slices.Equal(result.Rerouted[0].Vertices, []int32{0, 3, 2}) {
		t.Fatalf("rerouted = %+v, want route %d moved onto the detour 0 3 2", result.Rerouted, tracked.ID)
	}
	if got := e.Routes()[0]; got.FloodVersion != 2 || got.CostSec != 600*1.5 {
		t.Errorf("tracked route = version %d cost %v, want version 2 cost 900 (detour in 30 mm of rain)", got.FloodVersion, got.CostSec)
	}
}

func TestStepLeavesRoutesOnUnchangedRoadsAlone(t *testing.T) {
	e, _ := newEngine(t)
	e.Track(0, 2, flood.Car)

	result := step(t, e)

	if len(result.Rerouted) != 0 || result.Flood.Version != 1 || result.Flood.Mode != sim.Replay {
		t.Errorf("first dry step = %+v, want flood version 1 in replay mode and nothing rerouted", result)
	}
}

func TestTrackAndUntrack(t *testing.T) {
	e, _ := newEngine(t)
	first := e.Track(0, 2, flood.Car)
	second := e.Track(3, 2, flood.Boat)

	removed, removedAgain := e.Untrack(first.ID), e.Untrack(first.ID)

	routes := e.Routes()
	if !removed || removedAgain || len(routes) != 1 || routes[0].ID != second.ID || routes[0].CostSec != 300 {
		t.Errorf("untrack = %v then %v, routes %+v; want only route %d (300 s) left", removed, removedAgain, routes, second.ID)
	}
}

func TestRunStepsUntilCancelled(t *testing.T) {
	e, store := newEngine(t)
	ctx, cancel := context.WithCancel(context.Background())
	steps := 0

	e.Run(ctx, time.Millisecond, func(sim.StepResult) {
		steps++
		if steps == 3 {
			cancel()
		}
	})

	if steps != 3 || store.Load().Version != 3 {
		t.Errorf("Run made %d steps to version %d, want 3 steps then stop", steps, store.Load().Version)
	}
}
