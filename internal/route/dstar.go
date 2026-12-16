// Incremental is D* Lite (Koenig and Likhachev, "D* Lite", AAAI 2002) for one fixed target: it repairs a route
// after edge weights change instead of searching again from scratch. It searches backwards from the target, keeping
// for every vertex dist (its current estimate of the cost to the target) and rhs (the one-step lookahead, the
// minimum over outgoing edges of weight plus the successor's dist). A vertex is consistent when the two are equal;
// only inconsistent vertices sit in the heap. Reweight marks the tail of each changed edge for a fresh lookahead,
// and the next Route processes inconsistent vertices in key order until the source is consistent and no queued key
// is at or below the source's, so the work done is proportional to the region whose distances actually changed.
// Weights may rise (a road floods or closes) or fall (it reopens) but must stay strictly positive, as the paper
// assumes: a zero-weight cycle lets its vertices keep each other's stale distance after their exits get slower.
// Karachi's shortest edge takes 1.3 ms and flood multipliers are at least 1, so engine weights always qualify.
//
// Because the search runs from the target, the source can move between calls (a vehicle driving along its route)
// without invalidating anything. This version uses the zero heuristic, so the key of a vertex is min(dist, rhs):
// D* Lite's k_m correction for a moving source is always zero and its two-part key collapses to one number, which
// keeps it on the engine's own min-heap. Processing ties with the source's key as well (not only smaller keys)
// leaves every vertex with key at most dist(source) consistent, so following edges with weight + dist(next) equal to
// dist(here) strictly lowers dist at each step and reaches the target. An Incremental holds 2V float64s and an incoming-edge index of E int32s; it is not safe for concurrent
// use. The reroute package keeps the project document's recompute-on-change design (section 5); this structure is
// the stretch comparison that cmd/bench measures against a fresh A* after each flood update.

package route

import (
	"math"
	"slices"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/pq"
)

type Incremental struct {
	g        *graph.Graph
	target   int32
	w        Weight
	edgeFrom []int32
	inOffset []int32
	inEdge   []int32
	dist     []float64
	rhs      []float64
	heap     *pq.MinHeap
	Settled  int
}

func NewIncremental(g *graph.Graph, target int32, w Weight) *Incremental {
	n := g.NumVertices()
	d := &Incremental{g: g, target: target, w: w, dist: make([]float64, n), rhs: make([]float64, n), heap: pq.NewMinHeap(n)}
	for v := range d.dist {
		d.dist[v], d.rhs[v] = math.Inf(1), math.Inf(1)
	}
	d.indexIncoming()
	d.rhs[target] = 0
	d.heap.Push(target, 0)
	return d
}

func (d *Incremental) indexIncoming() {
	g := d.g
	d.edgeFrom = make([]int32, g.NumEdges())
	d.inOffset = make([]int32, g.NumVertices()+1)
	for u := range int32(g.NumVertices()) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			d.edgeFrom[e] = u
			d.inOffset[g.Target[e]+1]++
		}
	}
	for v := 1; v < len(d.inOffset); v++ {
		d.inOffset[v] += d.inOffset[v-1]
	}
	next := slices.Clone(d.inOffset[:g.NumVertices()])
	d.inEdge = make([]int32, g.NumEdges())
	for e, v := range g.Target {
		d.inEdge[next[v]] = int32(e)
		next[v]++
	}
}

func (d *Incremental) Reweight(w Weight, changed []int32) {
	d.w = w
	for _, e := range changed {
		d.refresh(d.edgeFrom[e])
	}
}

func (d *Incremental) Route(source int32) (vertices, edges []int32, cost float64, ok bool) {
	d.Settled = 0
	d.settle(source)
	if math.IsInf(d.dist[source], 1) {
		return nil, nil, d.dist[source], false
	}
	vertices, edges, ok = d.walk(source)
	return vertices, edges, d.dist[source], ok
}

func (d *Incremental) settle(source int32) {
	for d.heap.Len() > 0 {
		u, key := d.heap.PeekMin()
		if key > d.key(source) && d.dist[source] == d.rhs[source] {
			return
		}
		d.heap.PopMin()
		d.Settled++
		if d.dist[u] > d.rhs[u] {
			d.dist[u] = d.rhs[u]
			d.lowerPredecessors(u)
			continue
		}
		d.dist[u] = math.Inf(1)
		d.refresh(u)
		for i := d.inOffset[u]; i < d.inOffset[u+1]; i++ {
			d.refresh(d.edgeFrom[d.inEdge[i]])
		}
	}
}

func (d *Incremental) lowerPredecessors(u int32) {
	for i := d.inOffset[u]; i < d.inOffset[u+1]; i++ {
		e := d.inEdge[i]
		p := d.edgeFrom[e]
		if candidate := d.w(e) + d.dist[u]; p != d.target && candidate < d.rhs[p] {
			d.rhs[p] = candidate
			d.queue(p)
		}
	}
}

func (d *Incremental) refresh(u int32) {
	if u != d.target {
		best := math.Inf(1)
		for e := d.g.Offset[u]; e < d.g.Offset[u+1]; e++ {
			best = min(best, d.w(e)+d.dist[d.g.Target[e]])
		}
		d.rhs[u] = best
	}
	d.queue(u)
}

func (d *Incremental) queue(u int32) {
	consistent, queued := d.dist[u] == d.rhs[u], d.heap.Contains(u)
	switch {
	case consistent && queued:
		d.heap.Remove(u)
	case consistent:
	case queued:
		d.heap.Update(u, d.key(u))
	default:
		d.heap.Push(u, d.key(u))
	}
}

func (d *Incremental) key(v int32) float64 { return min(d.dist[v], d.rhs[v]) }

func (d *Incremental) walk(source int32) (vertices, edges []int32, ok bool) {
	vertices = []int32{source}
	for u := source; u != d.target; u = d.g.Target[edges[len(edges)-1]] {
		e := d.tightEdge(u)
		if e == -1 {
			return nil, nil, false
		}
		vertices, edges = append(vertices, d.g.Target[e]), append(edges, e)
	}
	return vertices, edges, true
}

func (d *Incremental) tightEdge(u int32) int32 {
	for e := d.g.Offset[u]; e < d.g.Offset[u+1]; e++ {
		if d.w(e)+d.dist[d.g.Target[e]] == d.dist[u] {
			return e
		}
	}
	return -1
}
