// Cross-checks of the three all-pairs methods (project document, Testing: "Floyd Warshall vs Johnson vs repeated
// Dijkstra ... all three matrices equal") and of Bellman-Ford on its own, on random digraphs from randomEdges. The
// benchmark times the three methods on one dense 150-vertex digraph.

package apsp_test

import (
	"errors"
	"math"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/apsp"
)

func checkSameMatrix(t *testing.T, name string, got, want *apsp.Matrix) {
	t.Helper()
	for i := range want.Dist {
		g, w := got.Dist[i], want.Dist[i]
		if math.IsInf(g, 1) != math.IsInf(w, 1) || (!math.IsInf(w, 1) && math.Abs(g-w) > 1e-9) {
			t.Fatalf("%s: entry (%d, %d) = %v, Floyd-Warshall has %v", name, i/want.N, i%want.N, g, w)
		}
	}
}

func TestJohnsonAndRepeatedDijkstraMatchFloydWarshall(t *testing.T) {
	tests := []struct {
		name string
		seed uint64
		n    int
	}{
		{"8 vertices", 11, 8},
		{"40 vertices", 12, 40},
		{"120 vertices", 13, 120},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edges := randomEdges(tt.seed, tt.n, false)
			d := mustDigraph(t, tt.n, edges)

			floyd, errF := apsp.FloydWarshall(d)
			johnson, errJ := apsp.Johnson(d)
			repeated, errR := apsp.RepeatedDijkstra(d)

			if errF != nil || errJ != nil || errR != nil {
				t.Fatalf("errors: floyd %v, johnson %v, repeated %v", errF, errJ, errR)
			}
			checkSameMatrix(t, "johnson", johnson, floyd)
			checkSameMatrix(t, "repeated dijkstra", repeated, floyd)
			checkMatrix(t, johnson, edges, floydRows(floyd))
		})
	}
}

func TestJohnsonHandlesNegativeEdges(t *testing.T) {
	tests := []struct {
		name string
		seed uint64
		n    int
	}{
		{"8 vertices", 21, 8},
		{"60 vertices", 22, 60},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edges := randomEdges(tt.seed, tt.n, true)
			d := mustDigraph(t, tt.n, edges)

			floyd, errF := apsp.FloydWarshall(d)
			johnson, errJ := apsp.Johnson(d)
			_, errR := apsp.RepeatedDijkstra(d)

			if errF != nil || errJ != nil || !errors.Is(errR, apsp.ErrNegativeWeight) {
				t.Fatalf("errors: floyd %v, johnson %v, repeated %v (want ErrNegativeWeight)", errF, errJ, errR)
			}
			checkSameMatrix(t, "johnson", johnson, floyd)
			checkMatrix(t, johnson, edges, floydRows(floyd))
		})
	}
}

func floydRows(m *apsp.Matrix) [][]float64 {
	rows := make([][]float64, m.N)
	for i := range rows {
		rows[i] = m.Dist[i*m.N : (i+1)*m.N]
	}
	return rows
}

func TestBellmanFordMatchesBruteForce(t *testing.T) {
	edges := randomEdges(31, 7, true)

	dist, err := apsp.BellmanFord(mustDigraph(t, 7, edges), 2)

	want := bruteForce(7, edges)[2]
	if err != nil {
		t.Fatal(err)
	}
	for v := range want {
		if math.IsInf(want[v], 1) != math.IsInf(dist[v], 1) || (!math.IsInf(want[v], 1) && math.Abs(dist[v]-want[v]) > 1e-9) {
			t.Errorf("dist[%d] = %v, want %v", v, dist[v], want[v])
		}
	}
}

func TestNegativeCycles(t *testing.T) {
	cycle := []apsp.Edge{{From: 0, To: 1, Weight: 2}, {From: 1, To: 2, Weight: -4}, {From: 2, To: 0, Weight: 1}, {From: 3, To: 0, Weight: 1}}
	d := mustDigraph(t, 5, cycle)

	_, errJohnson := apsp.Johnson(d)
	_, errFromInside := apsp.BellmanFord(d, 3)
	dist, errFromOutside := apsp.BellmanFord(d, 4)

	if !errors.Is(errJohnson, apsp.ErrNegativeCycle) || !errors.Is(errFromInside, apsp.ErrNegativeCycle) {
		t.Errorf("johnson %v, bellman-ford from 3 %v; want both to report the cycle", errJohnson, errFromInside)
	}
	if errFromOutside != nil || dist[4] != 0 || !math.IsInf(dist[0], 1) {
		t.Errorf("bellman-ford from 4 = %v %v, want no error: the cycle is unreachable from 4", dist, errFromOutside)
	}
}

func BenchmarkAllPairs(b *testing.B) {
	d, err := apsp.NewDigraph(150, randomEdges(5, 150, false))
	if err != nil {
		b.Fatal(err)
	}
	solvers := map[string]func(*apsp.Digraph) (*apsp.Matrix, error){
		"floyd-warshall": apsp.FloydWarshall, "johnson": apsp.Johnson, "repeated-dijkstra": apsp.RepeatedDijkstra,
	}
	for name, solve := range solvers {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if _, err := solve(d); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
