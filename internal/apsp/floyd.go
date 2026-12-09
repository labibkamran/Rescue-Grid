// Floyd-Warshall (CLRS 25.2): dynamic programming over intermediate vertices, d_ij(k) = min(d_ij(k-1),
// d_ik(k-1) + d_kj(k-1)), updated in place in one n*n array, Θ(V'^3) time and Θ(V'^2) space. A row whose d_ik is +Inf
// cannot improve through k and is skipped, which saves most of the work on a sparse graph without changing the
// result. A negative diagonal entry afterwards means a negative cycle, reported as ErrNegativeCycle.

package apsp

import "math"

func FloydWarshall(d *Digraph) (*Matrix, error) {
	n := d.NumVertices()
	m := newMatrix(n)
	for u := range int32(n) {
		for e := d.g.Offset[u]; e < d.g.Offset[u+1]; e++ {
			v := d.g.Target[e]
			if at := int(u)*n + int(v); d.weight[e] < m.Dist[at] {
				m.Dist[at], m.pred[at] = d.weight[e], u
			}
		}
	}
	for k := range n {
		for i := range n {
			dik := m.Dist[i*n+k]
			if math.IsInf(dik, 1) {
				continue
			}
			relaxRow(m, i, k, dik)
		}
	}
	for i := range n {
		if m.Dist[i*n+i] < 0 {
			return nil, ErrNegativeCycle
		}
	}
	return m, nil
}

func relaxRow(m *Matrix, i, k int, dik float64) {
	n := m.N
	row, viaK := m.Dist[i*n:(i+1)*n], m.Dist[k*n:(k+1)*n]
	for j := range n {
		if candidate := dik + viaK[j]; candidate < row[j] {
			row[j], m.pred[i*n+j] = candidate, m.pred[k*n+j]
		}
	}
}
