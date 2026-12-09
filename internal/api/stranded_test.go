// Tests for GET /api/zones/stranded. The chain graph is 0 <-> 1 <-> 2 with the hospital at vertex 2.

package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func chainDeps(t *testing.T, closeFirstRoad bool) api.Deps {
	t.Helper()
	g, err := graph.Build(
		[]graph.Vertex{{Lat: 24.85, Lon: 67.00}, {Lat: 24.86, Lon: 67.01}, {Lat: 24.87, Lon: 67.02}},
		[]graph.Edge{
			{From: 0, To: 1, BaseTimeS: 60}, {From: 1, To: 0, BaseTimeS: 60},
			{From: 1, To: 2, BaseTimeS: 60}, {From: 2, To: 1, BaseTimeS: 60},
		})
	if err != nil {
		t.Fatal(err)
	}
	snap := flood.DrySnapshot(g.NumEdges(), time.Time{})
	if closeFirstRoad {
		snap.Multiplier[0], snap.Multiplier[1] = flood.Closed(), flood.Closed()
	}
	return api.Deps{
		Graph:      g,
		Facilities: []facility.Facility{{Kind: facility.Hospital, Name: "Civil", Lat: 24.87, Lon: 67.02, Vertex: 2}},
		Flood:      flood.NewStore(snap),
	}
}

func TestStrandedZones(t *testing.T) {
	tests := []struct {
		name         string
		deps         func(*testing.T) api.Deps
		wantVertices int
		wantRoads    string
	}{
		{"dry chain reaches everyone", func(t *testing.T) api.Deps { return chainDeps(t, false) }, 0, "[]"},
		{"closed road strands the far end", func(t *testing.T) api.Deps { return chainDeps(t, true) }, 1, "[]"},
		{"one-way road out of the hospital strands the road behind it", testDeps, 2, "[[[67,24.85],[67.01,24.86]]]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body struct {
				Vertices int `json:"vertices"`
				Roads    struct {
					Features []struct {
						Geometry struct {
							Coordinates json.RawMessage `json:"coordinates"`
						} `json:"geometry"`
					} `json:"features"`
				} `json:"roads"`
			}

			code := get(t, api.New(tt.deps(t)), "/api/zones/stranded", &body)

			if code != http.StatusOK || body.Vertices != tt.wantVertices || string(body.Roads.Features[0].Geometry.Coordinates) != tt.wantRoads {
				t.Errorf("= %d %+v, want %d stranded vertices and roads %s", code, body, tt.wantVertices, tt.wantRoads)
			}
		})
	}
}
