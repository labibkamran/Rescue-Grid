// GET /api/zones/stranded marks the parts of the city an ambulance can no longer reach: a multi-source BFS from
// every hospital over roads that are not closed (graph.Reachable), on one flood snapshot. Vertices it misses are
// stranded and need a boat (project document, section 1). The response counts them and draws the roads between two
// stranded intersections, each two-way road once, so the map can grey out cut-off neighbourhoods. One BFS is
// O(V + E), about 12 ms on the Karachi graph, so it runs per request instead of per flood step. Even a dry city has
// 54 stranded vertices: the graph is the largest weakly connected component, and some one-way streets cannot be
// entered from the rest. At the 2022 replay's peak there are 3,404.

package api

import (
	"net/http"
	"slices"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

type StrandedResponse struct {
	FloodVersion uint64            `json:"floodVersion"`
	Vertices     int               `json:"vertices"`
	Roads        FeatureCollection `json:"roads"`
}

func hospitalVertices(fs []facility.Facility) []int32 {
	var vs []int32
	for _, f := range fs {
		if f.Kind == facility.Hospital {
			vs = append(vs, f.Vertex)
		}
	}
	slices.Sort(vs)
	return slices.Compact(vs)
}

func (s *Server) handleStranded(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, strandedZones(s.deps.Graph, s.deps.Flood.Load(), s.hospitals))
}

func strandedZones(g *graph.Graph, snap *flood.Snapshot, hospitals []int32) StrandedResponse {
	reached := g.Reachable(hospitals, func(e int32) bool { return !snap.IsClosed(e) })
	stranded := 0
	lines := [][][2]float64{}
	for u := range int32(g.NumVertices()) {
		if reached[u] {
			continue
		}
		stranded++
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			v := g.Target[e]
			if reached[v] || (v < u && hasEdge(g, v, u)) {
				continue
			}
			lines = append(lines, [][2]float64{{g.Lon[u], g.Lat[u]}, {g.Lon[v], g.Lat[v]}})
		}
	}
	return StrandedResponse{
		FloodVersion: snap.Version, Vertices: stranded,
		Roads: newFeatureCollection([]Feature{multiLineFeature(lines, map[string]any{"state": "stranded"})}),
	}
}
