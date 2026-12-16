// Tests for the step tracer: the exact event sequence on a three-vertex graph, truncation that keeps the search
// exact, and on random geometric graphs that a full trace holds one extract per settled vertex and one improve per
// relaxation, with A* tracing fewer extractions than Dijkstra.

package route_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func triangle(t *testing.T) *graph.Graph {
	t.Helper()
	g, err := graph.Build(
		[]graph.Vertex{{Lat: 24.9, Lon: 67.0}, {Lat: 24.9, Lon: 67.01}, {Lat: 24.9, Lon: 67.02}},
		[]graph.Edge{{From: 0, To: 1, BaseTimeS: 1}, {From: 0, To: 2, BaseTimeS: 4}, {From: 1, To: 2, BaseTimeS: 1}})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestTraceDijkstraRecordsExtractionsAndImprovementsInOrder(t *testing.T) {
	g := triangle(t)

	trace := route.TraceDijkstra(g, 0, 2, route.BaseTime(g), 100)

	want := []route.Step{
		{Kind: route.StepExtract, Vertex: 0, From: -1, Key: 0, HeapSize: 0},
		{Kind: route.StepImprove, Vertex: 1, From: 0, Key: 1, HeapSize: 1},
		{Kind: route.StepImprove, Vertex: 2, From: 0, Key: 4, HeapSize: 2},
		{Kind: route.StepExtract, Vertex: 1, From: -1, Key: 1, HeapSize: 1},
		{Kind: route.StepImprove, Vertex: 2, From: 1, Key: 2, HeapSize: 1},
		{Kind: route.StepExtract, Vertex: 2, From: -1, Key: 2, HeapSize: 0},
	}
	if !reflect.DeepEqual(trace.Steps, want) || trace.Truncated {
		t.Errorf("steps = %+v (truncated %v), want %+v", trace.Steps, trace.Truncated, want)
	}
}

func TestTraceStopsRecordingButFinishesTheSearch(t *testing.T) {
	g := triangle(t)

	trace := route.TraceDijkstra(g, 0, 2, route.BaseTime(g), 3)

	path, _, ok := trace.Tree.PathTo(2)
	if len(trace.Steps) != 3 || !trace.Truncated || !ok || !slices.Equal(path, []int32{0, 1, 2}) {
		t.Errorf("%d steps, truncated %v, path %v; want 3 steps, truncated, and the full path 0 1 2",
			len(trace.Steps), trace.Truncated, path)
	}
}

func TestFullTracesMatchTheSearchCounters(t *testing.T) {
	g := geometricGraph(rand.New(rand.NewPCG(5, 6)), 400)
	w := route.BaseTime(g)

	dijkstra := route.TraceDijkstra(g, 0, 399, w, 1<<20)
	astar := route.NewAStar(g).Trace(0, 399, w, 1<<20)
	alt := route.NewLandmarks(g, 4, route.BaseTime).Trace(0, 399, w, 1<<20)

	for name, tr := range map[string]*route.Trace{"dijkstra": dijkstra, "astar": astar, "alt": alt} {
		if extracts, improves := countSteps(tr); extracts != tr.Tree.Settled || improves != tr.Tree.Relaxed {
			t.Errorf("%s: %d extracts, %d improves; want %d settled and %d relaxed", name, extracts, improves,
				tr.Tree.Settled, tr.Tree.Relaxed)
		}
	}
	if astar.Tree.Settled >= dijkstra.Tree.Settled || astar.Tree.Dist[399] != dijkstra.Tree.Dist[399] {
		t.Errorf("A* settled %d at cost %v, Dijkstra %d at %v; want fewer at the same cost",
			astar.Tree.Settled, astar.Tree.Dist[399], dijkstra.Tree.Settled, dijkstra.Tree.Dist[399])
	}
	if alt.Tree.Dist[399] != dijkstra.Tree.Dist[399] {
		t.Errorf("traced ALT cost %v, Dijkstra %v; want the same", alt.Tree.Dist[399], dijkstra.Tree.Dist[399])
	}
}

func countSteps(tr *route.Trace) (extracts, improves int) {
	for _, s := range tr.Steps {
		if s.Kind == route.StepExtract {
			extracts++
		} else {
			improves++
		}
	}
	return extracts, improves
}
