// Fleet is the synthetic rescue fleet (assumption A4: generated from a fixed seed): ambulances stationed at random
// ambulance depots and boats at random boat depots (package depot), seating ambulanceSeats and boatSeats people
// (assumptions). A kind with no depots given starts at random hospitals (ambulances) or relief camps (boats), so a
// data set without depots still runs.
//
// Dispatch runs one round (project document, sections 9 and 10): the idle units, the batch of calls and every
// facility's remaining room go to the LP or the greedy baseline, with times from the corridor matrix. Each chosen
// unit then gets its real route to the call, planned with its vehicle rules. The matrix follows car rules, so it would
// pick ambulances the water has cut off (on the 2022 replay's peak it did so for every pick while 18 ambulances sat
// idle). Before solving, a BFS over the roads each vehicle can use (graph.Reachable, about 12 ms on Karachi) runs from
// every distinct idle unit position, one goroutine each, bounded by the fleet size, and marks the calls it misses
// unreachable for that unit; the real route then always exists. A facility's room is reserved when a unit is sent,
// so no camp or hospital is overfilled; Occupancy reports the people each holds, reservations included. The greedy objective on the same table is reported beside the chosen
// method's so the two can be compared on every round.
//
// Advance moves every busy unit along its leg by one step of simulated time. A unit finishes at most one leg per step,
// and the rest of the step is spent loading or unloading, so a trip shows on the map as unit to call, call to
// facility, then idle. A unit still under way stops at the last vertex it reached and its leg is planned again on
// the new flood snapshot, so units turn around when water closes their road; a unit cut off waits where it is and
// tries again next step. Unit ids run from 1 in stationing order. Fleet is safe for concurrent use: the scenario loop and the API both run rounds.

package sim

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

const (
	ambulanceSeats = 6
	boatSeats      = 10
)

type Method string

const (
	MethodLP     Method = "lp"
	MethodGreedy Method = "greedy"
)

func ParseMethod(raw string) (Method, error) {
	switch m := Method(raw); m {
	case MethodLP, MethodGreedy:
		return m, nil
	}
	return "", fmt.Errorf("method must be lp or greedy, got %q", raw)
}

type UnitStatus string

const (
	Idle       UnitStatus = "idle"
	ToCall     UnitStatus = "to_call"
	ToFacility UnitStatus = "to_facility"
)

type FleetConfig struct {
	Seed            uint64
	Ambulances      int
	Boats           int
	AmbulanceDepots []int32
	BoatDepots      []int32
}

type UnitView struct {
	dispatch.Unit
	Status     UnitStatus
	CallID     int
	FacilityID int
	Leg        reroute.Route
}

type Round struct {
	Method   Method
	Calls    []triage.Call
	Corridor *CorridorState
	Snapshot *flood.Snapshot
	Now      time.Time
}

type RoundResult struct {
	Method          Method
	Assignments     []dispatch.Assignment
	Objective       float64
	GreedyObjective float64
	Pivots          int
	Solves          int
	Runtime         time.Duration
	Unserved        []triage.Call
}

type fleetUnit struct {
	dispatch.Unit
	status   UnitStatus
	call     triage.Call
	facility int
	leg      reroute.Route
}

type Fleet struct {
	g          *graph.Graph
	planner    *reroute.Planner
	facilities []facility.Facility

	mu    sync.Mutex
	units []fleetUnit
	room  []int
}

func NewFleet(g *graph.Graph, planner *reroute.Planner, fs []facility.Facility, cfg FleetConfig) (*Fleet, error) {
	rng := rand.New(rand.NewPCG(cfg.Seed, cfg.Seed^0x6a09e667f3bcc909))
	f := &Fleet{g: g, planner: planner, facilities: fs, room: make([]int, len(fs))}
	for i, fac := range fs {
		f.room[i] = fac.Capacity - fac.Occupied
	}
	err := errors.Join(
		f.station(rng, stationing{flood.Ambulance, ambulanceSeats, cfg.Ambulances}, f.bases(cfg.AmbulanceDepots, facility.Hospital)),
		f.station(rng, stationing{flood.Boat, boatSeats, cfg.Boats}, f.bases(cfg.BoatDepots, facility.Camp)),
	)
	return f, err
}

