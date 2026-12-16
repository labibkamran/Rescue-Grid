// Tests for GET /api/route on the hand-made test graph: 0 <-> 1 (primary, 90 s, 1.5 km) and 1 -> 2 (600 s, 6 km).
// Flood cases change only the multiplier on 1 -> 2.

package api_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
)

type routeBody struct {
	api.RouteResponse
	Path struct {
		Type        string       `json:"type"`
		Coordinates [][2]float64 `json:"coordinates"`
	} `json:"path"`
	Error string `json:"error"`
}

func TestRouteReturnsPathTimeAndLength(t *testing.T) {
	for _, algo := range []string{"dijkstra", "astar", "alt"} {
		t.Run(algo, func(t *testing.T) {
			s := api.New(testDeps(t))
			var body routeBody

			code := get(t, s, "/api/route?from=24.85,67.00&to=24.90,67.05&algo="+algo, &body)

			if code != http.StatusOK || body.Algo != algo || body.TravelTimeSec != 690 || body.LengthM != 7500 {
				t.Fatalf("= %d %+v, want 200 with 690 s over 7500 m", code, body.RouteResponse)
			}
			if body.Path.Type != "LineString" || len(body.Path.Coordinates) != 3 || body.Path.Coordinates[2] != [2]float64{67.05, 24.90} {
				t.Errorf("path = %+v, want LineString through vertices 0, 1, 2 in [lon, lat]", body.Path)
			}
		})
	}
}

func TestRouteDefaultsToAStar(t *testing.T) {
	s := api.New(testDeps(t))
	var body routeBody

	get(t, s, "/api/route?from=24.85,67.00&to=24.86,67.01", &body)

	if body.Algo != "astar" {
		t.Errorf("algo = %q, want astar by default", body.Algo)
	}
}

func TestRouteRejectsBadInput(t *testing.T) {
	tests := []struct {
		name, query string
		want        int
	}{
		{"missing from", "to=24.85,67.00", http.StatusBadRequest},
		{"not a number", "from=abc,67&to=24.85,67.00", http.StatusBadRequest},
		{"latitude out of range", "from=124.85,67.00&to=24.85,67.00", http.StatusBadRequest},
		{"NaN", "from=NaN,67.00&to=24.85,67.00", http.StatusBadRequest},
		{"far from any road", "from=25.5,67.00&to=24.85,67.00", http.StatusBadRequest},
		{"unknown algorithm", "from=24.85,67.00&to=24.86,67.01&algo=bellman", http.StatusBadRequest},
		{"one-way road has no way back", "from=24.90,67.05&to=24.85,67.00", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body routeBody

			code := get(t, api.New(testDeps(t)), "/api/route?"+tt.query, &body)

			if code != tt.want {
				t.Errorf("status = %d, want %d", code, tt.want)
			}
		})
	}
}

func floodedDeps(t *testing.T, multiplier float32) api.Deps {
	t.Helper()
	deps := testDeps(t)
	g := deps.Graph
	snap := flood.DrySnapshot(g.NumEdges(), time.Time{})
	for e := g.Offset[1]; e < g.Offset[2]; e++ {
		if g.Target[e] == 2 {
			snap.Multiplier[e] = multiplier
		}
	}
	deps.Flood.Publish(snap)
	return deps
}

func TestRouteFollowsFloodSnapshotAndVehicle(t *testing.T) {
	inf := flood.Closed()
	tests := []struct {
		name       string
		multiplier float32
		vehicle    string
		wantCode   int
		wantSec    float64
	}{
		{"car on a slow road", 5, "car", http.StatusOK, 90 + 600*5},
		{"ambulance refuses deep water", 5, "ambulance", http.StatusNotFound, 0},
		{"ambulance on a wet road", 1.5, "ambulance", http.StatusOK, 90 + 600*1.5},
		{"car on a closed road", inf, "", http.StatusNotFound, 0},
		{"boat sails a closed road at 3 m/s", inf, "boat", http.StatusOK, 90 + 6000/3},
		{"unknown vehicle", 1, "truck", http.StatusBadRequest, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body routeBody

			code := get(t, api.New(floodedDeps(t, tt.multiplier)), "/api/route?from=24.85,67.00&to=24.90,67.05&vehicle="+tt.vehicle, &body)

			if code != tt.wantCode || body.TravelTimeSec != tt.wantSec {
				t.Errorf("= %d %v s, want %d %v s", code, body.TravelTimeSec, tt.wantCode, tt.wantSec)
			}
			if code == http.StatusOK && body.FloodVersion != 1 {
				t.Errorf("floodVersion = %d, want 1", body.FloodVersion)
			}
		})
	}
}
