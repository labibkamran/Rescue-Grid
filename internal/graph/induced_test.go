// Tests for induced subgraphs and largest-component extraction.

package graph_test

import (
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func TestInducedDropsEdgesToRemovedVertices(t *testing.T) {
	edges := []graph.Edge{
		{From: 0, To: 1, BaseTimeS: 1}, {From: 1, To: 2, BaseTimeS: 2}, {From: 2, To: 0, BaseTimeS: 3},
	}
	g, err := graph.Build(vertices(3), edges)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	sub, oldToNew, err := g.Induced([]bool{true, false, true})

	if err != nil {
		t.Fatalf("Induced: %v", err)
	}
	if !slices.Equal(oldToNew, []int32{0, -1, 1}) {
		t.Errorf("oldToNew = %v, want [0 -1 1]", oldToNew)
	}
	if sub.NumVertices() != 2 || sub.NumEdges() != 1 {
		t.Fatalf("sub has V=%d E=%d, want V=2 E=1 (only 2->0 survives)", sub.NumVertices(), sub.NumEdges())
	}
	if sub.Target[sub.Offset[1]] != 0 || sub.BaseTime[sub.Offset[1]] != 3 || sub.OSMID[1] != g.OSMID[2] {
		t.Errorf("surviving edge or vertex identity is wrong")
	}
}

func TestInducedRejectsWrongMaskLength(t *testing.T) {
	g, err := graph.Build(vertices(3), nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if _, _, err := g.Induced([]bool{true}); err == nil {
		t.Error("Induced accepted a mask of the wrong length")
	}
}

func TestLargestComponentKeepsOnlyTheBiggestPiece(t *testing.T) {
	edges := []graph.Edge{
		{From: 0, To: 1}, {From: 1, To: 2}, {From: 2, To: 3},
		{From: 4, To: 5},
	}
	g, err := graph.Build(vertices(6), edges)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	sub, oldToNew := g.LargestComponent()

	if sub.NumVertices() != 4 || sub.NumEdges() != 3 {
		t.Errorf("largest component has V=%d E=%d, want V=4 E=3", sub.NumVertices(), sub.NumEdges())
	}
	if oldToNew[4] != -1 || oldToNew[5] != -1 || oldToNew[3] != 3 {
		t.Errorf("oldToNew = %v, want vertices 4 and 5 dropped", oldToNew)
	}
}
