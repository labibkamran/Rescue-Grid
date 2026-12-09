// Tests for the corridor keeper on a line 0 - 1 - 2 - 3 (60 s per edge each way) with corridor vertices 0, 2 and 3.

package sim_test

import (
	"context"
	"math"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

func newKeeper(t *testing.T) (*sim.CorridorKeeper, *graph.Graph) {
	t.Helper()
	vs := []graph.Vertex{{Lat: 24.9, Lon: 67.00}, {Lat: 24.9, Lon: 67.01}, {Lat: 24.9, Lon: 67.02}, {Lat: 24.9, Lon: 67.03}}
	var edges []graph.Edge
	for i := int32(1); i < 4; i++ {
		edges = append(edges, graph.Edge{From: i - 1, To: i, BaseTimeS: 60}, graph.Edge{From: i, To: i - 1, BaseTimeS: 60})
	}
	g, err := graph.Build(vs, edges)
	if err != nil {
		t.Fatal(err)
	}
	return sim.NewCorridorKeeper(g, []int32{0, 2, 3}, 2), g
}

func TestRebuildComputesTheCorridorMatrix(t *testing.T) {
	k, g := newKeeper(t)
	dry := flood.DrySnapshot(g.NumEdges(), t0)
	dry.Version = 4

	state, err := k.Rebuild(dry)

	if err != nil || k.Current() != state || state.FloodVersion != 4 || state.Matrix.At(0, 2) != 180 {
		t.Errorf("= %v, state %+v; want version 4 with 180 s from vertex 0 to vertex 3", err, state)
	}
}

func TestRebuildFollowsClosedRoads(t *testing.T) {
	k, g := newKeeper(t)
	snap := flood.DrySnapshot(g.NumEdges(), t0)
	for e := g.Offset[1]; e < g.Offset[2]; e++ {
		if g.Target[e] == 2 {
			snap.Multiplier[e] = flood.Closed()
		}
	}

	state, err := k.Rebuild(snap)

	if err != nil || !math.IsInf(state.Matrix.At(0, 1), 1) || state.Matrix.At(1, 0) != 120 {
		t.Errorf("= %v; dist(0->2) %v, dist(2->0) %v; want 0->2 cut by the closed road 1->2, 2->0 open",
			err, state.Matrix.At(0, 1), state.Matrix.At(1, 0))
	}
}

func TestUpdateNeverBlocksAndRunStopsOnCancel(t *testing.T) {
	k, g := newKeeper(t)
	for range 100 {
		k.Update(flood.DrySnapshot(g.NumEdges(), t0))
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	k.Run(ctx, func(err error) { t.Error(err) })

	if k.Current() != nil {
		t.Errorf("Run after cancel built %+v, want nothing", k.Current())
	}
}
