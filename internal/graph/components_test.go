// Tests for weakly connected component labelling.

package graph_test

import (
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func TestComponentsTreatsOneWayRoadsAsConnected(t *testing.T) {
	edges := []graph.Edge{
		{From: 0, To: 1}, {From: 2, To: 1},
		{From: 3, To: 4}, {From: 4, To: 3},
	}
	g, err := graph.Build(vertices(6), edges)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	cl := g.Components()

	if len(cl.Size) != 3 {
		t.Fatalf("got %d components, want 3 ({0,1,2}, {3,4}, {5})", len(cl.Size))
	}
	if cl.Label[0] != cl.Label[1] || cl.Label[1] != cl.Label[2] {
		t.Errorf("0, 1, 2 should share a component, labels %v", cl.Label)
	}
	if cl.Label[3] != cl.Label[4] || cl.Label[3] == cl.Label[0] || cl.Label[5] == cl.Label[3] {
		t.Errorf("unexpected labels %v", cl.Label)
	}
	if largest := cl.Largest(); cl.Size[largest] != 3 || cl.Label[0] != largest {
		t.Errorf("Largest() = %d with size %d, want the component of vertex 0 with size 3", largest, cl.Size[largest])
	}
}

func TestComponentsHandlesLongPathWithoutRecursion(t *testing.T) {
	const n = 300_000
	edges := make([]graph.Edge, 0, n-1)
	for i := range int32(n - 1) {
		edges = append(edges, graph.Edge{From: i, To: i + 1})
	}
	g, err := graph.Build(vertices(n), edges)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	cl := g.Components()

	if len(cl.Size) != 1 || cl.Size[0] != n {
		t.Errorf("got sizes %v, want one component of %d", cl.Size, n)
	}
}

func TestComponentsOfEmptyGraph(t *testing.T) {
	g, err := graph.Build(nil, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	cl := g.Components()

	if len(cl.Size) != 0 || cl.Largest() != -1 {
		t.Errorf("empty graph: sizes %v largest %d, want none and -1", cl.Size, cl.Largest())
	}
}
