// Package route finds fastest paths on the road graph with Dijkstra and A*, both on the indexed binary heap from
// package pq, so O((V + E) log V) time and O(V) space (Week 7). Edge costs come from a Weight function: flooding,
// vehicle rules and closures are applied by the caller, and +Inf marks an edge that cannot be used.
//
// Correctness invariant (Week 7): weights are non-negative, so when a vertex is extracted from the heap its distance
// is final. A search with a target stops as soon as the target is extracted; with target NoTarget it settles every
// reachable vertex. Each search owns its arrays and only reads the graph, so searches can run concurrently.
package route

import (
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/pq"
)

const NoTarget int32 = -1

type Weight func(edge int32) float64

type Tree struct {
	Dist         []float64
	parentVertex []int32
	parentEdge   []int32
	Reached      int32
	Settled      int
	Relaxed      int
}

func BaseTime(g *graph.Graph) Weight {
	return func(e int32) float64 { return float64(g.BaseTime[e]) }
}

func Dijkstra(g *graph.Graph, source, target int32, w Weight) *Tree {
	return newSearcher(g, w, nil).run(source, func(v int32) bool { return v == target })
}

type searcher struct {
	g     *graph.Graph
	w     Weight
	h     func(v int32) float64
	heap  *pq.MinHeap
	tree  *Tree
	trace *Trace
}

func newSearcher(g *graph.Graph, w Weight, h func(v int32) float64) *searcher {
	return &searcher{g: g, w: w, h: h, heap: pq.NewMinHeap(g.NumVertices()), tree: newTree(g.NumVertices())}
}

func (s *searcher) run(source int32, isGoal func(v int32) bool) *Tree {
	return s.runFrom([]int32{source}, isGoal)
}

func (s *searcher) runFrom(sources []int32, isGoal func(v int32) bool) *Tree {
	for _, source := range sources {
		if s.tree.Dist[source] == 0 {
			continue
		}
		s.tree.Dist[source] = 0
		s.heap.Push(source, s.heuristic(source))
	}
	for s.heap.Len() > 0 {
		u, key := s.heap.PopMin()
		s.tree.Settled++
		if s.trace != nil {
			s.trace.record(Step{Kind: StepExtract, Vertex: u, From: -1, Key: key, HeapSize: s.heap.Len()})
		}
		if isGoal(u) {
			s.tree.Reached = u
			break
		}
		for e := s.g.Offset[u]; e < s.g.Offset[u+1]; e++ {
			s.relax(u, e)
		}
	}
	return s.tree
}

func (s *searcher) relax(u, e int32) {
	t, v := s.tree, s.g.Target[e]
	candidate := t.Dist[u] + s.w(e)
	if !(candidate < t.Dist[v]) {
		return
	}
	t.Relaxed++
	t.Dist[v], t.parentVertex[v], t.parentEdge[v] = candidate, u, e
	key := candidate + s.heuristic(v)
	if s.heap.Contains(v) {
		s.heap.DecreaseKey(v, key)
	} else {
		s.heap.Push(v, key)
	}
	if s.trace != nil {
		s.trace.record(Step{Kind: StepImprove, Vertex: v, From: u, Key: key, HeapSize: s.heap.Len()})
	}
}

func (s *searcher) heuristic(v int32) float64 {
	if s.h == nil {
		return 0
	}
	return s.h(v)
}

func newTree(n int) *Tree {
	t := &Tree{Dist: make([]float64, n), parentVertex: make([]int32, n), parentEdge: make([]int32, n), Reached: -1}
	for i := range t.Dist {
		t.Dist[i], t.parentVertex[i], t.parentEdge[i] = math.Inf(1), -1, -1
	}
	return t
}

func (t *Tree) Parent(v int32) int32 { return t.parentVertex[v] }

func (t *Tree) PathTo(target int32) (vertices, edges []int32, ok bool) {
	if math.IsInf(t.Dist[target], 1) {
		return nil, nil, false
	}
	for v := target; v != -1; v = t.parentVertex[v] {
		vertices = append(vertices, v)
		if t.parentEdge[v] != -1 {
			edges = append(edges, t.parentEdge[v])
		}
	}
	reverse(vertices)
	reverse(edges)
	return vertices, edges, true
}

func reverse(s []int32) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
