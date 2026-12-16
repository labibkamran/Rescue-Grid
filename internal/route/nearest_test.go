// Nearest must find the goal vertex with the smallest Dijkstra distance.

package route_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func TestNearestFindsClosestGoal(t *testing.T) {
	rng := rand.New(rand.NewPCG(4, 4))
	g := geometricGraph(rng, 1500)
	w := route.BaseTime(g)
	goals := map[int32]bool{}
	for range 25 {
		goals[int32(rng.IntN(g.NumVertices()))] = true
	}
	isGoal := func(v int32) bool { return goals[v] }

	for range 100 {
		source := int32(rng.IntN(g.NumVertices()))
		full := route.Dijkstra(g, source, route.NoTarget, w)
		want := math.Inf(1)
		for v := range goals {
			want = min(want, full.Dist[v])
		}

		got := route.Nearest(g, source, isGoal, w)

		if got.Reached == -1 || !goals[got.Reached] || got.Dist[got.Reached] != want {
			t.Fatalf("from %d: reached %d at %v, want a goal at %v", source, got.Reached, got.Dist[max(got.Reached, 0)], want)
		}
	}
}

func TestNearestReportsNoReachableGoal(t *testing.T) {
	g := geometricGraph(rand.New(rand.NewPCG(1, 3)), 50)

	tree := route.Nearest(g, 0, func(int32) bool { return false }, route.BaseTime(g))

	if tree.Reached != -1 {
		t.Errorf("Reached = %d, want -1 when no vertex is a goal", tree.Reached)
	}
}

func TestMultiSourceMatchesTheClosestSingleSourceRun(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 2))
	g := geometricGraph(rng, 1200)
	w := route.BaseTime(g)
	sources := []int32{3, 400, 777, 1100}
	want := make([]float64, g.NumVertices())
	for v := range want {
		want[v] = math.Inf(1)
	}
	for _, s := range sources {
		for v, d := range route.Dijkstra(g, s, route.NoTarget, w).Dist {
			want[v] = min(want[v], d)
		}
	}

	got := route.MultiSource(g, sources, w)

	if !slices.Equal(got.Dist, want) {
		t.Errorf("MultiSource distances differ from the minimum over single-source Dijkstra runs")
	}
}

func TestMultiSourceWithoutSourcesReachesNothing(t *testing.T) {
	g := geometricGraph(rand.New(rand.NewPCG(1, 3)), 50)

	tree := route.MultiSource(g, nil, route.BaseTime(g))

	if slices.ContainsFunc(tree.Dist, func(d float64) bool { return !math.IsInf(d, 1) }) {
		t.Errorf("distances %v, want every vertex unreached", tree.Dist[:5])
	}
}
