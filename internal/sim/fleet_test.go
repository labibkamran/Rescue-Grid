// Tests for the fleet on a line 0 - 1 - 2 - 3 - 4 (60 s per edge each way) with a hospital at 0, a relief camp at 4
// and corridor vertices 0, 2, 3, 4, so calls placed on corridor vertices have no access hop and exact times.

package sim_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

type fleetFixture struct {
	g        *graph.Graph
	fleet    *sim.Fleet
	corridor *sim.CorridorState
	dry      *flood.Snapshot
}

func newFleet(t *testing.T, hospitalCapacity int, cfg sim.FleetConfig) fleetFixture {
	t.Helper()
	var vs []graph.Vertex
	var edges []graph.Edge
	for i := range int32(5) {
		vs = append(vs, graph.Vertex{Lat: 24.9, Lon: 67.00 + 0.01*float64(i)})
		if i > 0 {
			edges = append(edges, graph.Edge{From: i - 1, To: i, LengthM: 1000, BaseTimeS: 60},
				graph.Edge{From: i, To: i - 1, LengthM: 1000, BaseTimeS: 60})
		}
	}
	g, err := graph.Build(vs, edges)
	if err != nil {
		t.Fatal(err)
	}
	fs := []facility.Facility{
		{ID: 100, Kind: facility.Hospital, Capacity: hospitalCapacity, Vertex: 0},
		{ID: 200, Kind: facility.Camp, Capacity: 300, Vertex: 4},
	}
	fleet, err := sim.NewFleet(g, reroute.NewPlanner(g, reroute.Options{Workers: 2}), fs, cfg)
	if err != nil {
		t.Fatal(err)
	}
	dry := flood.DrySnapshot(g.NumEdges(), t0)
	corridor, err := sim.NewCorridorKeeper(g, []int32{0, 2, 3, 4}, 3).Refresh(dry)
	if err != nil {
		t.Fatal(err)
	}
	return fleetFixture{g: g, fleet: fleet, corridor: corridor, dry: dry}
}

