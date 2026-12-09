// Dijkstra is checked against brute force (every simple path) on small random graphs, the "Dijkstra vs brute force"
// row of the test plan, and path reconstruction is checked to add up to the reported distance. The benchmark runs
// random point-to-point searches on a 20,000-vertex geometric graph; A* against Dijkstra is measured by cmd/bench on
// Karachi, because the long random edges of these test graphs make the straight-line heuristic unrealistically weak.

package route_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func randomGraph(rng *rand.Rand, n, m int) *graph.Graph {
	vs := make([]graph.Vertex, n)
	for i := range vs {
		vs[i] = graph.Vertex{Lat: 24.8 + rng.Float64()*0.1, Lon: 67 + rng.Float64()*0.1}
	}
	edges := make([]graph.Edge, m)
	for i := range edges {
		edges[i] = graph.Edge{From: int32(rng.IntN(n)), To: int32(rng.IntN(n)), BaseTimeS: float32(rng.IntN(20))}
	}
	g, err := graph.Build(vs, edges)
	if err != nil {
		panic(err)
	}
	return g
}

func bruteForce(g *graph.Graph, source, target int32, w route.Weight) float64 {
	best := math.Inf(1)
	visited := make([]bool, g.NumVertices())
	var walk func(v int32, cost float64)
	walk = func(v int32, cost float64) {
		if v == target {
			best = min(best, cost)
			return
		}
		visited[v] = true
		for e := g.Offset[v]; e < g.Offset[v+1]; e++ {
			if !visited[g.Target[e]] {
				walk(g.Target[e], cost+w(e))
			}
		}
		visited[v] = false
	}
	walk(source, 0)
	return best
}

func TestDijkstraMatchesBruteForceOnSmallGraphs(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 8))
	for trial := range 300 {
		g := randomGraph(rng, 2+rng.IntN(7), rng.IntN(20))
		w := route.BaseTime(g)
		source, target := int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))

		got := route.Dijkstra(g, source, target, w).Dist[target]

		if want := bruteForce(g, source, target, w); got != want {
			t.Fatalf("trial %d: Dijkstra %d->%d = %v, brute force %v", trial, source, target, got, want)
		}
	}
}

func TestPathToAddsUpToDistance(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 9))
	g := randomGraph(rng, 200, 1200)
	w := route.BaseTime(g)
	tree := route.Dijkstra(g, 0, route.NoTarget, w)

	for v := range int32(g.NumVertices()) {
		vertices, edges, ok := tree.PathTo(v)
		if !ok {
			continue
		}
		sum := 0.0
		for i, e := range edges {
			sum += w(e)
			if g.Target[e] != vertices[i+1] {
				t.Fatalf("path to %d: edge %d does not lead to vertex %d", v, e, vertices[i+1])
			}
		}
		if vertices[0] != 0 || vertices[len(vertices)-1] != v || sum != tree.Dist[v] {
			t.Fatalf("path to %d runs %d..%d costing %v, want 0..%d costing %v",
				v, vertices[0], vertices[len(vertices)-1], sum, v, tree.Dist[v])
		}
	}
}

func TestDijkstraSkipsClosedEdges(t *testing.T) {
	g, err := graph.Build(make([]graph.Vertex, 3), []graph.Edge{
		{From: 0, To: 2, BaseTimeS: 1}, {From: 0, To: 1, BaseTimeS: 5}, {From: 1, To: 2, BaseTimeS: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	closeDirect := func(e int32) float64 {
		if g.Target[e] == 2 && g.BaseTime[e] == 1 {
			return math.Inf(1)
		}
		return float64(g.BaseTime[e])
	}

	tree := route.Dijkstra(g, 0, 2, closeDirect)

	if vertices, _, ok := tree.PathTo(2); !ok || tree.Dist[2] != 10 || len(vertices) != 3 {
		t.Errorf("with 0->2 closed: dist %v path %v, want 10 via vertex 1", tree.Dist[2], vertices)
	}
}

func TestPathToUnreachableVertex(t *testing.T) {
	g, err := graph.Build(make([]graph.Vertex, 2), nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, ok := route.Dijkstra(g, 0, 1, route.BaseTime(g)).PathTo(1); ok {
		t.Error("PathTo reported a path to an unreachable vertex")
	}
}

func BenchmarkDijkstra(b *testing.B) {
	g := geometricGraph(rand.New(rand.NewPCG(7, 8)), 20_000)
	w, rng := route.BaseTime(g), rand.New(rand.NewPCG(9, 10))
	for b.Loop() {
		route.Dijkstra(g, int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices())), w)
	}
}
