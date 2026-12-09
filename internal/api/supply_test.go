// Tests for GET /api/supply on testDeps' graph with relief camps added: 0 <-> 1 is 90 s both ways, while 1 -> 2 has
// no road back, so a camp at 2 cannot share a two-way corridor.

package api_test

import (
	"net/http"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

func supplyServer(t *testing.T, campVertices ...int32) http.Handler {
	t.Helper()
	deps := testDeps(t)
	for i, v := range campVertices {
		deps.Facilities = append(deps.Facilities, facility.Facility{ID: 10 + i, Kind: facility.Camp, Capacity: 300, Vertex: v})
	}
	deps.Corridor = sim.NewCorridorKeeper(deps.Graph, []int32{0, 1, 2}, 2)
	if _, err := deps.Corridor.Refresh(deps.Flood.Load()); err != nil {
		t.Fatal(err)
	}
	return api.New(deps)
}

func TestSupplyJoinsCampsByTheCheapestTwoWayCorridors(t *testing.T) {
	var body api.SupplyResponse

	code := get(t, supplyServer(t, 0, 1), "/api/supply", &body)

	if code != http.StatusOK || body.Camps != 2 || body.Components != 1 || body.TotalSec != 90 || len(body.Corridors.Features) != 1 {
		t.Errorf("= %d %+v, want one 90 s corridor joining both camps", code, body)
	}
}

func TestSupplyReportsCampsTheFloodOrOneWayRoadsSplitOff(t *testing.T) {
	var body api.SupplyResponse

	get(t, supplyServer(t, 0, 1, 2), "/api/supply", &body)

	if body.Camps != 3 || body.Components != 2 || body.TotalSec != 90 {
		t.Errorf("= %+v, want 3 camps in 2 trees: camp 2 has no road back", body)
	}
}

func TestSupplyWaitsForTheCorridorMatrix(t *testing.T) {
	deps := testDeps(t)
	deps.Corridor = sim.NewCorridorKeeper(deps.Graph, []int32{0, 2}, 2)

	if code := get(t, api.New(deps), "/api/supply", nil); code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", code)
	}
}