type stationing struct {
	kind  flood.Vehicle
	seats int
	count int
}

func (f *Fleet) bases(depots []int32, fallback facility.Kind) []int32 {
	if len(depots) > 0 {
		return depots
	}
	var bases []int32
	for _, fac := range f.facilities {
		if fac.Kind == fallback {
			bases = append(bases, fac.Vertex)
		}
	}
	return bases
}

func (f *Fleet) station(rng *rand.Rand, s stationing, bases []int32) error {
	if s.count > 0 && len(bases) == 0 {
		return fmt.Errorf("no depot or facility to station %d %s units at", s.count, s.kind)
	}
	for range s.count {
		u := dispatch.Unit{ID: len(f.units) + 1, Kind: string(s.kind), Capacity: s.seats, Vertex: bases[rng.IntN(len(bases))]}
		f.units = append(f.units, fleetUnit{Unit: u, status: Idle, facility: -1})
	}
	return nil
}

func (f *Fleet) Units() []UnitView {
	f.mu.Lock()
	defer f.mu.Unlock()
	views := make([]UnitView, len(f.units))
	for i, u := range f.units {
		views[i] = f.view(u)
	}
	return views
}

func (f *Fleet) Occupancy() map[int]int {
	f.mu.Lock()
	defer f.mu.Unlock()
	occupied := make(map[int]int, len(f.facilities))
	for i, fac := range f.facilities {
		occupied[fac.ID] = fac.Capacity - f.room[i]
	}
	return occupied
}

func (f *Fleet) view(u fleetUnit) UnitView {
	v := UnitView{Unit: u.Unit, Status: u.status, Leg: u.leg}
	if u.status != Idle {
		v.CallID, v.FacilityID = u.call.ID, f.facilities[u.facility].ID
	}
	return v
}

func (f *Fleet) Dispatch(ctx context.Context, r Round) (RoundResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	start, w := time.Now(), dispatch.DefaultWeights()
	in := newTravelTable(f.g, r.Corridor).input(f.idle(), r.Calls, f.facilities, f.room)
	f.blockUnreachable(in, r.Snapshot)
	res := RoundResult{Method: r.Method, GreedyObjective: dispatch.Objective(in, w, dispatch.GreedyNearest(in, w))}
	chosen, err := solve(r.Method, in, &res)
	if err != nil {
		return RoundResult{}, err
	}
	if err := f.send(ctx, chosen, r); err != nil {
		return RoundResult{}, err
	}
	res.Assignments, res.Objective = chosen, dispatch.Objective(in, w, chosen)
	res.Unserved, res.Runtime = unserved(r.Calls, chosen), time.Since(start)
	return res, nil
}

func (f *Fleet) idle() []dispatch.Unit {
	var idle []dispatch.Unit
	for _, u := range f.units {
		if u.status == Idle {
			idle = append(idle, u.Unit)
		}
	}
	return idle
}

type origin struct {
	vertex  int32
	vehicle flood.Vehicle
}

func (f *Fleet) blockUnreachable(in dispatch.Input, snap *flood.Snapshot) {
	var origins []origin
	for _, u := range in.Units {
		if o := (origin{u.Vertex, flood.Vehicle(u.Kind)}); !slices.Contains(origins, o) {
			origins = append(origins, o)
		}
	}
	reach := make([][]bool, len(origins))
	var wg sync.WaitGroup
	for i, o := range origins {
		wg.Go(func() {
			w := snap.VehicleWeight(f.g, o.vehicle)
			reach[i] = f.g.Reachable([]int32{o.vertex}, func(e int32) bool { return !math.IsInf(w(e), 1) })
		})
	}
	wg.Wait()
	for u, unit := range in.Units {
		reached := reach[slices.Index(origins, origin{unit.Vertex, flood.Vehicle(unit.Kind)})]
		for c, call := range in.Calls {
			if !reached[call.Vertex] {
				in.UnitToCall[u][c] = math.Inf(1)
			}
		}
	}
}

