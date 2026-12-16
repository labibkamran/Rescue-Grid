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
	slow, closed := floodedRoads(g, snap)
	return FloodResponse{
		Version: snap.Version, At: snap.At, SlowRoads: len(slow), ClosedRoads: len(closed),
		Roads: roadsLayer(g, slow, closed),
	}
}

func floodedRoads(g *graph.Graph, snap *flood.Snapshot) (slow, closed [][2]int32) {
	slow, closed = [][2]int32{}, [][2]int32{}
	for u := range int32(g.NumVertices()) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			v := g.Target[e]
			if snap.DepthCM[e] == 0 || (v < u && hasEdge(g, v, u)) {
				continue
			}
			if snap.IsClosed(e) {
				closed = append(closed, [2]int32{u, v})
			} else {
				slow = append(slow, [2]int32{u, v})
			}
		}
	}
	return slow, closed
}

func roadsLayer(g *graph.Graph, slow, closed [][2]int32) FeatureCollection {
	segments := func(roads [][2]int32) [][][2]float64 {
		lines := make([][][2]float64, len(roads))
		for i, r := range roads {
			lines[i] = [][2]float64{{g.Lon[r[0]], g.Lat[r[0]]}, {g.Lon[r[1]], g.Lat[r[1]]}}
		}
		return lines
	}
	return newFeatureCollection([]Feature{
		multiLineFeature(segments(slow), map[string]any{"state": "slow"}),
		multiLineFeature(segments(closed), map[string]any{"state": "closed"}),
	})
}
