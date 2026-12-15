// The array Dijkstra is checked against brute force on small random graphs and against the heap Dijkstra on larger
// ones, distances and paths, with and without a target. The benchmark pits the two on one graph; cmd/bench measures
// the head-to-head on Karachi.

package route_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func TestDijkstraArrayMatchesBruteForceOnSmallGraphs(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 3))
	for trial := range 300 {
		g := randomGraph(rng, 2+rng.IntN(7), rng.IntN(20))
		w := route.BaseTime(g)
		source, target := int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))

		got := route.DijkstraArray(g, source, target, w).Dist[target]

		if want := bruteForce(g, source, target, w); got != want {
			t.Fatalf("trial %d: array Dijkstra %d->%d = %v, brute force %v", trial, source, target, got, want)
		}
	}
}

func TestDijkstraArrayMatchesTheHeapVersion(t *testing.T) {
	rng := rand.New(rand.NewPCG(4, 4))
	for trial := range 30 {
		g := randomGraph(rng, 200, 1000)
		w := route.BaseTime(g)
		source := int32(rng.IntN(g.NumVertices()))

		array := route.DijkstraArray(g, source, route.NoTarget, w)
		heap := route.Dijkstra(g, source, route.NoTarget, w)

		if !slices.Equal(array.Dist, heap.Dist) || array.Settled != heap.Settled {
			t.Fatalf("trial %d: array settled %d, heap %d, or distances differ", trial, array.Settled, heap.Settled)
		}
	}
}

func TestDijkstraArrayStopsAtTheTargetWithItsPath(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 1))
	g := randomGraph(rng, 300, 1500)
	w := route.BaseTime(g)

	tree := route.DijkstraArray(g, 0, 7, w)
	vertices, edges, ok := tree.PathTo(7)

	cost, want := pathCost(edges, w), route.Dijkstra(g, 0, 7, w).Dist[7]
	if math.IsInf(want, 1) || !ok || tree.Reached != 7 || cost != want || vertices[0] != 0 || vertices[len(vertices)-1] != 7 {
		t.Errorf("path %v (ok %v, reached %d) costs %v, want a path from 0 to 7 costing %v", vertices, ok, tree.Reached, cost, want)
	}
}

func pathCost(edges []int32, w route.Weight) float64 {
	cost := 0.0
	for _, e := range edges {
		cost += w(e)
	}
	return cost
}

func TestDijkstraArrayLeavesUnreachableVerticesAtInfinity(t *testing.T) {
	g := randomGraph(rand.New(rand.NewPCG(1, 1)), 5, 0)

	tree := route.DijkstraArray(g, 0, route.NoTarget, route.BaseTime(g))

	if tree.Dist[0] != 0 || !math.IsInf(tree.Dist[4], 1) || tree.Settled != 1 {
		t.Errorf("dist %v settled %d, want only the source settled", tree.Dist, tree.Settled)
	}
}

func BenchmarkDijkstraHeapVsArray(b *testing.B) {
	g := randomGraph(rand.New(rand.NewPCG(2, 2)), 4000, 16000)
	w := route.BaseTime(g)
	b.Run("heap", func(b *testing.B) {
		for b.Loop() {
			route.Dijkstra(g, 0, route.NoTarget, w)
		}
	})
	b.Run("array", func(b *testing.B) {
		for b.Loop() {
			route.DijkstraArray(g, 0, route.NoTarget, w)
		}
	})
}
