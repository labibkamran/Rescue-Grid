// Package world loads everything the engine runs on from a data directory and wires it together: the road graph and
// facilities and depots written by cmd/ingest (each snapped to its nearest road vertex within maxSnapDistM), the flood
// hotspots, replays and triage weights, the synthetic calls and fleet from Options.Seed (A4), the corridor keeper and
// the scenario engine. The server and the scenario runner both start from Load, so they run the same world.
//
// Tracked routes are refreshed every routeRefresh of Options.Clock, since a reopened road can shorten them. The
// corridor graph keeps facilities plus one arterial junction per corridorCellDeg cell, each linked to its
// corridorNeighbours nearest (see package apsp for the measurements behind both values). Calls arrive at
// dryCallsPerHour in a dry city and up to dryCallsPerHour + floodCallsPerHour at a 2022-sized flood, and the fleet is
// the project document's 30 units, split into ambulances and boats; all of these are assumptions. Options.Ambulances
// and Options.Boats resize the fleet (the server's -ambulances and -boats, and the fleet-size sweep); 0 keeps the
// default.
package world

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/apsp"
	"github.com/labibkamran/Rescue-Grid/internal/depot"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

const (
	maxSnapDistM = 1000
	routeRefresh = 30 * time.Second

	corridorCellDeg    = 0.01
	corridorNeighbours = 16

	dryCallsPerHour   = 1
	floodCallsPerHour = 30

	DefaultAmbulances = 20
	DefaultBoats      = 10
)

var ErrInvalidFleet = errors.New("invalid fleet size")

type Options struct {
	Seed       uint64
	Clock      func() time.Time
	Ambulances int
	Boats      int
}

type World struct {
	Graph      *graph.Graph
	Facilities []facility.Facility
	Depots     []depot.Depot
	LoadTime   time.Duration
	Flood      *flood.Store
	Driver     *sim.FloodDriver
	Engine     *sim.Engine
	Corridor   *sim.CorridorKeeper
	Triage     *triage.Queue
	Fleet      *sim.Fleet
}

func Load(dataDir string, opts Options) (*World, error) {
	if opts.Ambulances < 0 || opts.Boats < 0 {
		return nil, fmt.Errorf("%w: %d ambulances and %d boats; neither may be negative", ErrInvalidFleet, opts.Ambulances, opts.Boats)
	}
	start := time.Now()
	g, err := decodeGraph(filepath.Join(dataDir, "graph.bin"))
	if err != nil {
		return nil, err
	}
	fs, err := readFacilities(filepath.Join(dataDir, "facilities.json"))
	if err != nil {
		return nil, err
	}
	ds, err := readFile(filepath.Join(dataDir, "depots.json"), depot.Read)
	if err != nil {
		return nil, fmt.Errorf("%w (run: go run ./cmd/ingest)", err)
	}
	index := geo.NewIndex(g.Lat, g.Lon)
	snapped, dropped := facility.Snap(fs, index, maxSnapDistM)
	depots, depotsDropped := depot.Snap(ds, index, maxSnapDistM)
	store := flood.NewStore(flood.DrySnapshot(g.NumEdges(), time.Now()))
	driver, err := loadFlood(dataDir, g, store)
	if err != nil {
		return nil, err
	}
	weights, err := readFile(filepath.Join(dataDir, "triage.json"), triage.ReadWeights)
	if err != nil {
		return nil, err
	}
	queue := triage.NewQueue(weights)
	planner := reroute.NewPlanner(g, reroute.Options{Workers: runtime.NumCPU(), Refresh: routeRefresh})
	fleet, err := sim.NewFleet(g, planner, snapped, sim.FleetConfig{
		Seed: opts.Seed, Ambulances: orDefault(opts.Ambulances, DefaultAmbulances), Boats: orDefault(opts.Boats, DefaultBoats),
		AmbulanceDepots: depot.Vertices(depots, depot.Ambulance), BoatDepots: depot.Vertices(depots, depot.Boat),
	})
	if err != nil {
		return nil, err
	}
	corridor := apsp.CorridorVertices(g, facilityVertices(snapped), corridorCellDeg)
	keeper := sim.NewCorridorKeeper(g, corridor, corridorNeighbours)
	calls := sim.CallConfig{Seed: opts.Seed, DryPerHour: dryCallsPerHour, FloodPerHour: floodCallsPerHour}
	engine := sim.NewEngine(sim.EngineConfig{
		Driver: driver, Store: store, Planner: planner, Calls: sim.NewCallGenerator(g, calls), Triage: queue,
		Fleet: fleet, Corridor: keeper, Clock: opts.Clock,
	})
	loadTime := time.Since(start)
	slog.Info("loaded", "vertices", g.NumVertices(), "edges", g.NumEdges(),
		"facilities", len(snapped), "facilitiesOffGraph", dropped, "depots", len(depots), "depotsOffGraph", depotsDropped, "replays", driver.ReplayNames(),
		"corridorVertices", len(corridor), "ms", loadTime.Milliseconds())
	return &World{
		Graph: g, Facilities: snapped, Depots: depots, LoadTime: loadTime, Flood: store, Driver: driver, Engine: engine,
		Corridor: keeper, Triage: queue, Fleet: fleet,
	}, nil
}

func orDefault(n, fallback int) int {
	if n == 0 {
		return fallback
	}
	return n
}

func facilityVertices(fs []facility.Facility) []int32 {
	vertices := make([]int32, len(fs))
	for i, f := range fs {
		vertices[i] = f.Vertex
	}
	return vertices
}

func decodeGraph(path string) (*graph.Graph, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w (run: go run ./cmd/ingest)", err)
	}
	defer f.Close()
	return graph.Decode(f)
}

func readFacilities(path string) ([]facility.Facility, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w (run: go run ./cmd/ingest)", err)
	}
	defer f.Close()
	return facility.Read(f)
}