func solve(m Method, in dispatch.Input, res *RoundResult) ([]dispatch.Assignment, error) {
	if m == MethodGreedy {
		return dispatch.GreedyNearest(in, dispatch.DefaultWeights()), nil
	}
	lp, err := dispatch.LP(in, dispatch.DefaultWeights())
	res.Pivots, res.Solves = lp.Pivots, lp.Solves
	return lp.Assignments, err
}

func (f *Fleet) send(ctx context.Context, chosen []dispatch.Assignment, r Round) error {
	legs := make([]reroute.Route, len(chosen))
	for i, a := range chosen {
		u, call := f.unit(a.UnitID), callByID(r.Calls, a.CallID)
		legs[i] = reroute.Route{Source: u.Vertex, Target: call.Vertex, Vehicle: flood.Vehicle(u.Kind)}
	}
	planned, err := f.planner.Recompute(ctx, legs, r.Snapshot, r.Now)
	if err != nil {
		return err
	}
	for i, a := range chosen {
		u, fi := f.unit(a.UnitID), f.facilityIndex(a.FacilityID)
		u.status, u.call, u.facility, u.leg = ToCall, callByID(r.Calls, a.CallID), fi, planned[i]
		f.room[fi] -= u.call.People
	}
	return nil
}

func (f *Fleet) unit(id int) *fleetUnit { return &f.units[id-1] }

func (f *Fleet) facilityIndex(id int) int {
	return slices.IndexFunc(f.facilities, func(fac facility.Facility) bool { return fac.ID == id })
}

func callByID(calls []triage.Call, id int) triage.Call {
	return calls[slices.IndexFunc(calls, func(c triage.Call) bool { return c.ID == id })]
}

func unserved(calls []triage.Call, sent []dispatch.Assignment) []triage.Call {
	var out []triage.Call
	for _, c := range calls {
		if !slices.ContainsFunc(sent, func(a dispatch.Assignment) bool { return a.CallID == c.ID }) {
			out = append(out, c)
		}
	}
	return out
}

func (f *Fleet) Advance(ctx context.Context, step time.Duration, snap *flood.Snapshot, now time.Time) ([]UnitView, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	next := slices.Clone(f.units)
	var moved []int
	var legs []reroute.Route
	for i := range next {
		u := &next[i]
		if u.status == Idle {
			continue
		}
		moved = append(moved, i)
		if leg, ok := f.move(u, step.Seconds(), snap); ok {
			legs = append(legs, leg)
		}
	}
	planned, err := f.planner.Recompute(ctx, legs, snap, now)
	if err != nil {
		return nil, err
	}
	views := make([]UnitView, len(moved))
	for i, j := range moved {
		u := &next[j]
		if u.status != Idle {
			u.leg, planned = planned[0], planned[1:]
		}
		views[i] = f.view(*u)
	}
	f.units = next
	return views, nil
}

func (f *Fleet) move(u *fleetUnit, seconds float64, snap *flood.Snapshot) (reroute.Route, bool) {
	vehicle := flood.Vehicle(u.Kind)
	if seconds < u.leg.CostSec {
		u.Vertex = reached(u.leg, seconds, snap.VehicleWeight(f.g, vehicle), u.Vertex)
		return reroute.Route{Source: u.Vertex, Target: u.leg.Target, Vehicle: vehicle}, true
	}
	u.Vertex = u.leg.Target
	if u.status == ToFacility {
		u.status, u.call, u.facility, u.leg = Idle, triage.Call{}, -1, reroute.Route{}
		return reroute.Route{}, false
	}
	u.status = ToFacility
	return reroute.Route{Source: u.Vertex, Target: f.facilities[u.facility].Vertex, Vehicle: vehicle}, true
}

func reached(leg reroute.Route, seconds float64, w func(int32) float64, from int32) int32 {
	at, elapsed := from, 0.0
	for i, e := range leg.Edges {
		if elapsed += w(e); elapsed > seconds {
			break
		}
		at = leg.Vertices[i+1]
	}
	return at
}
