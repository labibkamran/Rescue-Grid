// Package apsp computes all-pairs shortest paths on the small corridor graph that dispatch reads many times per
// minute (project document, section 6): Floyd-Warshall for dense graphs and Johnson (Bellman-Ford potentials, then
// Dijkstra from every vertex) for sparse ones. Their matrices must agree, which the tests and GET /api/apsp check.
//
// A Digraph is a CSR graph from package graph plus float64 weights stored by edge position, which graph.Build keeps
// in input order. Weights may be negative here, unlike on roads: real travel times never are, so on real data
// Bellman-Ford returns h = 0, and the synthetic negative-weight tests are what exercise Johnson's reweighting.
// +Inf marks a closed edge. The package imports only the standard library and the project's graph, pq and route.
package apsp

import (
	"errors"
	"fmt"
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

var (
	ErrNegativeCycle = errors.New("negative cycle")
	ErrInvalidEdge   = errors.New("invalid edge")
)

type Edge struct {
	From, To int32
	Weight   float64
}

type Digraph struct {
	g      *graph.Graph
	weight []float64
}

func NewDigraph(n int, edges []Edge) (*Digraph, error) {
	structure := make([]graph.Edge, len(edges))
	for i, e := range edges {
		if math.IsNaN(e.Weight) || math.IsInf(e.Weight, -1) {
			return nil, fmt.Errorf("%w %d: weight %v", ErrInvalidEdge, i, e.Weight)
		}
		structure[i] = graph.Edge{From: e.From, To: e.To}
	}
	g, err := graph.Build(make([]graph.Vertex, n), structure)
	if err != nil {
		return nil, err
	}
	weight := make([]float64, len(edges))
	next := append([]int32(nil), g.Offset[:n]...)
	for _, e := range edges {
		weight[next[e.From]] = e.Weight
		next[e.From]++
	}
	return &Digraph{g: g, weight: weight}, nil
}

func (d *Digraph) NumVertices() int { return d.g.NumVertices() }

func (d *Digraph) NumEdges() int { return d.g.NumEdges() }
