// Johnson (CLRS 25.3): add a vertex s with a zero-weight edge to every vertex, run Bellman-Ford from s for
// potentials h, reweight w'(u, v) = w(u, v) + h(u) - h(v) >= 0, run Dijkstra from every vertex on w', and undo the
// reweighting, d(u, v) = d'(u, v) - h(u) + h(v). O(V'E' log V') with the binary heap, best on a sparse corridor graph.
// Dijkstra is route.Dijkstra on the digraph's CSR structure, the same code that routes on the road graph.
//
// Reweighted values can come out a few ulps below zero from rounding; they are clamped to 0 so Dijkstra's
// non-negative invariant holds. RepeatedDijkstra is the same loop with h = 0, valid only without negative edges, and
// serves as the third independent method in the cross-checks (project document, Testing).

package apsp

import (
	"errors"
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/route"
)

var ErrNegativeWeight = errors.New("negative edge weight needs Johnson or Floyd-Warshall")

func Johnson(d *Digraph) (*Matrix, error) {
	h, err := potentials(d)
	if err != nil {
		return nil, err
	}
	return dijkstraAll(d, h), nil
}

func RepeatedDijkstra(d *Digraph) (*Matrix, error) {
	for _, w := range d.weight {
		if w < 0 {
			return nil, ErrNegativeWeight
		}
	}
	return dijkstraAll(d, make([]float64, d.NumVertices())), nil
}

func potentials(d *Digraph) ([]float64, error) {
	n := d.NumVertices()
	edges := make([]Edge, 0, d.NumEdges()+n)
	for u := range int32(n) {
		for e := d.g.Offset[u]; e < d.g.Offset[u+1]; e++ {
			edges = append(edges, Edge{From: u, To: d.g.Target[e], Weight: d.weight[e]})
		}
		edges = append(edges, Edge{From: int32(n), To: u})
	}
	augmented, err := NewDigraph(n+1, edges)
	if err != nil {
		return nil, err
	}
	h, err := BellmanFord(augmented, int32(n))
	if err != nil {
		return nil, err
	}
	return h[:n], nil
}

func dijkstraAll(d *Digraph, h []float64) *Matrix {
	n := d.NumVertices()
	reweighted := make([]float64, d.NumEdges())
	for u := range int32(n) {
		for e := d.g.Offset[u]; e < d.g.Offset[u+1]; e++ {
			reweighted[e] = max(0, d.weight[e]+h[u]-h[d.g.Target[e]])
		}
	}
	weight := func(e int32) float64 { return reweighted[e] }
	m := newMatrix(n)
	for u := range int32(n) {
		tree := route.Dijkstra(d.g, u, route.NoTarget, weight)
		for v := range int32(n) {
			if !math.IsInf(tree.Dist[v], 1) {
				m.Dist[int(u)*n+int(v)] = tree.Dist[v] - h[u] + h[v]
				m.pred[int(u)*n+int(v)] = tree.Parent(v)
			}
		}
	}
	return m
}
