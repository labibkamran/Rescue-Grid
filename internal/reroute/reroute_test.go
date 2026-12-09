// Tests for re-routing: which routes are affected by a flood update, that a closed edge is routed around, that the
// result does not depend on the number of workers (run with -race), and that cancellation stops the pool.

package reroute_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
)

var t0 = time.Date(2022, 7, 24, 15, 0, 0, 0, time.UTC)

func ladder(t *testing.T, rungs int) *graph.Graph {
	t.Helper()
	vs := make([]graph.Vertex, 2*rungs)
	var edges []graph.Edge
	two := func(a, b int, sec float32) {
		edges = append(edges, graph.Edge{From: int32(a), To: int32(b), LengthM: sec * 10, BaseTimeS: sec},
			graph.Edge{From: int32(b), To: int32(a), LengthM: sec * 10, BaseTimeS: sec})
	}
	for i := range rungs {
		vs[2*i] = graph.Vertex{Lat: 24.9, Lon: 67 + float64(i)*0.001}
		vs[2*i+1] = graph.Vertex{Lat: 24.901, Lon: 67 + float64(i)*0.001}
		two(2*i, 2*i+1, 15)
		if i > 0 {
			two(2*i-2, 2*i, 10)
			two(2*i-1, 2*i+1, 12)
		}
	}
	g, err := graph.Build(vs, edges)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestClosedEdgeIsRoutedAround(t *testing.T) {
	g := ladder(t, 5)
	planner := reroute.NewPlanner(g, reroute.Options{Workers: 2, Refresh: time.Hour})
	dry := flood.DrySnapshot(g.NumEdges(), t0)
	routes := []reroute.Route{planner.Plan(reroute.Route{ID: 1, Source: 0, Target: 8, Vehicle: flood.Ambulance}, dry, t0)}
	used := routes[0].Edges[1]
	wet := flood.DrySnapshot(g.NumEdges(), t0)
	wet.Multiplier[used] = flood.Closed()

	affected := planner.Affected(routes, dry, wet, t0.Add(time.Minute))
	updated, err := planner.Recompute(context.Background(), routes, wet, t0.Add(time.Minute))

	if err != nil || !slices.Equal(affected, []int{0}) {
		t.Fatalf("affected = %v, err %v; want route 0", affected, err)
	}
	if !updated[0].Reachable || slices.Contains(updated[0].Edges, used) || updated[0].CostSec <= routes[0].CostSec {
		t.Errorf("new route %v costs %v (was %v), want a longer route avoiding edge %d",
			updated[0].Vertices, updated[0].CostSec, routes[0].CostSec, used)
	}
}

func TestAffectedSkipsUntouchedFreshRoutesAndRefreshesOldOnes(t *testing.T) {
	g := ladder(t, 5)
	planner := reroute.NewPlanner(g, reroute.Options{Refresh: 10 * time.Minute})
	dry := flood.DrySnapshot(g.NumEdges(), t0)
	fresh := planner.Plan(reroute.Route{Source: 0, Target: 2}, dry, t0)
	old := planner.Plan(reroute.Route{Source: 1, Target: 3}, dry, t0.Add(-time.Hour))
	slower := flood.DrySnapshot(g.NumEdges(), t0)
	slower.Multiplier[g.Offset[9]] = 3

	got := planner.Affected([]reroute.Route{fresh, old}, dry, slower, t0)

	if !slices.Equal(got, []int{1}) {
		t.Errorf("Affected = %v, want only the hour-old route [1]", got)
	}
}

func TestRecomputeIsIndependentOfWorkerCount(t *testing.T) {
	g := ladder(t, 40)
	snap := flood.DrySnapshot(g.NumEdges(), t0)
	var routes []reroute.Route
	for i := range 60 {
		routes = append(routes, reroute.Route{ID: i, Source: int32(i % 80), Target: int32((i * 37) % 80)})
	}
	want, err := reroute.NewPlanner(g, reroute.Options{Workers: 1}).Recompute(context.Background(), routes, snap, t0)
	if err != nil {
		t.Fatal(err)
	}

	for _, workers := range []int{2, 4, 8} {
		got, err := reroute.NewPlanner(g, reroute.Options{Workers: workers}).Recompute(context.Background(), routes, snap, t0)
		if err != nil {
			t.Fatal(err)
		}
		for i := range want {
			if got[i].CostSec != want[i].CostSec || !slices.Equal(got[i].Vertices, want[i].Vertices) {
				t.Fatalf("%d workers: route %d differs from the single-worker result", workers, i)
			}
		}
	}
}

func TestRecomputeStopsWhenCancelled(t *testing.T) {
	g := ladder(t, 5)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	routes := make([]reroute.Route, 100)

	_, err := reroute.NewPlanner(g, reroute.Options{Workers: 2}).Recompute(ctx, routes, flood.DrySnapshot(g.NumEdges(), t0), t0)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}
