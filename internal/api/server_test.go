// Tests for the HTTP API, run against an in-memory server built from a small hand-made graph.

package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/depot"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

func testDeps(t *testing.T) api.Deps {
	t.Helper()
	vs := []graph.Vertex{{Lat: 24.85, Lon: 67.00}, {Lat: 24.86, Lon: 67.01}, {Lat: 24.90, Lon: 67.05}}
	edges := []graph.Edge{
		{From: 0, To: 1, LengthM: 1500, BaseTimeS: 90, Class: graph.Primary},
		{From: 1, To: 0, LengthM: 1500, BaseTimeS: 90, Class: graph.Primary},
		{From: 1, To: 2, LengthM: 6000, BaseTimeS: 600, Class: graph.Residential},
	}
	g, err := graph.Build(vs, edges)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	fs := []facility.Facility{{ID: 0, Kind: facility.Hospital, Name: "Civil", Lat: 24.9, Lon: 67.05, Capacity: 50, Vertex: 2}}
	store := flood.NewStore(flood.DrySnapshot(g.NumEdges(), time.Time{}))
	grid := []geo.Point{{Lat: 24.88, Lon: 67.03}}
	driver := sim.NewFloodDriver(sim.FloodConfig{
		Model: flood.NewModel(g, grid, nil), Store: store, Grid: grid,
		Replays: map[string]*flood.RainSeries{"2022": {Points: grid, Times: []time.Time{{}}, MM: [][]float64{{40}}}},
	})
	queue := triage.NewQueue(triage.DefaultWeights())
	planner := reroute.NewPlanner(g, reroute.Options{Workers: 1, Refresh: time.Hour})
	fleet, err := sim.NewFleet(g, planner, fs, sim.FleetConfig{Seed: 1, Ambulances: 1})
	if err != nil {
		t.Fatal(err)
	}
	corridor := sim.NewCorridorKeeper(g, []int32{0, 2}, 4)
	if _, err := corridor.Refresh(store.Load()); err != nil {
		t.Fatal(err)
	}
	engine := sim.NewEngine(sim.EngineConfig{
		Driver: driver, Store: store, Planner: planner,
		Calls: sim.NewCallGenerator(g, sim.CallConfig{Seed: 1}), Triage: queue, Fleet: fleet, Corridor: corridor,
	})
	return api.Deps{
		Graph: g, Facilities: fs, LoadTime: 1500 * time.Microsecond, Flood: store, Driver: driver, Engine: engine,
		Corridor: corridor, Triage: queue, Fleet: fleet,
	}
}

func get(t *testing.T, s http.Handler, url string, into any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if into != nil && rec.Code == http.StatusOK {
		if err := json.NewDecoder(rec.Body).Decode(into); err != nil {
			t.Fatalf("decode %s: %v", url, err)
		}
	}
	return rec.Code
}

func TestGraphStatsReportsSizeComponentsAndBBox(t *testing.T) {
	s := api.New(testDeps(t))
	var stats api.GraphStats

	code := get(t, s, "/api/graph/stats", &stats)

	want := api.GraphStats{
		Vertices: 3, Edges: 3, Components: 1, Facilities: 1, LoadMs: 1.5, BBox: [4]float64{67.00, 24.85, 67.05, 24.90},
	}
	if code != http.StatusOK || stats != want {
		t.Errorf("GET /api/graph/stats = %d %+v, want 200 %+v", code, stats, want)
	}
}

func TestGraphStatsRejectsOtherMethods(t *testing.T) {
	s := api.New(testDeps(t))
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/graph/stats", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/graph/stats = %d, want 405", rec.Code)
	}
}

func TestFacilitiesListsHospitalsAndCamps(t *testing.T) {
	s := api.New(testDeps(t))
	var fs []facility.Facility

	code := get(t, s, "/api/facilities", &fs)

	if code != http.StatusOK || len(fs) != 1 || fs[0].Name != "Civil" || fs[0].Kind != facility.Hospital {
		t.Errorf("GET /api/facilities = %d %+v, want 200 with Civil hospital", code, fs)
	}
}

func TestDepotsListsWhereUnitsAreBased(t *testing.T) {
	deps := testDeps(t)
	deps.Depots = []depot.Depot{{ID: 3, Kind: depot.Boat, Name: "Fire Station", Lat: 24.86, Lon: 67.01, Vertex: 1}}
	var ds []depot.Depot

	code := get(t, api.New(deps), "/api/depots", &ds)

	want := []depot.Depot{{ID: 3, Kind: depot.Boat, Name: "Fire Station", Lat: 24.86, Lon: 67.01}}
	if code != http.StatusOK || !reflect.DeepEqual(ds, want) {
		t.Errorf("GET /api/depots = %d %+v, want 200 %+v", code, ds, want)
	}
}

func TestDepotsIsAnEmptyListWithoutDepots(t *testing.T) {
	rec := httptest.NewRecorder()

	api.New(testDeps(t)).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/depots", nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "[]\n" {
		t.Errorf("GET /api/depots = %d %q, want 200 []", rec.Code, rec.Body.String())
	}
}
