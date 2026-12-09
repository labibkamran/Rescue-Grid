// The arterial road layer (motorway to secondary) proves on the map that the loaded graph matches the city (phase 1
// demo gate). Each edge is drawn as a straight line between its two intersections; a two-way road is listed once.
// The layer never changes after load, so it is built once in New.

package api

import (
	"net/http"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

var arterialNames = map[graph.RoadClass]string{
	graph.Motorway: "motorway", graph.Trunk: "trunk", graph.Primary: "primary", graph.Secondary: "secondary",
}

func (s *Server) handleRoads(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.roads)
}

func arterialRoads(g *graph.Graph) FeatureCollection {
	lines := make(map[graph.RoadClass][][][2]float64)
	for u := range int32(g.NumVertices()) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			class, v := g.RoadClass[e], g.Target[e]
			if _, ok := arterialNames[class]; !ok || (v < u && hasEdge(g, v, u)) {
				continue
			}
			lines[class] = append(lines[class], [][2]float64{{g.Lon[u], g.Lat[u]}, {g.Lon[v], g.Lat[v]}})
		}
	}
	var features []Feature
	for class := graph.Motorway; class <= graph.Secondary; class++ {
		if len(lines[class]) > 0 {
			features = append(features, multiLineFeature(lines[class], map[string]any{"class": arterialNames[class]}))
		}
	}
	return newFeatureCollection(features)
}

func hasEdge(g *graph.Graph, from, to int32) bool {
	for e := g.Offset[from]; e < g.Offset[from+1]; e++ {
		if g.Target[e] == to {
			return true
		}
	}
	return false
}
