// GET /api/flood returns the current flood snapshot as a map layer: road segments under water but passable ("slow",
// with an estimated depth) and closed ones, each two-way road listed once. Roads that are only wet (the citywide
// rain slowdown) are left out, or a heavy shower would paint every street in Karachi. The layer is rebuilt per
// request from one snapshot: one pass over the edges costs about a millisecond, less than caching by version would
// complicate.

package api

import (
	"net/http"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

type FloodResponse struct {
	Version     uint64            `json:"version"`
	At          time.Time         `json:"at"`
	SlowRoads   int               `json:"slowRoads"`
	ClosedRoads int               `json:"closedRoads"`
	Roads       FeatureCollection `json:"roads"`
}

func (s *Server) handleFlood(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, floodLayer(s.deps.Graph, s.deps.Flood.Load()))
}

func floodLayer(g *graph.Graph, snap *flood.Snapshot) FloodResponse {
	slow, closed := [][][2]float64{}, [][][2]float64{}
	for u := range int32(g.NumVertices()) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			v := g.Target[e]
			if snap.DepthCM[e] == 0 || (v < u && hasEdge(g, v, u)) {
				continue
			}
			segment := [][2]float64{{g.Lon[u], g.Lat[u]}, {g.Lon[v], g.Lat[v]}}
			if snap.IsClosed(e) {
				closed = append(closed, segment)
			} else {
				slow = append(slow, segment)
			}
		}
	}
	return FloodResponse{
		Version: snap.Version, At: snap.At, SlowRoads: len(slow), ClosedRoads: len(closed),
		Roads: newFeatureCollection([]Feature{
			multiLineFeature(slow, map[string]any{"state": "slow"}),
			multiLineFeature(closed, map[string]any{"state": "closed"}),
		}),
	}
}
