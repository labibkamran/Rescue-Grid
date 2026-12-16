// The benchmark cases, sized so the suite runs in a few minutes on a laptop. Quadratic sorts stop at 8,000 elements;
// n log n sorts and the heap reach 1,000,000, the document's range. Fixed-pivot and randomized quicksort race on
// sorted input, the Week 4 worst case. The all-pairs methods run on random digraphs with 16 edges per vertex, the
// corridor graph's density, at V' = 50 to 800. Dispatch runs LP and greedy at 5 to 30 units with twice as many calls
// and 20 facilities. On Karachi: single-source Dijkstra on growing breadth-first balls of the road graph around the
// city centre, the heap against the O(V^2) array version on balls of 2,000 to 16,000 vertices, A* against Dijkstra
// on 50 fixed random queries of the whole graph, re-routing 200 routes with 1, 2, 4 and 8 worker goroutines, and
// D* Lite against A* after storm updates and local road closures (incremental.go).

package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/apsp"
	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/pq"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/route"
	"github.com/labibkamran/Rescue-Grid/internal/sorting"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

var (
	nLogN     = theory{"n log n", 1, func(n, _ float64) float64 { return n * math.Log2(n) }}
	nSquared  = theory{"n^2", 2, func(n, _ float64) float64 { return n * n }}
	vSquared  = theory{"V^2 + E", 2, func(n, m float64) float64 { return n*n + m }}
	vCubed    = theory{"V^3", 3, func(n, _ float64) float64 { return n * n * n }}
	vELogV    = theory{"V E log V", 2, func(n, m float64) float64 { return n * m * math.Log2(n) }}
	graphLogV = theory{"(V + E) log V", 1, func(n, m float64) float64 { return (n + m) * math.Log2(n) }}
	perWorker = theory{"1 / workers", -1, func(n, _ float64) float64 { return 1 / n }}
	measured  = theory{name: "measured", slope: math.NaN()}
)

var karachiCentre = geo.Point{Lat: 24.89, Lon: 67.07}

func suite(dataDir string) ([]benchCase, error) {
	cases := append(sortCases(), heapCase(), allPairsCase("floyd-warshall", vCubed, apsp.FloydWarshall),
		allPairsCase("johnson", vELogV, apsp.Johnson), dispatchCase("dispatch/lp"), dispatchCase("dispatch/greedy"))
	g, err := loadGraph(filepath.Join(dataDir, "graph.bin"))
	if errors.Is(err, fs.ErrNotExist) {
		slog.Warn("no road graph; skipping the Karachi cases (run: go run ./cmd/ingest)")
		return cases, nil
	}
	if err != nil {
		return nil, err
	}
	sss, err := sssCases(g)
	if err != nil {
		return nil, err
	}
	incremental, err := incrementalCases(g, dataDir)
	if err != nil {
		return nil, err
	}
	cases = append(cases, sss...)
	cases = append(cases, pointToPointCase(g, "dijkstra"), pointToPointCase(g, "astar"), pointToPointCase(g, "alt"),
		rerouteCase(g))
	return append(cases, incremental...), nil
}

func sizes(ns ...int) []size {
	out := make([]size, len(ns))
	for i, n := range ns {
		out[i] = size{n: n}
	}
	return out
}

func sortCases() []benchCase {
	sorts := []struct {
		name string
		sort func([]int, func(a, b int) int)
		t    theory
	}{
		{"merge", sorting.Merge[int], nLogN}, {"quick", sorting.Quick[int], nLogN}, {"heap", sorting.Heap[int], nLogN},
		{"insertion", sorting.Insertion[int], nSquared}, {"selection", sorting.Selection[int], nSquared},
		{"bubble", sorting.Bubble[int], nSquared},
	}
	var cases []benchCase
	for _, s := range sorts {
		ns := sizes(1_000, 10_000, 100_000, 1_000_000)
		if s.t.name == nSquared.name {
			ns = sizes(1_000, 2_000, 4_000, 8_000)
		}
		cases = append(cases, benchCase{"sort/" + s.name, s.t, ns, sortRun(s.sort, randomInts)})
	}
	return append(cases,
		benchCase{"sort/quick-fixed-pivot-sorted", nSquared, sizes(1_000, 2_000, 4_000, 8_000), sortRun(sorting.QuickFixedPivot[int], sortedInts)},
		benchCase{"sort/quick-randomized-sorted", nLogN, sizes(1_000, 2_000, 4_000, 8_000), sortRun(sorting.Quick[int], sortedInts)},
	)
}

