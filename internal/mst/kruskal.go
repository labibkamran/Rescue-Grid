// Package mst finds minimum spanning trees with Kruskal's algorithm (project document, section 11, a stretch goal:
// the cheapest set of corridors that keeps every relief camp connected for supply trucks). Edges are sorted by weight
// with the package sorting's merge sort, stable so equal weights keep input order and the tree is reproducible, then
// taken greedily whenever they join two different trees of a union-find forest. Union by rank with path halving makes
// each find amortised O(α(V)), so the whole run is O(E log E), dominated by the sort (CLRS 21 and 23.2). Edges of
// +Inf weight (closed roads) are left out; when the rest cannot connect every vertex the result is a spanning
// forest, and Components says how many trees it has.
package mst

import (
	"cmp"
	"fmt"
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/sorting"
)

type Edge struct {
	U, V   int32
	Weight float64
}

type Forest struct {
	Edges      []Edge
	Total      float64
	Components int
}

func Kruskal(n int, edges []Edge) (Forest, error) {
	usable := make([]Edge, 0, len(edges))
	for _, e := range edges {
		if e.U < 0 || int(e.U) >= n || e.V < 0 || int(e.V) >= n || math.IsNaN(e.Weight) {
			return Forest{}, fmt.Errorf("edge %d-%d (%v) is outside %d vertices or has no weight", e.U, e.V, e.Weight, n)
		}
		if !math.IsInf(e.Weight, 1) {
			usable = append(usable, e)
		}
	}
	sorting.Merge(usable, func(a, b Edge) int { return cmp.Compare(a.Weight, b.Weight) })
	trees := newUnionFind(n)
	forest := Forest{Components: n}
	for _, e := range usable {
		if trees.union(e.U, e.V) {
			forest.Edges = append(forest.Edges, e)
			forest.Total += e.Weight
			forest.Components--
		}
	}
	return forest, nil
}

type unionFind struct {
	parent []int32
	rank   []uint8
}

func newUnionFind(n int) *unionFind {
	uf := &unionFind{parent: make([]int32, n), rank: make([]uint8, n)}
	for i := range uf.parent {
		uf.parent[i] = int32(i)
	}
	return uf
}

func (uf *unionFind) find(v int32) int32 {
	for uf.parent[v] != v {
		uf.parent[v] = uf.parent[uf.parent[v]]
		v = uf.parent[v]
	}
	return v
}

func (uf *unionFind) union(a, b int32) bool {
	ra, rb := uf.find(a), uf.find(b)
	if ra == rb {
		return false
	}
	if uf.rank[ra] < uf.rank[rb] {
		ra, rb = rb, ra
	}
	uf.parent[rb] = ra
	if uf.rank[ra] == uf.rank[rb] {
		uf.rank[ra]++
	}
	return true
}
