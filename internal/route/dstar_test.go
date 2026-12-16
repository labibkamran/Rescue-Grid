// D* Lite must return Dijkstra's cost and a valid path after every batch of weight changes, whether roads flood,
// close or reopen, from a source that may move between calls. Weights must be strictly positive, so the random
// graphs add one second to every edge. The small cases check that a repair touches only what changed.

package route_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func changedEdges(g *graph.Graph, before, after route.Weight) []int32 {
	var changed []int32
	for e := range int32(g.NumEdges()) {
		if before(e) != after(e) {
			changed = append(changed, e)
		}
	}
	return changed
}

func positiveGraph(rng *rand.Rand, n, m int) *graph.Graph {
	g := randomGraph(rng, n, m)
	for e := range g.BaseTime {
		g.BaseTime[e]++
	}
	return g
}

func closeTo(a, b float64) bool {
	return a == b || math.Abs(a-b) <= 1e-9*max(1, math.Abs(b))
}

func checkIncrementalRoute(t *testing.T, g *graph.Graph, inc *route.Incremental, source, target int32, w route.Weight) {
	t.Helper()
	want := route.Dijkstra(g, source, target, w).Dist[target]
	vertices, edges, cost, ok := inc.Route(source)
	if ok == math.IsInf(want, 1) || !closeTo(cost, want) {
		t.Fatalf("%d->%d: D* Lite cost %v (ok %v), Dijkstra %v", source, target, cost, ok, want)
	}
	if !ok {
		return
	}
	if vertices[0] != source || vertices[len(vertices)-1] != target || !closeTo(pathCost(edges, w), want) {
		t.Fatalf("%d->%d: path %v costs %v, want %v", source, target, vertices, pathCost(edges, w), want)
	}
	for i, e := range edges {
		if e < g.Offset[vertices[i]] || e >= g.Offset[vertices[i]+1] || g.Target[e] != vertices[i+1] {
			t.Fatalf("%d->%d: edge %d does not join %d to %d", source, target, e, vertices[i], vertices[i+1])
		}
	}
}

func TestIncrementalMatchesDijkstraAsWeightsRiseAndFall(t *testing.T) {
	rng := rand.New(rand.NewPCG(31, 7))
	for range 200 {
		g := positiveGraph(rng, 2+rng.IntN(30), rng.IntN(150))
		target, w := int32(rng.IntN(g.NumVertices())), route.BaseTime(g)
		inc := route.NewIncremental(g, target, w)
		for round := range 8 {
			next := floodedWeight(rng, g)
			if round%3 == 2 {
				next = route.BaseTime(g)
			}
			inc.Reweight(next, changedEdges(g, w, next))
			w = next
			checkIncrementalRoute(t, g, inc, int32(rng.IntN(g.NumVertices())), target, w)
		}
	}
}

func TestIncrementalMatchesDijkstraOnALargerFloodedGraph(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 31))
	g := geometricGraph(rng, 3000)
	w := route.BaseTime(g)
	inc := route.NewIncremental(g, 0, w)

	checkIncrementalRoute(t, g, inc, 2999, 0, w)
	flooded := floodedWeight(rng, g)
	inc.Reweight(flooded, changedEdges(g, w, flooded))
	checkIncrementalRoute(t, g, inc, 1500, 0, flooded)
	inc.Reweight(w, changedEdges(g, flooded, w))
	checkIncrementalRoute(t, g, inc, 2999, 0, w)
}

func chainWithSideRoad(t *testing.T) *graph.Graph {
	t.Helper()
	edges := []graph.Edge{{From: 10, To: 5, BaseTimeS: 1}}
	for v := range int32(9) {
		edges = append(edges, graph.Edge{From: v, To: v + 1, BaseTimeS: 1})
	}
	g, err := graph.Build(make([]graph.Vertex, 11), edges)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestIncrementalRepairOfAnUnusedRoadSettlesOnlyItsTail(t *testing.T) {
	g := chainWithSideRoad(t)
	w := route.BaseTime(g)
	inc := route.NewIncremental(g, 9, w)
	inc.Route(0)
	sideRoad := g.Offset[10]
	slowed := func(e int32) float64 { return w(e) * float64(1+99*boolToInt(e == sideRoad)) }

	inc.Reweight(slowed, []int32{sideRoad})
	_, _, cost, ok := inc.Route(0)

	if !ok || cost != 9 || inc.Settled != 1 {
		t.Errorf("after slowing the side road: cost %v (ok %v), settled %d; want 9 and 1 settled", cost, ok, inc.Settled)
	}
}

func TestIncrementalFollowsAMovingSourceWithoutNewWork(t *testing.T) {
	g := chainWithSideRoad(t)
	inc := route.NewIncremental(g, 9, route.BaseTime(g))
	inc.Route(0)

	vertices, _, cost, ok := inc.Route(3)

	if !ok || cost != 6 || len(vertices) != 7 || inc.Settled != 0 {
		t.Errorf("from 3: cost %v (ok %v), path %v, settled %d; want 6 over 7 vertices, 0 settled",
			cost, ok, vertices, inc.Settled)
	}
}

func TestIncrementalReportsACutOffSourceAndRecoversWhenTheRoadReopens(t *testing.T) {
	g := chainWithSideRoad(t)
	w := route.BaseTime(g)
	inc := route.NewIncremental(g, 9, w)
	bridge := g.Offset[4]
	closed := func(e int32) float64 {
		if e == bridge {
			return math.Inf(1)
		}
		return w(e)
	}

	inc.Reweight(closed, []int32{bridge})
	_, _, _, cutOff := inc.Route(0)
	inc.Reweight(w, []int32{bridge})
	_, _, cost, reopened := inc.Route(0)

	if cutOff || !reopened || cost != 9 {
		t.Errorf("closed: ok %v; reopened: ok %v cost %v; want false, then true at 9", cutOff, reopened, cost)
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
