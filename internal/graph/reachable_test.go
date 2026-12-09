// Tests for multi-source reachability over open edges.

package graph_test

import (
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func TestReachableStopsAtClosedEdges(t *testing.T) {
	edges := []graph.Edge{
		{From: 0, To: 1, BaseTimeS: 1}, {From: 1, To: 2, BaseTimeS: 99}, {From: 2, To: 3, BaseTimeS: 1},
		{From: 4, To: 3, BaseTimeS: 1}, {From: 3, To: 5, BaseTimeS: 1},
	}
	g, err := graph.Build(vertices(6), edges)
	if err != nil {
		t.Fatal(err)
	}
	isOpen := func(e int32) bool { return g.BaseTime[e] != 99 }

	got := g.Reachable([]int32{0, 4}, isOpen)

	want := []bool{true, true, false, true, true, true}
	if !slices.Equal(got, want) {
		t.Errorf("Reachable = %v, want %v (2 is behind the closed edge, 3 and 5 come from source 4)", got, want)
	}
}

func TestReachableWithNoSources(t *testing.T) {
	g, err := graph.Build(vertices(3), []graph.Edge{{From: 0, To: 1}})
	if err != nil {
		t.Fatal(err)
	}

	got := g.Reachable(nil, func(int32) bool { return true })

	if slices.Contains(got, true) {
		t.Errorf("Reachable with no sources = %v, want nothing reached", got)
	}
}
