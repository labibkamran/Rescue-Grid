// Reachable runs a multi-source breadth-first search from all sources at once, following only edges for which open
// returns true, and marks every vertex it reaches. Run from every hospital over roads that are not closed, the
// vertices it misses are the stranded zones that need a boat rather than an ambulance (project document, section 1).
// Each vertex enters the queue at most once, so it runs in O(V + E).

package graph

func (g *Graph) Reachable(sources []int32, open func(e int32) bool) []bool {
	reached := make([]bool, g.NumVertices())
	queue := make([]int32, 0, len(sources))
	for _, s := range sources {
		if !reached[s] {
			reached[s] = true
			queue = append(queue, s)
		}
	}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			if v := g.Target[e]; !reached[v] && open(e) {
				reached[v] = true
				queue = append(queue, v)
			}
		}
	}
	return reached
}
