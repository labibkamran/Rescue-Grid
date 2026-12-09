// Components labels the weakly connected components of the road graph with an iterative depth-first search, treating
// every road as two-way. The DFS keeps its own stack instead of recursing so 200,000+ vertices cannot overflow the
// goroutine stack (project document, section 1). Runs in O(V + E) time and O(V) extra space.

package graph

type ComponentLabels struct {
	Label []int32
	Size  []int32
}

func (g *Graph) Components() ComponentLabels {
	rev := g.Reverse()
	n := g.NumVertices()
	cl := ComponentLabels{Label: make([]int32, n)}
	for i := range cl.Label {
		cl.Label[i] = -1
	}
	stack := make([]int32, 0, 1024)
	for start := range int32(n) {
		if cl.Label[start] != -1 {
			continue
		}
		id := int32(len(cl.Size))
		cl.Label[start] = id
		stack = append(stack[:0], start)
		size := int32(0)
		for len(stack) > 0 {
			v := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++
			stack = pushUnlabelled(g, v, id, cl.Label, stack)
			stack = pushUnlabelled(rev, v, id, cl.Label, stack)
		}
		cl.Size = append(cl.Size, size)
	}
	return cl
}

func (cl ComponentLabels) Largest() int32 {
	best := int32(-1)
	for id, size := range cl.Size {
		if best == -1 || size > cl.Size[best] {
			best = int32(id)
		}
	}
	return best
}

func pushUnlabelled(g *Graph, v, id int32, label, stack []int32) []int32 {
	for e := g.Offset[v]; e < g.Offset[v+1]; e++ {
		w := g.Target[e]
		if label[w] == -1 {
			label[w] = id
			stack = append(stack, w)
		}
	}
	return stack
}
