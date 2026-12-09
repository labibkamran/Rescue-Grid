// GET /api/supply draws the supply corridors between relief camps (project document, section 11, stretch goal): the
// minimum spanning tree of the camps (mst.Kruskal) over travel times from the corridor matrix of the latest flood
// snapshot, so it changes as roads close. A pair of camps is joined by the slower of its two directions, because a
// supply corridor must run both ways; a pair cut off in either direction has no edge, and when floods split the camps
// the answer is a spanning forest with its component count. Camps that snap to the same road vertex count once.
// Each tree edge is drawn along the corridor graph's junctions, straight between them. 503 until the first corridor
// build is done.

package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/labibkamran/Rescue-Grid/internal/apsp"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/mst"
)

type SupplyResponse struct {
	FloodVersion uint64            `json:"floodVersion"`
	Camps        int               `json:"camps"`
	Components   int               `json:"components"`
	TotalSec     float64           `json:"totalSec"`
	Corridors    FeatureCollection `json:"corridors"`
}

func (s *Server) handleSupply(w http.ResponseWriter, _ *http.Request) {
	state := s.deps.Corridor.Current()
	if state == nil {
		writeError(w, http.StatusServiceUnavailable, errors.New("corridor matrix is still being built"))
		return
	}
	camps := s.campStops(state.Corridor.Vertices)
	forest, err := mst.Kruskal(len(camps), campEdges(camps, state.Matrix))
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("supply corridors: %w", err))
		return
	}
	var features []Feature
	for _, e := range forest.Edges {
		path, _ := state.Matrix.Path(camps[e.U], camps[e.V])
		line := make([][2]float64, len(path))
		for i, c := range path {
			v := state.Corridor.Vertices[c]
			line[i] = [2]float64{s.deps.Graph.Lon[v], s.deps.Graph.Lat[v]}
		}
		features = append(features, multiLineFeature([][][2]float64{line}, map[string]any{"travelSec": e.Weight}))
	}
	writeJSON(w, http.StatusOK, SupplyResponse{
		FloodVersion: state.FloodVersion, Camps: len(camps), Components: forest.Components, TotalSec: forest.Total,
		Corridors: newFeatureCollection(features),
	})
}

func (s *Server) campStops(corridorVertices []int32) []int32 {
	index := make(map[int32]int32, len(corridorVertices))
	for i, v := range corridorVertices {
		index[v] = int32(i)
	}
	seen := map[int32]bool{}
	var stops []int32
	for _, f := range s.deps.Facilities {
		c, ok := index[f.Vertex]
		if f.Kind == facility.Camp && ok && !seen[c] {
			seen[c], stops = true, append(stops, c)
		}
	}
	return stops
}

func campEdges(camps []int32, m *apsp.Matrix) []mst.Edge {
	var edges []mst.Edge
	for i := range camps {
		for j := i + 1; j < len(camps); j++ {
			if w := max(m.At(camps[i], camps[j]), m.At(camps[j], camps[i])); !math.IsInf(w, 1) {
				edges = append(edges, mst.Edge{U: int32(i), V: int32(j), Weight: w})
			}
		}
	}
	return edges
}
