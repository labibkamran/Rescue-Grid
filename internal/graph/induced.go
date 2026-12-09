// Induced keeps the vertices marked in keep and every edge whose two endpoints are kept, renumbering vertices densely
// in their original order. The loader uses it to keep only the largest connected component (O1). The returned map
// sends each old vertex id to its new id, or -1 when the vertex was dropped. Runs in O(V + E).

package graph

import "fmt"

func (g *Graph) Induced(keep []bool) (*Graph, []int32, error) {
	if len(keep) != g.NumVertices() {
		return nil, nil, fmt.Errorf("keep has %d entries for %d vertices", len(keep), g.NumVertices())
	}
	sub, oldToNew := g.induced(keep)
	return sub, oldToNew, nil
}

func (g *Graph) LargestComponent() (*Graph, []int32) {
	cl := g.Components()
	largest := cl.Largest()
	keep := make([]bool, g.NumVertices())
	for v, label := range cl.Label {
		keep[v] = label == largest
	}
	return g.induced(keep)
}

func (g *Graph) induced(keep []bool) (*Graph, []int32) {
	oldToNew, vertices := renumber(g, keep)
	edges := make([]Edge, 0, g.NumEdges())
	for v := range int32(g.NumVertices()) {
		if oldToNew[v] == -1 {
			continue
		}
		for e := g.Offset[v]; e < g.Offset[v+1]; e++ {
			if to := oldToNew[g.Target[e]]; to != -1 {
				edges = append(edges, Edge{
					From: oldToNew[v], To: to, LengthM: g.LengthM[e], BaseTimeS: g.BaseTime[e], Class: g.RoadClass[e],
				})
			}
		}
	}
	return assemble(vertices, edges), oldToNew
}

func renumber(g *Graph, keep []bool) ([]int32, []Vertex) {
	oldToNew := make([]int32, len(keep))
	vertices := make([]Vertex, 0, len(keep))
	for v, kept := range keep {
		oldToNew[v] = -1
		if kept {
			oldToNew[v] = int32(len(vertices))
			vertices = append(vertices, Vertex{Lat: g.Lat[v], Lon: g.Lon[v], OSMID: g.OSMID[v]})
		}
	}
	return oldToNew, vertices
}
