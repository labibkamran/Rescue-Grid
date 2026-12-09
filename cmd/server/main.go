// Command server loads data/graph.bin and data/facilities.json (written by cmd/ingest), snaps each facility to its
// nearest road vertex, loads the flood hotspots, replays and triage weights, and serves the JSON API under /api/ and
// the Leaflet frontend from web/. It listens on localhost by default because the engine is a single-laptop
// prototype, not a public service (project document, Scope). Every connection phase but the response has a timeout
// (event streams stay open), and SIGINT or SIGTERM shuts the server down gracefully: request contexts derive from
// the signal context, so open event streams end too.
//
// The scenario loop advances the rain one simulated hour every -tick and streams flood and route changes to the
// browser; tracked routes are also refreshed every routeRefresh, since a reopened road can shorten them. After each
// step the corridor matrix (facilities plus one arterial junction per corridorCellDeg cell, each linked to its
// corridorNeighbours nearest; see package apsp for the measurements behind both values) is rebuilt in the background.
//
// Each step also admits synthetic calls (dryCallsPerHour in a dry city, up to dryCallsPerHour + floodCallsPerHour
// at a 2022-sized flood; assumptions, see sim.CallGenerator) drawn from -seed, moves the fleet of ambulances and
// boats (the project document's 30 units, split as an assumption) and runs a dispatch round on the waiting calls.
//
//	go run ./cmd/server [-addr 127.0.0.1:8080] [-data data] [-web web] [-bench bench/results.csv] [-tick 2s] [-seed 1]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/apsp"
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
	ambulances        = 20
	boats             = 10
	shutdownTimeout   = 10 * time.Second
)

type config struct {
	addr, dataDir, webDir string
	benchFile             string
	tick                  time.Duration
	seed                  uint64
}

func main() {
	var cfg config
	flag.StringVar(&cfg.addr, "addr", "127.0.0.1:8080", "listen address")
	flag.StringVar(&cfg.dataDir, "data", "data", "directory holding graph.bin, facilities.json and flood data")
	flag.StringVar(&cfg.webDir, "web", "web", "directory holding the frontend")
	flag.StringVar(&cfg.benchFile, "bench", filepath.Join("bench", "results.csv"), "benchmark results written by cmd/bench")
	flag.DurationVar(&cfg.tick, "tick", 2*time.Second, "wall time per simulated hour of rain")
	flag.Uint64Var(&cfg.seed, "seed", 1, "seed for synthetic calls, so runs are reproducible")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(2)
	}
}

func run(ctx context.Context, cfg config) error {
	deps, err := load(cfg.dataDir, cfg.seed)
	if err != nil {
		return err
	}
	deps.BenchFile = cfg.benchFile
	server := api.New(deps)
	mux := http.NewServeMux()
	mux.Handle("/api/", server)
	mux.Handle("/", http.FileServer(http.Dir(cfg.webDir)))
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	ln, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		return err
	}
	background, stopBackground := context.WithCancel(ctx)
	var workers sync.WaitGroup
	workers.Go(func() {
		deps.Corridor.Run(background, func(err error) { slog.Warn("corridor rebuild failed", "err", err) })
	})
	workers.Go(func() {
		deps.Engine.Run(background, cfg.tick, func(result sim.StepResult) {
			server.PublishStep(result)
			deps.Corridor.Update(deps.Flood.Load())
		})
	})
	deps.Corridor.Update(deps.Flood.Load())
	defer func() {
		stopBackground()
		workers.Wait()
	}()
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	slog.Info("listening", "url", "http://"+ln.Addr().String())
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func load(dataDir string, seed uint64) (api.Deps, error) {
	start := time.Now()
	g, err := decodeGraph(filepath.Join(dataDir, "graph.bin"))
	if err != nil {
		return api.Deps{}, err
	}
	fs, err := readFacilities(filepath.Join(dataDir, "facilities.json"))
	if err != nil {
		return api.Deps{}, err
	}
	snapped, dropped := facility.Snap(fs, geo.NewIndex(g.Lat, g.Lon), maxSnapDistM)
	store := flood.NewStore(flood.DrySnapshot(g.NumEdges(), time.Now()))
	driver, err := loadFlood(dataDir, g, store)
	if err != nil {
		return api.Deps{}, err
	}
	weights, err := readFile(filepath.Join(dataDir, "triage.json"), triage.ReadWeights)
	if err != nil {
		return api.Deps{}, err
	}
	queue := triage.NewQueue(weights)
	planner := reroute.NewPlanner(g, reroute.Options{Workers: runtime.NumCPU(), Refresh: routeRefresh})
	fleet, err := sim.NewFleet(g, planner, snapped, sim.FleetConfig{Seed: seed, Ambulances: ambulances, Boats: boats})
	if err != nil {
		return api.Deps{}, err
	}
	corridor := apsp.CorridorVertices(g, facilityVertices(snapped), corridorCellDeg)
	keeper := sim.NewCorridorKeeper(g, corridor, corridorNeighbours)
	calls := sim.CallConfig{Seed: seed, DryPerHour: dryCallsPerHour, FloodPerHour: floodCallsPerHour}
	engine := sim.NewEngine(sim.EngineConfig{
		Driver: driver, Store: store, Planner: planner, Calls: sim.NewCallGenerator(g, calls), Triage: queue,
		Fleet: fleet, Corridor: keeper,
	})
	loadTime := time.Since(start)
	slog.Info("loaded", "vertices", g.NumVertices(), "edges", g.NumEdges(),
		"facilities", len(snapped), "facilitiesOffGraph", dropped, "replays", driver.ReplayNames(),
		"corridorVertices", len(corridor), "ms", loadTime.Milliseconds())
	return api.Deps{
		Graph: g, Facilities: snapped, LoadTime: loadTime, Flood: store, Driver: driver, Engine: engine,
		Corridor: keeper, Triage: queue, Fleet: fleet,
	}, nil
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
