// Tests for the transpose graph.

package graph_test

import (
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func TestReverseFlipsEveryEdgeAndKeepsAttributes(t *testing.T) {
	edges := []graph.Edge{
		{From: 0, To: 1, LengthM: 10, BaseTimeS: 1, Class: graph.Trunk},
		{From: 0, To: 2, LengthM: 20, BaseTimeS: 2, Class: graph.Service},
		{From: 1, To: 2, LengthM: 30, BaseTimeS: 3, Class: graph.Primary},
	}
	g, err := graph.Build(vertices(3), edges)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	rev := g.Reverse()

	if rev.NumEdges() != 3 || rev.NumVertices() != 3 {
		t.Fatalf("reverse has V=%d E=%d, want V=3 E=3", rev.NumVertices(), rev.NumEdges())
	}
	if got := neighbours(rev, 2); !slices.Equal(got, []int32{0, 1}) {
		t.Errorf("reverse neighbours(2) = %v, want [0 1]", got)
	}
	slot := rev.Offset[1]
	if rev.Target[slot] != 0 || rev.LengthM[slot] != 10 || rev.BaseTime[slot] != 1 || rev.RoadClass[slot] != graph.Trunk {
		t.Errorf("reverse edge 1->0 lost its attributes")
	}
	if rev.OSMID[2] != g.OSMID[2] {
		t.Errorf("reverse changed vertex identity")
	}
}
