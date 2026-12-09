// Tests for Floyd-Warshall against brute force on small random digraphs. randomEdges gives edges negative weights
// without creating a negative cycle: it draws weights of at least 1 and reweights them with random potentials,
// w(u, v) + p(u) - p(v), which leaves every cycle's total unchanged (at least 1, since a zero-weight cycle can round
// to slightly negative). Edges come shuffled, so weights must follow their edge into CSR order.

package apsp_test

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/apsp"
)

func randomEdges(seed uint64, n int, withNegative bool) []apsp.Edge {
	rng := rand.New(rand.NewPCG(seed, 99))
	potential := make([]float64, n)
	for i := range potential {
		if withNegative {
			potential[i] = rng.Float64() * 50
		}
	}
	var edges []apsp.Edge
	for u := range int32(n) {
		for v := range int32(n) {
			if u != v && rng.Float64() < 0.4 {
				w := float64(1+rng.IntN(20)) + potential[u] - potential[v]
				edges = append(edges, apsp.Edge{From: u, To: v, Weight: w})
			}
		}
	}
	rng.Shuffle(len(edges), func(i, j int) { edges[i], edges[j] = edges[j], edges[i] })
	return edges
}

func bruteForce(n int, edges []apsp.Edge) [][]float64 {
	dist := make([][]float64, n)
	for s := range n {
		dist[s] = make([]float64, n)
		for t := range dist[s] {
			dist[s][t] = math.Inf(1)
		}
		visited := make([]bool, n)
		var walk func(u int32, cost float64)
		walk = func(u int32, cost float64) {
			dist[s][u] = min(dist[s][u], cost)
			visited[u] = true
			for _, e := range edges {
				if e.From == u && !visited[e.To] {
					walk(e.To, cost+e.Weight)
				}
			}
			visited[u] = false
		}
		walk(int32(s), 0)
	}
	return dist
}

func mustDigraph(t *testing.T, n int, edges []apsp.Edge) *apsp.Digraph {
	t.Helper()
	d, err := apsp.NewDigraph(n, edges)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func checkMatrix(t *testing.T, m *apsp.Matrix, edges []apsp.Edge, want [][]float64) {
	t.Helper()
	for i := range int32(m.N) {
		for j := range int32(m.N) {
			got := m.At(i, j)
			if math.IsInf(want[i][j], 1) != math.IsInf(got, 1) || (!math.IsInf(got, 1) && math.Abs(got-want[i][j]) > 1e-9) {
				t.Fatalf("dist(%d, %d) = %v, want %v", i, j, got, want[i][j])
			}
			checkPath(t, m, edges, i, j)
		}
	}
}

func checkPath(t *testing.T, m *apsp.Matrix, edges []apsp.Edge, i, j int32) {
	t.Helper()
	path, ok := m.Path(i, j)
	if !ok {
		return
	}
	cost := 0.0
	for k := 1; k < len(path); k++ {
		cost += cheapestEdge(edges, path[k-1], path[k])
	}
	if path[0] != i || path[len(path)-1] != j || math.Abs(cost-m.At(i, j)) > 1e-9 {
		t.Fatalf("path(%d, %d) = %v costing %v, want a path from %d to %d costing %v", i, j, path, cost, i, j, m.At(i, j))
	}
}

func cheapestEdge(edges []apsp.Edge, u, v int32) float64 {
	best := math.Inf(1)
	for _, e := range edges {
		if e.From == u && e.To == v {
			best = min(best, e.Weight)
		}
	}
	return best
}

func TestFloydWarshallMatchesBruteForce(t *testing.T) {
	tests := []struct {
		name         string
		seed         uint64
		n            int
		withNegative bool
	}{
		{"single vertex", 1, 1, false},
		{"two vertices", 2, 2, false},
		{"five vertices", 3, 5, false},
		{"seven vertices", 4, 7, false},
		{"five vertices with negative edges", 5, 5, true},
		{"seven vertices with negative edges", 6, 7, true},
		{"eight vertices with negative edges", 7, 8, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edges := randomEdges(tt.seed, tt.n, tt.withNegative)

			m, err := apsp.FloydWarshall(mustDigraph(t, tt.n, edges))

			if err != nil {
				t.Fatal(err)
			}
			checkMatrix(t, m, edges, bruteForce(tt.n, edges))
		})
	}
}

func TestFloydWarshallKeepsCheapestParallelEdgeAndClosedEdges(t *testing.T) {
	edges := []apsp.Edge{{From: 0, To: 1, Weight: 9}, {From: 0, To: 1, Weight: 4}, {From: 1, To: 2, Weight: math.Inf(1)}}

	m, err := apsp.FloydWarshall(mustDigraph(t, 3, edges))

	if err != nil || m.At(0, 1) != 4 || !math.IsInf(m.At(0, 2), 1) {
		t.Errorf("= %v, dist(0,1) %v dist(0,2) %v; want 4 and unreachable", err, m.At(0, 1), m.At(0, 2))
	}
}

func TestFloydWarshallReportsNegativeCycles(t *testing.T) {
	tests := []struct {
		name  string
		edges []apsp.Edge
	}{
		{"three-vertex cycle of total -1", []apsp.Edge{{From: 0, To: 1, Weight: 2}, {From: 1, To: 2, Weight: -4}, {From: 2, To: 0, Weight: 1}}},
		{"negative self-loop", []apsp.Edge{{From: 0, To: 1, Weight: 1}, {From: 2, To: 2, Weight: -0.5}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := apsp.FloydWarshall(mustDigraph(t, 3, tt.edges))

			if !errors.Is(err, apsp.ErrNegativeCycle) {
				t.Errorf("err = %v, want ErrNegativeCycle", err)
			}
		})
	}
}

func TestNewDigraphRejectsInvalidEdges(t *testing.T) {
	tests := []struct {
		name string
		edge apsp.Edge
	}{
		{"NaN weight", apsp.Edge{From: 0, To: 1, Weight: math.NaN()}},
		{"minus infinity", apsp.Edge{From: 0, To: 1, Weight: math.Inf(-1)}},
		{"vertex out of range", apsp.Edge{From: 0, To: 5, Weight: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := apsp.NewDigraph(2, []apsp.Edge{tt.edge}); err == nil {
				t.Error("NewDigraph accepted the edge")
			}
		})
	}
}