func (f fleetFixture) dispatch(t *testing.T, m sim.Method, calls []triage.Call, snap *flood.Snapshot) sim.RoundResult {
	t.Helper()
	res, err := f.fleet.Dispatch(context.Background(), sim.Round{Method: m, Calls: calls, Corridor: f.corridor, Snapshot: snap, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func (f fleetFixture) advance(t *testing.T, step time.Duration) []sim.UnitView {
	t.Helper()
	moved, err := f.fleet.Advance(context.Background(), step, f.dry, t0)
	if err != nil {
		t.Fatal(err)
	}
	return moved
}

type sent struct {
	unit, call, facility int
	eta                  float64
}

func sentOf(as []dispatch.Assignment) []sent {
	out := []sent{}
	for _, a := range as {
		out = append(out, sent{a.UnitID, a.CallID, a.FacilityID, a.ETASeconds})
	}
	return out
}

type unitAt struct {
	id     int
	status sim.UnitStatus
	vertex int32
	target int32
}

func unitsAt(views []sim.UnitView) []unitAt {
	out := []unitAt{}
	for _, v := range views {
		out = append(out, unitAt{v.ID, v.Status, v.Vertex, v.Leg.Target})
	}
	return out
}

var (
	medicalAt2 = triage.Call{ID: 1, Vertex: 2, People: 2, Medical: true, Score: 9}
	deepAt3    = triage.Call{ID: 2, Vertex: 3, People: 8, DepthCM: 50, Score: 8}
)

func TestDispatchMatchesEachCallToAUnitThatFitsIt(t *testing.T) {
	for _, m := range []sim.Method{sim.MethodLP, sim.MethodGreedy} {
		t.Run(string(m), func(t *testing.T) {
			f := newFleet(t, 50, sim.FleetConfig{Seed: 1, Ambulances: 1, Boats: 1})

			res := f.dispatch(t, m, []triage.Call{medicalAt2, deepAt3}, f.dry)

			if want := []sent{{1, 1, 100, 240}, {2, 2, 200, 120}}; !reflect.DeepEqual(sentOf(res.Assignments), want) {
				t.Errorf("sent %v, want ambulance to the medical call then the hospital, boat to the deep call then the camp",
					sentOf(res.Assignments))
			}
			if len(res.Unserved) != 0 || res.Objective != res.GreedyObjective {
				t.Errorf("unserved %v, objective %v vs greedy %v; want none and equal", res.Unserved, res.Objective, res.GreedyObjective)
			}
		})
	}
}

func TestDispatchHandsBackCallsWithoutAFittingUnitOrRoom(t *testing.T) {
	f := newFleet(t, 3, sim.FleetConfig{Seed: 1, Ambulances: 2})
	secondMedical := triage.Call{ID: 3, Vertex: 3, People: 2, Medical: true, Score: 5}
	crowd := triage.Call{ID: 4, Vertex: 2, People: 12, Score: 20}
	deepFew := triage.Call{ID: 5, Vertex: 3, People: 2, DepthCM: 50, Score: 20}
	calls := []triage.Call{medicalAt2, secondMedical, crowd, deepFew}

	res := f.dispatch(t, sim.MethodLP, calls, f.dry)

	if len(res.Assignments) != 1 || res.Assignments[0].CallID != 1 || !reflect.DeepEqual(res.Unserved, calls[1:]) {
		t.Errorf("served %v, unserved %v; want only call 1: the hospital has room for one call of 2, no unit seats 12 "+
			"and no ambulance enters 50 cm of water", sentOf(res.Assignments), res.Unserved)
	}
}

func TestDispatchReservesFacilityRoomAcrossRounds(t *testing.T) {
	f := newFleet(t, 3, sim.FleetConfig{Seed: 1, Ambulances: 2})
	f.dispatch(t, sim.MethodLP, []triage.Call{medicalAt2}, f.dry)
	secondMedical := triage.Call{ID: 3, Vertex: 3, People: 2, Medical: true, Score: 5}

	res := f.dispatch(t, sim.MethodLP, []triage.Call{secondMedical}, f.dry)

	if len(res.Assignments) != 0 {
		t.Errorf("sent %v, want none: the first round took 2 of the hospital's 3 places", sentOf(res.Assignments))
	}
}

func TestDispatchHandsBackACallItsUnitCannotReachInTheWater(t *testing.T) {
	f := newFleet(t, 50, sim.FleetConfig{Seed: 1, Ambulances: 1})
	cut := flood.DrySnapshot(f.g.NumEdges(), t0)
	for e := range int32(f.g.NumEdges()) {
		if f.g.Target[e] == 2 {
			cut.Multiplier[e] = flood.Closed()
		}
	}

	res := f.dispatch(t, sim.MethodLP, []triage.Call{medicalAt2}, cut)

	if len(res.Assignments) != 0 || len(res.Unserved) != 1 || f.fleet.Units()[0].Status != sim.Idle {
		t.Errorf("sent %v; want the call handed back and the ambulance idle: the roads into vertex 2 are closed",
			sentOf(res.Assignments))
	}
}

func TestDispatchPassesOverAUnitTheWaterCutsOff(t *testing.T) {
	f := newFleet(t, 50, sim.FleetConfig{Seed: 1, Ambulances: 1, Boats: 1})
	cut := flood.DrySnapshot(f.g.NumEdges(), t0)
	cut.Multiplier[0] = flood.Closed()
	medicalAt1 := triage.Call{ID: 1, Vertex: 1, People: 2, Medical: true, Score: 9}

	res := f.dispatch(t, sim.MethodLP, []triage.Call{medicalAt1}, cut)

	if len(res.Assignments) != 1 || res.Assignments[0].UnitID != 2 {
		t.Errorf("sent %v; want the boat: the corridor estimate prefers the ambulance, but road 0 -> 1 is closed to it",
			sentOf(res.Assignments))
	}
}

func TestAdvanceTakesAUnitToTheCallThenTheFacility(t *testing.T) {
	f := newFleet(t, 50, sim.FleetConfig{Seed: 1, Ambulances: 1})
	f.dispatch(t, sim.MethodLP, []triage.Call{medicalAt2}, f.dry)

	atCall := unitsAt(f.advance(t, time.Hour))
	delivered := unitsAt(f.advance(t, time.Hour))

	if want := []unitAt{{1, sim.ToFacility, 2, 0}}; !reflect.DeepEqual(atCall, want) {
		t.Errorf("after one hour %v, want the ambulance at the call heading to the hospital", atCall)
	}
	if want := []unitAt{{1, sim.Idle, 0, 0}}; !reflect.DeepEqual(delivered, want) {
		t.Errorf("after two hours %v, want the ambulance idle at the hospital", delivered)
	}
}

func TestAdvanceStopsAUnitPartWayAndReplansFromThere(t *testing.T) {
	f := newFleet(t, 50, sim.FleetConfig{Seed: 1, Ambulances: 1})
	f.dispatch(t, sim.MethodLP, []triage.Call{medicalAt2}, f.dry)

	moved := f.advance(t, 90*time.Second)

	if got := unitsAt(moved); !reflect.DeepEqual(got, []unitAt{{1, sim.ToCall, 1, 2}}) || moved[0].Leg.CostSec != 60 {
		t.Errorf("after 90 s %v costing %v, want the ambulance at vertex 1 with 60 s left to the call", got, moved[0].Leg.CostSec)
	}
}

func TestNewFleetStationsUnitsAtTheirBases(t *testing.T) {
	f := newFleet(t, 50, sim.FleetConfig{Seed: 1, Ambulances: 1, Boats: 1})

	if got := unitsAt(f.fleet.Units()); !reflect.DeepEqual(got, []unitAt{{1, sim.Idle, 0, 0}, {2, sim.Idle, 4, 0}}) {
		t.Errorf("units %v, want the ambulance idle at the hospital and the boat at the camp", got)
	}
}

func TestNewFleetStationsUnitsAtDepotsWhenGiven(t *testing.T) {
	f := newFleet(t, 50, sim.FleetConfig{Seed: 1, Ambulances: 2, Boats: 1, AmbulanceDepots: []int32{2}, BoatDepots: []int32{3}})

	want := []unitAt{{1, sim.Idle, 2, 0}, {2, sim.Idle, 2, 0}, {3, sim.Idle, 3, 0}}
	if got := unitsAt(f.fleet.Units()); !reflect.DeepEqual(got, want) {
		t.Errorf("units %v, want both ambulances at the ambulance depot (2) and the boat at the boat depot (3)", got)
	}
}

func TestParseMethod(t *testing.T) {
	tests := []struct {
		raw     string
		want    sim.Method
		wantErr bool
	}{
		{"lp", sim.MethodLP, false},
		{"greedy", sim.MethodGreedy, false},
		{"", "", true},
		{"simplex", "", true},
	}
	for _, tt := range tests {
		got, err := sim.ParseMethod(tt.raw)
		if got != tt.want || (err != nil) != tt.wantErr {
			t.Errorf("ParseMethod(%q) = %q, %v; want %q, error %v", tt.raw, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestNewFleetNeedsABaseForEachKindOfUnit(t *testing.T) {
	g, err := graph.Build([]graph.Vertex{{Lat: 24.9, Lon: 67.0}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	onlyHospital := []facility.Facility{{ID: 100, Kind: facility.Hospital, Capacity: 50}}

	_, err = sim.NewFleet(g, reroute.NewPlanner(g, reroute.Options{}), onlyHospital, sim.FleetConfig{Ambulances: 1, Boats: 1})

	if err == nil {
		t.Error("stationed boats with no relief camp, want an error")
	}
}

func TestOccupancyCountsPeopleSentToEachFacility(t *testing.T) {
	f := newFleet(t, 50, sim.FleetConfig{Seed: 1, Ambulances: 1, Boats: 1})
	before := f.fleet.Occupancy()

	f.dispatch(t, sim.MethodLP, []triage.Call{medicalAt2, deepAt3}, f.dry)

	if want := map[int]int{100: 0, 200: 0}; !reflect.DeepEqual(before, want) {
		t.Errorf("occupancy before dispatch = %v, want %v", before, want)
	}
	if got, want := f.fleet.Occupancy(), map[int]int{100: 2, 200: 8}; !reflect.DeepEqual(got, want) {
		t.Errorf("occupancy after dispatch = %v, want %v: 2 people to the hospital, 8 to the camp", got, want)
	}
}
