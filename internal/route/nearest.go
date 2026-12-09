// Nearest runs Dijkstra from source and stops at the first settled vertex accepted by isGoal, which by the Week 7
// invariant is the closest such vertex: for example the nearest open hospital to a caller. The returned tree's
// Reached field holds that vertex, or -1 when none is reachable. Cost is that of a Dijkstra run bounded by the
// distance to the answer, usually a small part of the city.

package route

import "github.com/labibkamran/Rescue-Grid/internal/graph"

func Nearest(g *graph.Graph, source int32, isGoal func(v int32) bool, w Weight) *Tree {
	return newSearcher(g, w, nil).run(source, isGoal)
}
