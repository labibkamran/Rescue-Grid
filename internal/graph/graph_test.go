// Tests for CSR construction: adjacency, edge attributes and input validation.

package graph_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func vertices(n int) []graph.Vertex {
	vs := make([]graph.Vertex, n)
	for i := range vs {
		vs[i] = graph.Vertex{Lat: 24.8 + float64(i)/100, Lon: 67.0, OSMID: int64(100 + i)}
	}
	return vs
}

func neighbours(g *graph.Graph, v int32) []int32 {
	return slices.Clone(g.Target[g.Offset[v]:g.Offset[v+1]])
}

func TestBuildGroupsEdgesBySource(t *testing.T) {
	edges := []graph.Edge{
		{From: 2, To: 0, BaseTimeS: 1},
		{From: 0, To: 1, BaseTimeS: 2},
		{From: 2, To: 1, BaseTimeS: 3},
		{From: 0, To: 2, BaseTimeS: 4},
	}

	g, err := graph.Build(vertices(3), edges)

	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if g.NumVertices() != 3 || g.NumEdges() != 4 {
		t.Fatalf("got V=%d E=%d, want V=3 E=4", g.NumVertices(), g.NumEdges())
	}
	want := map[int32][]int32{0: {1, 2}, 1: nil, 2: {0, 1}}
	for v, w := range want {
		if got := neighbours(g, v); !slices.Equal(got, w) {
			t.Errorf("neighbours(%d) = %v, want %v", v, got, w)
		}
	}
}

func TestBuildKeepsInputOrderWithinEachVertex(t *testing.T) {
	edges := []graph.Edge{
		{From: 1, To: 0, BaseTimeS: 9},
		{From: 0, To: 2, BaseTimeS: 1},
		{From: 0, To: 1, BaseTimeS: 2},
		{From: 0, To: 2, BaseTimeS: 3},
	}

	g, err := graph.Build(vertices(3), edges)

	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := g.BaseTime[g.Offset[0]:g.Offset[1]]; !slices.Equal(got, []float32{1, 2, 3}) {
		t.Errorf("edge times of vertex 0 = %v, want input order 1, 2, 3 including the parallel edge", got)
	}
}

func TestBuildKeepsEdgeAttributesAlignedWithTargets(t *testing.T) {
	edges := []graph.Edge{
		{From: 1, To: 0, LengthM: 50, BaseTimeS: 5, Class: graph.Residential},
		{From: 0, To: 1, LengthM: 900, BaseTimeS: 30, Class: graph.Primary},
	}

	g, err := graph.Build(vertices(2), edges)

	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	slot := g.Offset[0]
	if g.Target[slot] != 1 || g.LengthM[slot] != 900 || g.BaseTime[slot] != 30 || g.RoadClass[slot] != graph.Primary {
		t.Errorf("edge 0->1 attributes misaligned: target=%d len=%v time=%v class=%v",
			g.Target[slot], g.LengthM[slot], g.BaseTime[slot], g.RoadClass[slot])
	}
}

func TestBuildCopiesVertexCoordinates(t *testing.T) {
	vs := []graph.Vertex{{Lat: 24.8, Lon: 67.1, OSMID: 7}, {Lat: 25.0, Lon: 66.9, OSMID: 9}}

	g, err := graph.Build(vs, nil)

	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if g.Lat[1] != 25.0 || g.Lon[1] != 66.9 || g.OSMID[1] != 9 {
		t.Errorf("vertex 1 = (%v, %v, %d), want (25, 66.9, 9)", g.Lat[1], g.Lon[1], g.OSMID[1])
	}
}

func TestBuildRejectsInvalidEdges(t *testing.T) {
	nan := float32(math.NaN())
	tests := []struct {
		name string
		edge graph.Edge
	}{
		{"target out of range", graph.Edge{From: 0, To: 5}},
		{"negative source", graph.Edge{From: -1, To: 0}},
		{"negative time", graph.Edge{From: 0, To: 1, BaseTimeS: -1}},
		{"NaN length", graph.Edge{From: 0, To: 1, LengthM: nan}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := graph.Build(vertices(2), []graph.Edge{tt.edge})

			if !errors.Is(err, graph.ErrInvalidEdge) {
				t.Errorf("err = %v, want ErrInvalidEdge", err)
			}
		})
	}
}
