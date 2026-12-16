// Re-routing after the flood changes: a fresh A* per update against D* Lite (route.Incremental) repairing its last
// answer, on 10 fixed Karachi trips and two workloads. The storm workload is the engine's own: the 18 hourly
// snapshots of an 80 mm/h storm from the hotspot model, where rain moves across the whole city and about half of all
// edge multipliers change every hour. The closure workload closes every road leaving a vertex within 300 m of the
// midpoint of the trip's current path, ten times in a row, the way a reported blockage lands on a route. Both
// methods replay the same updates, and both pay for the first search on the starting weights. Updates are built
// before timing, so only the searching is measured.

package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const (
	incrementalTrips = 10
	stormPeakMM      = 80
	stormHours       = 18
	closuresPerTrip  = 10
	closureRadiusM   = 300
	floodWindowHours = 3
	neverClosed      = math.MaxInt16
)

type update struct {
	w       route.Weight
	changed []int32
}

type trip struct {
	source, target int32
	start          route.Weight
	updates        []update
}

func incrementalCases(g *graph.Graph, dataDir string) ([]benchCase, error) {
	storm, err := stormTrips(g, dataDir)
	if err != nil {
		return nil, err
	}
	closures := closureTrips(g)
	return []benchCase{
		tripsCase("storm-reroute/astar", g, storm, replayAStar),
		tripsCase("storm-reroute/dstar-lite", g, storm, replayIncremental),
		tripsCase("closure-reroute/astar", g, closures, replayAStar),
		tripsCase("closure-reroute/dstar-lite", g, closures, replayIncremental),
	}, nil
}

func tripsCase(name string, g *graph.Graph, trips []trip, replay func(*graph.Graph, trip)) benchCase {
	return benchCase{name, measured, []size{{n: g.NumVertices(), m: g.NumEdges()}}, func(size) func() error {
		return func() error {
			for _, t := range trips {
				replay(g, t)
			}
			return nil
		}
	}}
}

func replayAStar(g *graph.Graph, t trip) {
	astar := route.NewAStar(g)
	astar.Search(t.source, t.target, t.start)
	for _, u := range t.updates {
		astar.Search(t.source, t.target, u.w)
	}
}

func replayIncremental(g *graph.Graph, t trip) {
	inc := route.NewIncremental(g, t.target, t.start)
	inc.Route(t.source)
	for _, u := range t.updates {
		inc.Reweight(u.w, u.changed)
		inc.Route(t.source)
	}
}

func stormTrips(g *graph.Graph, dataDir string) ([]trip, error) {
	f, err := os.Open(filepath.Join(dataDir, "hotspots.geojson"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	hotspots, err := flood.ReadHotspots(f)
	if err != nil {
		return nil, fmt.Errorf("hotspots: %w", err)
	}
	grid := flood.KarachiGrid()
	series, err := flood.Storm(grid, time.Time{}, stormPeakMM, stormHours)
	if err != nil {
		return nil, err
	}
	model, prev := flood.NewModel(g, grid, hotspots), flood.DrySnapshot(g.NumEdges(), time.Time{})
	updates := make([]update, 0, stormHours)
	for h := range stormHours {
		snap, err := model.Snapshot(series.Trailing(h, floodWindowHours), series.Times[h])
		if err != nil {
			return nil, fmt.Errorf("storm hour %d: %w", h, err)
		}
		updates = append(updates, update{w: snap.VehicleWeight(g, flood.Car), changed: changedMultipliers(prev, snap)})
		prev = snap
	}
	trips := make([]trip, 0, incrementalTrips)
	for _, q := range queries(g)[:incrementalTrips] {
		trips = append(trips, trip{source: q[0], target: q[1], start: route.BaseTime(g), updates: updates})
	}
	return trips, nil
}

func changedMultipliers(prev, next *flood.Snapshot) []int32 {
	var changed []int32
	for e := range next.Multiplier {
		if next.Multiplier[e] != prev.Multiplier[e] {
			changed = append(changed, int32(e))
		}
	}
	return changed
}

func closureTrips(g *graph.Graph) []trip {
	trips := make([]trip, 0, incrementalTrips)
	astar := route.NewAStar(g)
	for _, q := range queries(g)[:incrementalTrips] {
		closedAt := make([]int16, g.NumEdges())
		for e := range closedAt {
			closedAt[e] = neverClosed
		}
		t := trip{source: q[0], target: q[1], start: route.BaseTime(g)}
		w := t.start
		for step := range int16(closuresPerTrip) {
			vertices, _, ok := astar.Search(t.source, t.target, w).PathTo(t.target)
			if !ok {
				break
			}
			mid := vertices[len(vertices)/2]
			w = closedBy(g, closedAt, step)
			t.updates = append(t.updates, update{w: w, changed: closeAround(g, closedAt, mid, step)})
		}
		trips = append(trips, t)
	}
	return trips
}

func closeAround(g *graph.Graph, closedAt []int16, centre int32, step int16) []int32 {
	at := geo.Point{Lat: g.Lat[centre], Lon: g.Lon[centre]}
	var changed []int32
	for u := range int32(g.NumVertices()) {
		if geo.HaversineM(at, geo.Point{Lat: g.Lat[u], Lon: g.Lon[u]}) >= closureRadiusM {
			continue
		}
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			if closedAt[e] == neverClosed {
				closedAt[e] = step
				changed = append(changed, e)
			}
		}
	}
	return changed
}

func closedBy(g *graph.Graph, closedAt []int16, step int16) route.Weight {
	return func(e int32) float64 {
		if closedAt[e] <= step {
			return math.Inf(1)
		}
		return float64(g.BaseTime[e])
	}
}
