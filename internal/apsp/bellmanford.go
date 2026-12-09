// Bellman-Ford (CLRS 24.1): relax every edge V-1 times, O(VE), correct with negative weights. A round with no change
// ends it early. One more relaxable edge after V-1 rounds means a negative cycle reachable from the source, reported
// as ErrNegativeCycle; a negative cycle the source cannot reach does not affect its distances and is not reported.

package apsp

import "math"

func BellmanFord(d *Digraph, source int32) ([]float64, error) {
	n := d.NumVertices()
	dist := make([]float64, n)
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	dist[source] = 0
	for range n - 1 {
		if !relaxAll(d, dist) {
			return dist, nil
		}
	}
	if relaxAll(d, dist) {
		return nil, ErrNegativeCycle
	}
	return dist, nil
}

func relaxAll(d *Digraph, dist []float64) bool {
	changed := false
	for u := range int32(d.NumVertices()) {
		if math.IsInf(dist[u], 1) {
			continue
		}
		for e := d.g.Offset[u]; e < d.g.Offset[u+1]; e++ {
			if v := d.g.Target[e]; dist[u]+d.weight[e] < dist[v] {
				dist[v], changed = dist[u]+d.weight[e], true
			}
		}
	}
	return changed
}
