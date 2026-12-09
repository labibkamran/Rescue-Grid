// A* is Dijkstra with heap key f(v) = g(v) + h(v), where h(v) = haversine(v, target) / vMax and vMax is the highest
// edge speed in the graph (project document, section 4). A road is never shorter than the straight line between
// its ends and no edge is faster than vMax, so h never overestimates (admissible), and the haversine triangle
// inequality makes it consistent: A* returns the same optimal cost as Dijkstra. Flooding only raises weights
// (multiplier ≥ 1), so the same vMax stays valid during a flood. h is scaled by (1 - 1e-6) because edge lengths
// are stored as float32 and could otherwise round a hair below the straight-line distance.
// Worst case equals Dijkstra; on road maps A* usually expands far fewer vertices, which the benchmarks measure.

package route

import (
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

const heuristicSafety = 1 - 1e-6

type AStar struct {
	g             *graph.Graph
	maxSpeedMPerS float64
}

func NewAStar(g *graph.Graph) *AStar {
	fastest := 0.0
	for e, t := range g.BaseTime {
		if t > 0 {
			fastest = max(fastest, float64(g.LengthM[e])/float64(t))
		}
	}
	return &AStar{g: g, maxSpeedMPerS: fastest}
}

func (a *AStar) Search(source, target int32, w Weight) *Tree {
	return a.searcher(target, w).run(source, func(v int32) bool { return v == target })
}

func (a *AStar) searcher(target int32, w Weight) *searcher {
	if a.maxSpeedMPerS == 0 {
		return newSearcher(a.g, w, nil)
	}
	goal := geo.Point{Lat: a.g.Lat[target], Lon: a.g.Lon[target]}
	h := func(v int32) float64 {
		return geo.HaversineM(geo.Point{Lat: a.g.Lat[v], Lon: a.g.Lon[v]}, goal) / a.maxSpeedMPerS * heuristicSafety
	}
	return newSearcher(a.g, w, h)
}