func randomInts(n int) []int { return rand.New(rand.NewPCG(1, uint64(n))).Perm(n) }

func sortedInts(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	return s
}

func sortRun(sort func([]int, func(a, b int) int), input func(n int) []int) func(size) func() error {
	return func(s size) func() error {
		in, work := input(s.n), make([]int, s.n)
		return func() error {
			copy(work, in)
			sort(work, cmp.Compare[int])
			return nil
		}
	}
}

func heapCase() benchCase {
	return benchCase{"heap/push-pop-all", nLogN, sizes(1_000, 10_000, 100_000, 1_000_000), func(s size) func() error {
		rng := rand.New(rand.NewPCG(2, uint64(s.n)))
		keys := make([]float64, s.n)
		for i := range keys {
			keys[i] = rng.Float64()
		}
		return func() error {
			h := pq.NewMinHeap(s.n)
			for id, k := range keys {
				h.Push(int32(id), k)
			}
			for h.Len() > 0 {
				h.PopMin()
			}
			return nil
		}
	}}
}

func allPairsCase(name string, t theory, solve func(*apsp.Digraph) (*apsp.Matrix, error)) benchCase {
	const perVertex = 16
	var ss []size
	for _, n := range []int{50, 100, 200, 400, 800} {
		ss = append(ss, size{n: n, m: n * perVertex})
	}
	return benchCase{"apsp/" + name, t, ss, func(s size) func() error {
		rng := rand.New(rand.NewPCG(3, uint64(s.n)))
		edges := make([]apsp.Edge, 0, s.m)
		for u := range int32(s.n) {
			for range perVertex {
				edges = append(edges, apsp.Edge{From: u, To: int32(rng.IntN(s.n)), Weight: float64(1 + rng.IntN(600))})
			}
		}
		d, err := apsp.NewDigraph(s.n, edges)
		return func() error {
			if err != nil {
				return err
			}
			_, err := solve(d)
			return err
		}
	}}
}

func dispatchCase(name string) benchCase {
	return benchCase{name, measured, sizes(5, 10, 20, 30), func(s size) func() error {
		in, w := dispatchInput(rand.New(rand.NewPCG(4, uint64(s.n))), s.n, 2*s.n, 20), dispatch.DefaultWeights()
		if name == "dispatch/greedy" {
			return func() error { dispatch.GreedyNearest(in, w); return nil }
		}
		return func() error { _, err := dispatch.LP(in, w); return err }
	}}
}

func dispatchInput(rng *rand.Rand, units, calls, facilities int) dispatch.Input {
	var in dispatch.Input
	times := func(n, maxSec int) []float64 {
		row := make([]float64, n)
		for i := range row {
			row[i] = float64(60 + rng.IntN(maxSec))
		}
		return row
	}
	for f := range facilities {
		in.Facilities = append(in.Facilities, dispatch.Facility{ID: f, Capacity: 20 + rng.IntN(60)})
	}
	for u := range units {
		in.Units = append(in.Units, dispatch.Unit{ID: u})
		in.UnitToCall = append(in.UnitToCall, times(calls, 1800))
	}
	for c := range calls {
		in.Calls = append(in.Calls, triage.Call{ID: c, Score: float64(2 + rng.IntN(15)), People: 1 + rng.IntN(10)})
		in.CallToFacility = append(in.CallToFacility, times(facilities, 1200))
	}
	return in
}

func loadGraph(path string) (*graph.Graph, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return graph.Decode(f)
}

type rootedGraph struct {
	g    *graph.Graph
	root int32
}

type sssSpec struct {
	name   string
	theory theory
	ns     []int
	search func(g *graph.Graph, root int32)
}

