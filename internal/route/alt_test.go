// ALT must return exactly Dijkstra's cost under flood-style weights (each edge's base time times a multiplier of at
// least 1, some edges closed) while settling no more vertices than Dijkstra, and fewer than haversine A* overall.

package route_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func floodedWeight(rng *rand.Rand, g *graph.Graph) route.Weight {
	mult := make([]float64, g.NumEdges())
	for e := range mult {
		switch r := rng.Float64(); {
		case r < 0.05:
			mult[e] = math.Inf(1)
		case r < 0.3:
			mult[e] = 1 + 9*rng.Float64()
		default:
			mult[e] = 1
		}
	}
	return func(e int32) float64 { return float64(g.BaseTime[e]) * mult[e] }
}

func TestALTMatchesDijkstraUnderFloodWeights(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 8))
	g := geometricGraph(rng, 2000)
	alt := route.NewLandmarks(g, 8, route.BaseTime)
	w := floodedWeight(rng, g)
	settledD, settledALT := 0, 0

	for range 200 {
		s, d := int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))
		want := route.Dijkstra(g, s, d, w)

		got := alt.Search(s, d, w)

		if got.Dist[d] != want.Dist[d] {
			t.Fatalf("%d -> %d: ALT cost %v, Dijkstra %v", s, d, got.Dist[d], want.Dist[d])
		}
		settledD += want.Settled
		settledALT += got.Settled
	}
	if settledALT > settledD {
		t.Errorf("ALT settled %d vertices over 200 queries, Dijkstra %d; want no more", settledALT, settledD)
	}
}

func TestALTSettlesFewerVerticesThanAStar(t *testing.T) {
	rng := rand.New(rand.NewPCG(6, 1))
	g := geometricGraph(rng, 2000)
	alt, astar := route.NewLandmarks(g, 8, route.BaseTime), route.NewAStar(g)
	w := route.BaseTime(g)
	settledA, settledALT := 0, 0

	for range 200 {
		s, d := int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))
		settledA += astar.Search(s, d, w).Settled
		settledALT += alt.Search(s, d, w).Settled
	}

	if settledALT >= settledA {
		t.Errorf("ALT settled %d vertices over 200 queries, A* %d; want fewer", settledALT, settledA)
	}
}

func TestALTLandmarksAreDistinct(t *testing.T) {
	g := geometricGraph(rand.New(rand.NewPCG(2, 2)), 500)

	marks := route.NewLandmarks(g, 8, route.BaseTime).Vertices()

	if len(marks) != 8 || len(slices.Compact(slices.Sorted(slices.Values(marks)))) != 8 {
		t.Errorf("landmarks %v, want 8 distinct vertices", marks)
	}
}
