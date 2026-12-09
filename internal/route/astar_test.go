// A* must return exactly Dijkstra's cost while expanding no more vertices, on random geometric graphs whose travel
// times are real distances divided by road speeds, the same shape as the Karachi graph.

package route_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func geometricGraph(rng *rand.Rand, n int) *graph.Graph {
	vs := make([]graph.Vertex, n)
	for i := range vs {
		vs[i] = graph.Vertex{Lat: 24.8 + rng.Float64()*0.2, Lon: 67 + rng.Float64()*0.2}
	}
	var edges []graph.Edge
	for u := range n {
		for range 3 {
			v := rng.IntN(n)
			lengthM := geo.HaversineM(geo.Point{Lat: vs[u].Lat, Lon: vs[u].Lon}, geo.Point{Lat: vs[v].Lat, Lon: vs[v].Lon})
			lengthM *= 1 + rng.Float64()*0.3
			speed := []float64{8, 14, 22}[rng.IntN(3)]
			e := graph.Edge{From: int32(u), To: int32(v), LengthM: float32(lengthM), BaseTimeS: float32(lengthM / speed)}
			edges = append(edges, e, graph.Edge{From: e.To, To: e.From, LengthM: e.LengthM, BaseTimeS: e.BaseTimeS})
		}
	}
	g, err := graph.Build(vs, edges)
	if err != nil {
		panic(err)
	}
	return g
}

func TestAStarMatchesDijkstraAndExpandsNoMore(t *testing.T) {
	rng := rand.New(rand.NewPCG(21, 4))
	g := geometricGraph(rng, 2000)
	w := route.BaseTime(g)
	astar := route.NewAStar(g)
	expandedD, expandedA := 0, 0

	for range 300 {
		s, d := int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))
		dj := route.Dijkstra(g, s, d, w)
		as := astar.Search(s, d, w)

		if diff := math.Abs(dj.Dist[d] - as.Dist[d]); diff > 1e-9*max(1, dj.Dist[d]) {
			t.Fatalf("%d->%d: A* cost %v, Dijkstra %v", s, d, as.Dist[d], dj.Dist[d])
		}
		if as.Settled > dj.Settled {
			t.Fatalf("%d->%d: A* settled %d vertices, Dijkstra only %d", s, d, as.Settled, dj.Settled)
		}
		expandedD, expandedA = expandedD+dj.Settled, expandedA+as.Settled
	}
	t.Logf("vertices settled over 300 queries: Dijkstra %d, A* %d (%.1f%%)",
		expandedD, expandedA, 100*float64(expandedA)/float64(expandedD))
}

func TestAStarStaysOptimalWhenEdgesSlowDown(t *testing.T) {
	rng := rand.New(rand.NewPCG(2, 2))
	g := geometricGraph(rng, 1000)
	flooded := func(e int32) float64 { return float64(g.BaseTime[e]) * (1 + 9*float64(e%3)/2) }
	astar := route.NewAStar(g)

	for range 100 {
		s, d := int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))
		want := route.Dijkstra(g, s, d, flooded).Dist[d]
		if got := astar.Search(s, d, flooded).Dist[d]; math.Abs(got-want) > 1e-9*max(1, want) {
			t.Fatalf("%d->%d under flood: A* %v, Dijkstra %v", s, d, got, want)
		}
	}
}
