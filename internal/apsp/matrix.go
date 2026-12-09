// Matrix is a dense all-pairs result: Dist[i*N+j] is the shortest distance from i to j (+Inf when unreachable) and a
// predecessor matrix rebuilds paths, pred[i*N+j] being the vertex before j on a shortest i -> j path (CLRS 25.2).

package apsp

import "math"

type Matrix struct {
	N    int
	Dist []float64
	pred []int32
}

func newMatrix(n int) *Matrix {
	m := &Matrix{N: n, Dist: make([]float64, n*n), pred: make([]int32, n*n)}
	for i := range m.Dist {
		m.Dist[i], m.pred[i] = math.Inf(1), -1
	}
	for i := range n {
		m.Dist[i*n+i] = 0
	}
	return m
}

func (m *Matrix) At(i, j int32) float64 { return m.Dist[int(i)*m.N+int(j)] }

func (m *Matrix) Path(i, j int32) ([]int32, bool) {
	if math.IsInf(m.At(i, j), 1) {
		return nil, false
	}
	path := []int32{j}
	for v := j; v != i; {
		v = m.pred[int(i)*m.N+int(v)]
		path = append(path, v)
	}
	for a, b := 0, len(path)-1; a < b; a, b = a+1, b-1 {
		path[a], path[b] = path[b], path[a]
	}
	return path, true
}
