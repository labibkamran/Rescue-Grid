// Tests for dispatch and the fleet. In testDeps one ambulance is stationed at the Civil hospital (vertex 2), so a
// medical call there is served with no travel at all.

package api_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

const medicalCallAtCivil = `{"lat":24.90,"lon":67.05,"people":2,"medical":true}`

func TestDispatchSendsTheAmbulanceAndListsItUnderUnits(t *testing.T) {
	s := api.New(testDeps(t))
	postCall(t, s, medicalCallAtCivil)
	var round api.DispatchResponse
	var units []api.UnitResponse

	code := do(t, s, http.MethodPost, "/api/dispatch?method=greedy", &round)
	do(t, s, http.MethodGet, "/api/units", &units)

	wantSent := []dispatch.Assignment{{UnitID: 1, CallID: 1, FacilityID: 0, ETASeconds: 0, Method: "greedy"}}
	if code != http.StatusOK || round.Method != sim.MethodGreedy || !reflect.DeepEqual(round.Assignments, wantSent) || round.Unserved != 0 {
		t.Errorf("dispatch = %d %+v, want the ambulance sent to call 1 and the Civil hospital", code, round)
	}
	wantUnit := api.UnitResponse{
		ID: 1, Kind: "ambulance", Capacity: 6, Status: sim.ToCall, Lat: 24.90, Lon: 67.05, CallID: 1, FacilityID: 0,
		Path: api.Geometry{Type: "LineString", Coordinates: []any{[]any{67.05, 24.90}}},
	}
	if len(units) != 1 || !reflect.DeepEqual(units[0], wantUnit) {
		t.Errorf("units = %+v, want the ambulance on its way to call 1", units)
	}
}

func TestDispatchRejectsAnUnknownMethod(t *testing.T) {
	if code := do(t, api.New(testDeps(t)), http.MethodPost, "/api/dispatch?method=simplex", nil); code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", code)
	}
}

func TestDispatchStreamsTheAssignmentThenTheUnit(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)
	postCall(t, s, medicalCallAtCivil)
	readEvent(t, stream)

	do(t, s, http.MethodPost, "/api/dispatch", nil)

	if got := readEvent(t, stream); !strings.HasPrefix(got, "event: assignment\n") || !strings.Contains(got, `"method":"lp"`) {
		t.Errorf("first event = %q, want the LP assignment", got)
	}
	if got := readEvent(t, stream); !strings.HasPrefix(got, "event: unit_move\n") || !strings.Contains(got, `"status":"to_call"`) {
		t.Errorf("second event = %q, want the ambulance heading to the call", got)
	}
}

func TestPublishStepStreamsMovedUnits(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)

	s.PublishStep(sim.StepResult{Moved: []sim.UnitView{{Unit: dispatch.Unit{ID: 1, Kind: "boat", Vertex: 0}, Status: sim.Idle}}})

	readEvent(t, stream)
	if got := readEvent(t, stream); !strings.HasPrefix(got, "event: unit_move\n") || !strings.Contains(got, `"lat":24.85`) {
		t.Errorf("event after flood = %q, want boat 1 idle at vertex 0", got)
	}
}

func TestFacilitiesReportPeopleSentToThem(t *testing.T) {
	s := api.New(testDeps(t))
	postCall(t, s, medicalCallAtCivil)
	var before, after []api.FacilityResponse

	get(t, s, "/api/facilities", &before)
	do(t, s, http.MethodPost, "/api/dispatch", nil)
	get(t, s, "/api/facilities", &after)

	if len(before) != 1 || before[0].Occupied != 0 || len(after) != 1 || after[0].Occupied != 2 {
		t.Errorf("occupied before %+v, after %+v; want 0 then the 2 people of the medical call", before, after)
	}
}

func TestDispatchStreamsFacilityOccupancyAfterTheUnits(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)
	postCall(t, s, medicalCallAtCivil)
	readEvent(t, stream)

	do(t, s, http.MethodPost, "/api/dispatch", nil)

	readEvent(t, stream)
	readEvent(t, stream)
	if got := readEvent(t, stream); got != "event: occupancy\ndata: {\"0\":2}\n" {
		t.Errorf("third event = %q, want the Civil hospital (id 0) holding 2 people", got)
	}
}

func TestEveryRoundEndsWithItsObjectivesBesideGreedys(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)
	postCall(t, s, medicalCallAtCivil)
	readEvent(t, stream)

	do(t, s, http.MethodPost, "/api/dispatch", nil)

	readEvent(t, stream)
	readEvent(t, stream)
	readEvent(t, stream)
	got := readEvent(t, stream)
	if !strings.HasPrefix(got, "event: round\n") || !strings.Contains(got, `"method":"lp"`) ||
		!strings.Contains(got, `"greedyObjective":`) || !strings.Contains(got, `"unserved":0`) {
		t.Errorf("fourth event = %q, want the LP round with its objective beside greedy's", got)
	}
}