func sssCases(g *graph.Graph) ([]benchCase, error) {
	heap := func(g *graph.Graph, root int32) { route.Dijkstra(g, root, route.NoTarget, route.BaseTime(g)) }
	array := func(g *graph.Graph, root int32) { route.DijkstraArray(g, root, route.NoTarget, route.BaseTime(g)) }
	small := []int{2_000, 4_000, 8_000, 16_000}
	specs := []sssSpec{
		{"dijkstra/karachi-all-vertices", graphLogV, []int{12_500, 25_000, 50_000, 100_000, g.NumVertices()}, heap},
		{"dijkstra-heap/karachi-small", graphLogV, small, heap},
		{"dijkstra-array/karachi-small", vSquared, small, array},
	}
	cases := make([]benchCase, len(specs))
	for i, spec := range specs {
		c, err := sssCase(g, spec)
		if err != nil {
			return nil, err
		}
		cases[i] = c
	}
	return cases, nil
}

func sssCase(g *graph.Graph, spec sssSpec) (benchCase, error) {
	centre, _, _ := geo.NewIndex(g.Lat, g.Lon).Nearest(karachiCentre)
	var ss []size
	balls := map[int]rootedGraph{}
	for _, n := range spec.ns {
		b, err := ball(g, centre, n)
		if err != nil {
			return benchCase{}, err
		}
		balls[b.g.NumVertices()] = b
		ss = append(ss, size{n: b.g.NumVertices(), m: b.g.NumEdges()})
	}
	return benchCase{spec.name, spec.theory, ss, func(s size) func() error {
		b := balls[s.n]
		return func() error { spec.search(b.g, b.root); return nil }
	}}, nil
}

func ball(g *graph.Graph, centre int32, n int) (rootedGraph, error) {
	keep := make([]bool, g.NumVertices())
	keep[centre] = true
	queue := []int32{centre}
	for kept := 1; len(queue) > 0 && kept < n; queue = queue[1:] {
		u := queue[0]
		for e := g.Offset[u]; e < g.Offset[u+1] && kept < n; e++ {
			if v := g.Target[e]; !keep[v] {
				keep[v], kept, queue = true, kept+1, append(queue, v)
			}
		}
	}
	sub, oldToNew, err := g.Induced(keep)
	if err != nil {
		return rootedGraph{}, fmt.Errorf("ball of %d vertices: %w", n, err)
	}
	return rootedGraph{g: sub, root: oldToNew[centre]}, nil
}

func queries(g *graph.Graph) [][2]int32 {
	rng := rand.New(rand.NewPCG(5, 6))
	qs := make([][2]int32, 50)
	for i := range qs {
		qs[i] = [2]int32{int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))}
	}
	return qs
}

func pointToPointCase(g *graph.Graph, algo string) benchCase {
	w := route.BaseTime(g)
	search := func(s, t int32) { route.Dijkstra(g, s, t, w) }
	switch algo {
	case "astar":
		astar := route.NewAStar(g)
		search = func(s, t int32) { astar.Search(s, t, w) }
	case "alt":
		alt := route.NewLandmarks(g, route.DefaultLandmarks, flood.LowerBound)
		search = func(s, t int32) { alt.Search(s, t, w) }
	}
	return benchCase{algo + "/karachi-50-queries", measured, []size{{n: g.NumVertices(), m: g.NumEdges()}}, func(size) func() error {
		qs := queries(g)
		return func() error {
			for _, q := range qs {
				search(q[0], q[1])
			}
			return nil
		}
	}}
}

func rerouteCase(g *graph.Graph) benchCase {
	dry := flood.DrySnapshot(g.NumEdges(), time.Time{})
	return benchCase{"reroute/karachi-200-routes", perWorker, sizes(1, 2, 4, 8), func(s size) func() error {
		planner := reroute.NewPlanner(g, reroute.Options{Workers: s.n})
		rng := rand.New(rand.NewPCG(7, 8))
		routes := make([]reroute.Route, 200)
		for i := range routes {
			routes[i] = reroute.Route{Source: int32(rng.IntN(g.NumVertices())), Target: int32(rng.IntN(g.NumVertices())), Vehicle: flood.Car}
		}
		return func() error {
			_, err := planner.Recompute(context.Background(), routes, dry, time.Time{})
			return err
		}
	}}
}
