// ALT is A* with landmarks and the triangle inequality (Goldberg and Harrelson, "Computing the shortest path: A*
// search meets graph theory", SODA 2005). NewLandmarks picks k landmarks by farthest-point selection (each one the
// vertex farthest from those already chosen) and stores every vertex's distance from and to each landmark under a
// lower-bound weight. For a target t, h(v) = max over landmarks L of max(d(L,t) - d(L,v), d(v,L) - d(t,L)), which
// never overestimates d(v,t) as long as the search weight is at least the lower bound on every edge; flooding only
// raises weights, so one preprocessing serves every flood snapshot. The lower bound is built per graph because the
// distances to a landmark come from a Dijkstra over the reversed graph, whose edges are numbered differently.
// Distances that are +Inf (a landmark that cannot reach v or be reached from it) give no bound and are skipped.
// h is scaled by heuristicSafety like A*'s, because stored edge times are float32. Preprocessing is 2k + 1 Dijkstra
// runs and 2k float64s per vertex; each step of a search costs O(k) more than Dijkstra's. On Karachi over 300 random
// pairs, DefaultLandmarks = 16 settles 11.4% of Dijkstra's vertices against A*'s 59.6% (8 landmarks: 16.9%), for
// about 3 s of preprocessing and 52 MB.

package route

import (
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

const DefaultLandmarks = 16

type Landmarks struct {
	g        *graph.Graph
	vertices []int32
	from     [][]float64
	to       [][]float64
}

func NewLandmarks(g *graph.Graph, k int, lower func(*graph.Graph) Weight) *Landmarks {
	l := &Landmarks{g: g}
	if g.NumVertices() == 0 {
		return l
	}
	rev := g.Reverse()
	nearest := Dijkstra(g, 0, NoTarget, lower(g)).Dist
	for range min(k, g.NumVertices()) {
		mark := farthest(nearest)
		l.vertices = append(l.vertices, mark)
		from := Dijkstra(g, mark, NoTarget, lower(g)).Dist
		l.from = append(l.from, from)
		l.to = append(l.to, Dijkstra(rev, mark, NoTarget, lower(rev)).Dist)
		for v, d := range from {
			nearest[v] = min(nearest[v], d)
		}
	}
	return l
}

func farthest(dist []float64) int32 {
	best := int32(0)
	for v, d := range dist {
		if !math.IsInf(d, 1) && (math.IsInf(dist[best], 1) || d > dist[best]) {
			best = int32(v)
		}
	}
	return best
}

func (l *Landmarks) Vertices() []int32 { return l.vertices }

func (l *Landmarks) Search(source, target int32, w Weight) *Tree {
	return l.searcher(target, w).run(source, func(v int32) bool { return v == target })
}

func (l *Landmarks) searcher(target int32, w Weight) *searcher {
	return newSearcher(l.g, w, func(v int32) float64 { return l.bound(v, target) * heuristicSafety })
}

func (l *Landmarks) bound(v, t int32) float64 {
	best := 0.0
	for i := range l.vertices {
		from, to := l.from[i], l.to[i]
		if gap := from[t] - from[v]; !math.IsInf(from[t], 0) && !math.IsInf(from[v], 0) && gap > best {
			best = gap
		}
		if gap := to[v] - to[t]; !math.IsInf(to[v], 0) && !math.IsInf(to[t], 0) && gap > best {
			best = gap
		}
	}
	return best
}
