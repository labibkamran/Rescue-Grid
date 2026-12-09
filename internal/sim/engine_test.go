// Tests for the scenario engine on a square: 0 -> 1 -> 2 is the fast way (100 s per edge) and 0 -> 3 -> 2 the
// detour (300 s per edge), with a road back 1 -> 0. An underpass on 1 -> 2 closes at 20 mm, and the replay "monsoon"
// rains 0 then 30 mm. A hospital stands at 2 and a relief camp at 0; dispatch tests station one boat at the camp.

package sim_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

type engineFixture struct {
	engine *sim.Engine
	store  *flood.Store
	queue  *triage.Queue
	keeper *sim.CorridorKeeper
}

func newEngine(t *testing.T) (*sim.Engine, *flood.Store) {
	t.Helper()
	f := newEngineFixture(t, 0, sim.FleetConfig{})
	return f.engine, f.store
}

func newEngineWithTriage(t *testing.T, callsPerHour float64) (*sim.Engine, *flood.Store, *triage.Queue) {
	t.Helper()
	f := newEngineFixture(t, callsPerHour, sim.FleetConfig{})
	return f.engine, f.store, f.queue
}

func newEngineFixture(t *testing.T, callsPerHour float64, units sim.FleetConfig) engineFixture {
	t.Helper()
	g, err := graph.Build(
		[]graph.Vertex{{Lat: 24.90, Lon: 67.00}, {Lat: 24.90, Lon: 67.01}, {Lat: 24.90, Lon: 67.02}, {Lat: 24.91, Lon: 67.01}},
		[]graph.Edge{
			{From: 0, To: 1, LengthM: 1000, BaseTimeS: 100}, {From: 1, To: 2, LengthM: 1000, BaseTimeS: 100},
			{From: 0, To: 3, LengthM: 1500, BaseTimeS: 300}, {From: 3, To: 2, LengthM: 1500, BaseTimeS: 300},
			{From: 1, To: 0, LengthM: 1000, BaseTimeS: 100},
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
	planner := reroute.NewPlanner(g, reroute.Options{Workers: 2, Refresh: time.Hour})
	fs := []facility.Facility{
		{ID: 100, Kind: facility.Hospital, Capacity: 50, Vertex: 2}, {ID: 200, Kind: facility.Camp, Capacity: 300, Vertex: 0},
	}
	fleet, err := sim.NewFleet(g, planner, fs, units)
	if err != nil {
		t.Fatal(err)
	}
	queue := triage.NewQueue(triage.DefaultWeights())
	keeper := sim.NewCorridorKeeper(g, []int32{0, 1, 2, 3}, 3)
	engine := sim.NewEngine(sim.EngineConfig{
		Driver: driver, Store: store, Planner: planner,
		Calls: sim.NewCallGenerator(g, sim.CallConfig{Seed: 3, DryPerHour: callsPerHour}), Triage: queue,
		Fleet: fleet, Corridor: keeper, Clock: func() time.Time { return t0 },
	})
	return engineFixture{engine: engine, store: store, queue: queue, keeper: keeper}
}

func newDispatchFixture(t *testing.T) engineFixture {
	t.Helper()
	f := newEngineFixture(t, 0, sim.FleetConfig{Seed: 1, Boats: 1})
	if _, err := f.keeper.Refresh(f.store.Load()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.queue.Add(triage.Call{Vertex: 1, People: 2, CreatedAt: t0}, t0); err != nil {
		t.Fatal(err)
	}
	return f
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

func TestStepAdmitsCallsOnTheSimulatedClock(t *testing.T) {
	e, _, queue := newEngineWithTriage(t, 5)
	first := step(t, e)

	second := step(t, e)

	if len(first.NewCalls) == 0 || !second.SimTime.Equal(t0.Add(2*time.Hour)) || !e.SimTime().Equal(second.SimTime) {
		t.Fatalf("first step %d calls, second at %v; want calls and the clock two hours on", len(first.NewCalls), second.SimTime)
	}
	if got := queue.Len(); got != len(first.NewCalls)+len(second.NewCalls) {
		t.Errorf("queue holds %d calls, want all %d admitted", got, len(first.NewCalls)+len(second.NewCalls))
	}
	if aged := oldestCallScore(queue, first.NewCalls[0].ID); aged-first.NewCalls[0].Score < 5.99 {
		t.Errorf("call %d scored %v then %v, want +6 after an hour of waiting", first.NewCalls[0].ID, first.NewCalls[0].Score, aged)
	}
}

func TestStepDispatchesAWaitingCallThenMovesTheUnit(t *testing.T) {
	f := newDispatchFixture(t)

	first := step(t, f.engine)
	second := step(t, f.engine)

	if first.Round == nil || first.Round.Method != sim.MethodLP || len(first.Round.Assignments) != 1 || f.queue.Len() != 0 {
		t.Fatalf("first round %+v, queue %d; want the LP to send the boat to the call", first.Round, f.queue.Len())
	}
	if got := unitsAt(second.Moved); !reflect.DeepEqual(got, []unitAt{{1, sim.ToFacility, 1, 0}}) {
		t.Errorf("second step moved %v, want the boat at the call heading back to the camp", got)
	}
}

func TestDispatchRunsARoundNowAndSetsTheMethodForLaterSteps(t *testing.T) {
	f := newDispatchFixture(t)

	now, err := f.engine.Dispatch(context.Background(), sim.MethodGreedy)
	later := step(t, f.engine)

	if err != nil || now.Method != sim.MethodGreedy || len(now.Assignments) != 1 || later.Round.Method != sim.MethodGreedy {
		t.Errorf("dispatch = %+v, %v; later round %+v; want greedy now and on the next step", now, err, later.Round)
	}
}

func TestDispatchWaitsForTheCorridorMatrix(t *testing.T) {
	f := newEngineFixture(t, 0, sim.FleetConfig{Seed: 1, Boats: 1})
	if _, err := f.queue.Add(triage.Call{Vertex: 1, People: 2, CreatedAt: t0}, t0); err != nil {
		t.Fatal(err)
	}

	_, err := f.engine.Dispatch(context.Background(), sim.MethodLP)
	stepped := step(t, f.engine)

	if !errors.Is(err, sim.ErrCorridorNotReady) || stepped.Round != nil || f.queue.Len() != 1 {
		t.Errorf("dispatch err %v, step round %+v, queue %d; want no round and the call still waiting", err, stepped.Round, f.queue.Len())
	}
}

func oldestCallScore(q *triage.Queue, id int) float64 {
	for _, c := range q.Waiting() {
		if c.ID == id {
			return c.Score
		}
	}
	return -1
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
