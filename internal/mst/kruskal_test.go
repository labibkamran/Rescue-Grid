// Kruskal is checked against brute force: on small random graphs every subset of V - 1 edges is tried, and the
// lightest one that connects all vertices must weigh what Kruskal's tree weighs (project document, Testing: compare
// independent methods). Closed edges, disconnected graphs and invalid edges are covered separately.

package mst_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/mst"
)

func connects(n int, edges []mst.Edge) bool {
	adj := make([][]int32, n)
	for _, e := range edges {
		adj[e.U], adj[e.V] = append(adj[e.U], e.V), append(adj[e.V], e.U)
	}
	seen, stack := map[int32]bool{0: true}, []int32{0}
	for len(stack) > 0 {
		u := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, v := range adj[u] {
			if !seen[v] {
				seen[v], stack = true, append(stack, v)
			}
		}
	}
	return len(seen) == n
}

func bruteForceTotal(n int, edges []mst.Edge) float64 {
	best := math.Inf(1)
	for mask := 0; mask < 1<<len(edges); mask++ {
		var pick []mst.Edge
		total := 0.0
		for i, e := range edges {
			if mask&(1<<i) != 0 {
				pick, total = append(pick, e), total+e.Weight
			}
		}
		if len(pick) == n-1 && connects(n, pick) {
			best = min(best, total)
		}
	}
	return best
}

func randomConnected(rng *rand.Rand, n, extra int) []mst.Edge {
	var edges []mst.Edge
	for v := 1; v < n; v++ {
		edges = append(edges, mst.Edge{U: int32(rng.IntN(v)), V: int32(v), Weight: float64(1 + rng.IntN(9))})
	}
	for range extra {
		edges = append(edges, mst.Edge{U: int32(rng.IntN(n)), V: int32(rng.IntN(n)), Weight: float64(1 + rng.IntN(9))})
	}
	rng.Shuffle(len(edges), func(i, j int) { edges[i], edges[j] = edges[j], edges[i] })
	return edges
}

func TestKruskalMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(13, 14))
	for trial := range 200 {
		n := 2 + rng.IntN(5)
		edges := randomConnected(rng, n, rng.IntN(7))

		forest, err := mst.Kruskal(n, edges)

		if want := bruteForceTotal(n, edges); err != nil || forest.Total != want || forest.Components != 1 || len(forest.Edges) != n-1 {
			t.Fatalf("trial %d: total %v in %d components (err %v), want %v in one tree\n%v", trial, forest.Total,
				forest.Components, err, want, edges)
		}
	}
}

func TestKruskalSkipsClosedEdgesAndReportsAForest(t *testing.T) {
	edges := []mst.Edge{{U: 0, V: 1, Weight: 2}, {U: 2, V: 3, Weight: 5}, {U: 1, V: 2, Weight: math.Inf(1)}}

	forest, err := mst.Kruskal(4, edges)

	if err != nil || forest.Components != 2 || forest.Total != 7 || len(forest.Edges) != 2 {
		t.Errorf("= %+v, %v; want two trees of total 7 without the closed edge", forest, err)
	}
}

func TestKruskalRejectsInvalidEdges(t *testing.T) {
	tests := []struct {
		name string
		edge mst.Edge
	}{
		{"vertex past the end", mst.Edge{U: 0, V: 3, Weight: 1}},
		{"negative vertex", mst.Edge{U: -1, V: 0, Weight: 1}},
		{"no weight", mst.Edge{U: 0, V: 1, Weight: math.NaN()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := mst.Kruskal(3, []mst.Edge{tt.edge}); err == nil {
				t.Error("accepted, want an error")
			}
		})
	}
}
