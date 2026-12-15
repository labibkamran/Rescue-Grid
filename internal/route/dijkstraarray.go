// DijkstraArray is the textbook O(V^2 + E) Dijkstra with no heap: each round scans every vertex for the closest one
// not yet settled (Week 7). It exists for the head-to-head benchmark against the heap version: on a dense graph, where
// E nears V^2, the scan wins; on a road graph, where E is a few times V, the heap's O((V + E) log V) wins by far.
// It returns the same Tree as Dijkstra, so the two are interchangeable and checked against each other.

package route

import (
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func DijkstraArray(g *graph.Graph, source, target int32, w Weight) *Tree {
	t := newTree(g.NumVertices())
	settled := make([]bool, g.NumVertices())
	t.Dist[source] = 0
	for u := closestUnsettled(t.Dist, settled); u >= 0; u = closestUnsettled(t.Dist, settled) {
		settled[u] = true
		t.Settled++
		if u == target {
			t.Reached = u
			break
		}
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			v := g.Target[e]
			if candidate := t.Dist[u] + w(e); candidate < t.Dist[v] {
				t.Relaxed++
				t.Dist[v], t.parentVertex[v], t.parentEdge[v] = candidate, u, e
			}
		}
	}
	return t
}

func closestUnsettled(dist []float64, settled []bool) int32 {
	best, bestDist := int32(-1), math.Inf(1)
	for v, d := range dist {
		if !settled[v] && d < bestDist {
			best, bestDist = int32(v), d
		}
	}
	return best
}
