// Command server loads data/graph.bin and data/facilities.json (written by cmd/ingest), snaps each facility to its
// nearest road vertex, loads the flood hotspots and replays, and serves the JSON API under /api/ and the Leaflet
// frontend from web/. It listens on localhost by default because the engine is a single-laptop prototype, not a
// public service (project document, Scope). Every connection phase but the response has a timeout (event streams
// stay open), and SIGINT or SIGTERM shuts the server down gracefully: request contexts derive from the signal
// context, so open event streams end too.
//
// The scenario loop advances the rain one simulated hour every -tick and streams flood and route changes to the
// browser; tracked routes are also refreshed every routeRefresh, since a reopened road can shorten them.
//
//	go run ./cmd/server [-addr 127.0.0.1:8080] [-data data] [-web web] [-tick 2s]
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
	"syscall"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

const (
	maxSnapDistM    = 1000
	routeRefresh    = 30 * time.Second
	shutdownTimeout = 10 * time.Second
)

type config struct {
	addr, dataDir, webDir string
	tick                  time.Duration
}

func main() {
	var cfg config
	flag.StringVar(&cfg.addr, "addr", "127.0.0.1:8080", "listen address")
	flag.StringVar(&cfg.dataDir, "data", "data", "directory holding graph.bin, facilities.json and flood data")
	flag.StringVar(&cfg.webDir, "web", "web", "directory holding the frontend")
	flag.DurationVar(&cfg.tick, "tick", 2*time.Second, "wall time per simulated hour of rain")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(2)
	}
}

func run(ctx context.Context, cfg config) error {
	deps, err := load(cfg.dataDir)
	if err != nil {
		return err
	}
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
	scenarioCtx, stopScenario := context.WithCancel(ctx)
	scenarioDone := make(chan struct{})
	go func() {
		defer close(scenarioDone)
		deps.Engine.Run(scenarioCtx, cfg.tick, server.PublishStep)
	}()
	defer func() {
		stopScenario()
		<-scenarioDone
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

func load(dataDir string) (api.Deps, error) {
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
	engine := sim.NewEngine(sim.EngineConfig{
		Driver: driver, Store: store,
		Planner: reroute.NewPlanner(g, reroute.Options{Workers: runtime.NumCPU(), Refresh: routeRefresh}),
	})
	loadTime := time.Since(start)
	slog.Info("loaded", "vertices", g.NumVertices(), "edges", g.NumEdges(),
		"facilities", len(snapped), "facilitiesOffGraph", dropped, "replays", driver.ReplayNames(),
		"ms", loadTime.Milliseconds())
	return api.Deps{Graph: g, Facilities: snapped, LoadTime: loadTime, Flood: store, Driver: driver, Engine: engine}, nil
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
