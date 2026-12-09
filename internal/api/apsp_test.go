// Tests for GET /api/apsp. testDeps' corridor is vertices 0 and 2 with the hospital "Civil" at vertex 2: 690 s from
// 0 to 2, and no way back over the one-way road 1 -> 2.

package api_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

func TestAPSPReturnsAgreeingFacilityMatrix(t *testing.T) {
	for _, algo := range []string{"floyd", "johnson"} {
		t.Run(algo, func(t *testing.T) {
			var body api.APSPResponse

			code := get(t, api.New(testDeps(t)), "/api/apsp?algo="+algo, &body)

			if code != http.StatusOK || body.Algo != algo || !body.Agree || body.CorridorVertices != 2 || body.CorridorEdges != 1 {
				t.Fatalf("= %d %+v, want 200 with both methods agreeing on a 2-vertex, 1-edge corridor", code, body)
			}
			if len(body.MatrixSec) != 1 || body.MatrixSec[0][0] != 0 || body.Facilities[0] != 0 {
				t.Errorf("facility matrix = %v for %v, want [[0]] for facility 0", body.MatrixSec, body.Facilities)
			}
		})
	}
}

func TestAPSPRejectsUnknownAlgorithm(t *testing.T) {
	if code := get(t, api.New(testDeps(t)), "/api/apsp?algo=dijkstra", nil); code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", code)
	}
}

func TestAPSPMatrixRowsFollowFacilities(t *testing.T) {
	deps := testDeps(t)
	deps.Facilities = append(deps.Facilities, facility.Facility{ID: 1, Kind: facility.Camp, Name: "School", Vertex: 0})
	var body api.APSPResponse

	get(t, api.New(deps), "/api/apsp", &body)

	want := [][]float64{{0, -1}, {690, 0}}
	if !slices.Equal(body.Facilities, []int{0, 1}) || !slices.EqualFunc(body.MatrixSec, want, slices.Equal[[]float64]) {
		t.Errorf("facilities %v matrix %v, want [0 1] and %v (camp to hospital 690 s, no way back)", body.Facilities, body.MatrixSec, want)
	}
}

func TestAPSPWaitsForFirstCorridorBuild(t *testing.T) {
	deps := testDeps(t)
	deps.Corridor = sim.NewCorridorKeeper(deps.Graph, []int32{0, 2}, 4)

	if code := get(t, api.New(deps), "/api/apsp", nil); code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503 before the first build", code)
	}
}
