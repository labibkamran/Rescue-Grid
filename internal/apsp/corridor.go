// The corridor graph is the small graph the APSP matrix is computed on (project document, section 6): facilities,
// depots and arterial junctions, joined by edges weighted with current road travel times.
//
// Junctions are vertices where at least arterialDegree distinct neighbours are reached by motorway, trunk or primary
// roads. Karachi has 1,677 of them, which with 333 facilities would make Floyd-Warshall's V'^3 about 8e9 steps, so
// CorridorVertices keeps one junction per grid cell of cellDeg degrees (298 at 0.01, about 1.1 km), bringing V' near
// the document's target of about 1,000 or below. Required vertices (facilities, depots) are always kept.
//
// BuildCorridor links each corridor vertex to its nearest `neighbours` other corridor vertices by travel time, using
// route.Nearest with a goal test that counts corridor vertices as they settle; each edge weight is an exact road
// travel time. Corridor distances are therefore never shorter than road distances, and equal them whenever a
// shortest road path passes through corridor vertices that are near neighbours of each other. Measured on Karachi's
// 298 junctions with 16 neighbours: corridor/road time has median 1.010 and 95th percentile 1.14, and building the
// corridor takes about 0.9 s (one bounded Dijkstra per vertex).

package apsp

import (
	"fmt"
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const arterialDegree = 3

type Corridor struct {
	Vertices []int32
	Graph    *Digraph
}

func CorridorVertices(g *graph.Graph, required []int32, cellDeg float64) []int32 {
	keep := make([]bool, g.NumVertices())
	for _, v := range required {
		keep[v] = true
	}
	taken := make(map[[2]int32]bool)
	neighbours := arterialNeighbours(g)
	for v := range neighbours {
		if len(neighbours[v]) < arterialDegree {
			continue
		}
		cell := [2]int32{int32(math.Floor(g.Lat[v] / cellDeg)), int32(math.Floor(g.Lon[v] / cellDeg))}
		if !taken[cell] {
			taken[cell], keep[v] = true, true
		}
	}
	var vertices []int32
	for v, kept := range keep {
		if kept {
			vertices = append(vertices, int32(v))
		}
	}
	return vertices
}

func arterialNeighbours(g *graph.Graph) [][]int32 {
	neighbours := make([][]int32, g.NumVertices())
	link := func(a, b int32) {
		for _, n := range neighbours[a] {
			if n == b {
				return
			}
		}
		neighbours[a] = append(neighbours[a], b)
	}
	for u := range int32(g.NumVertices()) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			if g.RoadClass[e] <= graph.Primary && g.Target[e] != u {
				link(u, g.Target[e])
				link(g.Target[e], u)
			}
		}
	}
	return neighbours
}

func BuildCorridor(g *graph.Graph, vertices []int32, w route.Weight, neighbours int) (*Corridor, error) {
	index := make(map[int32]int32, len(vertices))
	for i, v := range vertices {
		if _, dup := index[v]; dup {
			return nil, fmt.Errorf("corridor vertex %d listed twice", v)
		}
		index[v] = int32(i)
	}
	var edges []Edge
	for i, source := range vertices {
		var found []int32
		tree := route.Nearest(g, source, func(v int32) bool {
			if j, ok := index[v]; ok && v != source {
				found = append(found, j)
			}
			return len(found) >= neighbours
		}, w)
		for _, j := range found {
			edges = append(edges, Edge{From: int32(i), To: j, Weight: tree.Dist[vertices[j]]})
		}
	}
	d, err := NewDigraph(len(vertices), edges)
	if err != nil {
		return nil, err
	}
	return &Corridor{Vertices: vertices, Graph: d}, nil
}
