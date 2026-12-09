// The travel table fills dispatch.Input's two time tables from the corridor matrix (project document, section 6:
// running Dijkstra on the full road graph for every unit, call and facility pair during dispatch is too slow). A road
// vertex is snapped to its nearest corridor vertex, and the hop between them costs its straight-line distance at
// accessSpeedMPerS, an assumption for local streets. The matrix follows car rules, so a unit's estimate ignores what
// its vehicle can do differently in water; the unit's real route is planned with its vehicle rules when it is sent.
//
// Feasibility rules (assumptions of this project): a unit cannot take a call with more people than it seats, an
// ambulance cannot take a call standing in ambulanceMaxDepthCM of water or more, a call with a medical need goes to
// a hospital and any other call to a relief camp.

package sim

import (
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

const (
	accessSpeedMPerS    = 5
	ambulanceMaxDepthCM = 20
)

type corridorStop struct {
	vertex    int32
	accessSec float64
}

type travelTable struct {
	g     *graph.Graph
	state *CorridorState
	index *geo.Index
}

func newTravelTable(g *graph.Graph, state *CorridorState) travelTable {
	vs := state.Corridor.Vertices
	lat, lon := make([]float64, len(vs)), make([]float64, len(vs))
	for i, v := range vs {
		lat[i], lon[i] = g.Lat[v], g.Lon[v]
	}
	return travelTable{g: g, state: state, index: geo.NewIndex(lat, lon)}
}

func (t travelTable) stop(v int32) corridorStop {
	id, distM, _ := t.index.Nearest(geo.Point{Lat: t.g.Lat[v], Lon: t.g.Lon[v]})
	return corridorStop{vertex: id, accessSec: distM / accessSpeedMPerS}
}

func (t travelTable) seconds(from, to corridorStop) float64 {
	return from.accessSec + t.state.Matrix.At(from.vertex, to.vertex) + to.accessSec
}

func (t travelTable) input(units []dispatch.Unit, calls []triage.Call, fs []facility.Facility, room []int) dispatch.Input {
	in := dispatch.Input{Units: units, Calls: calls}
	callStops := make([]corridorStop, len(calls))
	for c, call := range calls {
		callStops[c] = t.stop(call.Vertex)
	}
	for _, u := range units {
		from := t.stop(u.Vertex)
		row := make([]float64, len(calls))
		for c, call := range calls {
			row[c] = math.Inf(1)
			if fits(u, call) {
				row[c] = t.seconds(from, callStops[c])
			}
		}
		in.UnitToCall = append(in.UnitToCall, row)
	}
	in.CallToFacility = make([][]float64, len(calls))
	for f, fac := range fs {
		in.Facilities = append(in.Facilities, dispatch.Facility{ID: fac.ID, Capacity: room[f]})
		to := t.stop(fac.Vertex)
		for c, call := range calls {
			cost := math.Inf(1)
			if takes(fac, call) {
				cost = t.seconds(callStops[c], to)
			}
			in.CallToFacility[c] = append(in.CallToFacility[c], cost)
		}
	}
	return in
}

func fits(u dispatch.Unit, c triage.Call) bool {
	if c.People > u.Capacity {
		return false
	}
	return flood.Vehicle(u.Kind) != flood.Ambulance || c.DepthCM < ambulanceMaxDepthCM
}

func takes(f facility.Facility, c triage.Call) bool {
	return c.Medical == (f.Kind == facility.Hospital)
}
