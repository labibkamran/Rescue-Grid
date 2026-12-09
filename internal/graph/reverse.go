// Reverse builds the transpose graph, where every edge u->v becomes v->u with the same attributes. It serves the
// undirected view used by connected components and the multi-source nearest-facility search, which runs Dijkstra
// from all facilities at once over reversed edges (project document, section 3).

package graph

func (g *Graph) Reverse() *Graph {
	edges := make([]Edge, 0, g.NumEdges())
	for v := range int32(g.NumVertices()) {
		for e := g.Offset[v]; e < g.Offset[v+1]; e++ {
			edges = append(edges, Edge{
				From: g.Target[e], To: v, LengthM: g.LengthM[e], BaseTimeS: g.BaseTime[e], Class: g.RoadClass[e],
			})
		}
	}
	return assemble(g.vertices(), edges)
}

func (g *Graph) vertices() []Vertex {
	vs := make([]Vertex, g.NumVertices())
	for i := range vs {
		vs[i] = Vertex{Lat: g.Lat[i], Lon: g.Lon[i], OSMID: g.OSMID[i]}
	}
	return vs
}
