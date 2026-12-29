// Command server loads data/graph.bin and data/facilities.json (written by cmd/ingest), snaps each facility to its
// nearest road vertex, loads the flood hotspots, replays and triage weights, and serves the JSON API under /api/ and
// the Leaflet frontend from web/. It listens on localhost by default because the engine is a single-laptop
// prototype, not a public service (project document, Scope). Every connection phase but the response has a timeout
// (event streams stay open), and SIGINT or SIGTERM shuts the server down gracefully: request contexts derive from
// the signal context, so open event streams end too.
//
// The world (package world) is loaded from -data with calls and fleet drawn from -seed. The scenario clock starts at
// once and advances the rain one simulated hour every -tick (POST /api/sim/start and /api/sim/stop change or pause
// it): each step admits synthetic calls, moves the ambulances and boats, runs a
// dispatch round and recomputes tracked routes the flood affected, and the changes stream to the browser. After each
// step the corridor matrix is rebuilt in the background.
//
// Files from web/ are sent with Cache-Control: no-cache, so the browser checks Last-Modified on every load and never
// pairs a new index.html with scripts it cached before an update (the cost is a 304 per file).
//
//	go run ./cmd/server [-addr 127.0.0.1:8080] [-data data] [-web web] [-bench bench/results.csv] [-tick 2s] [-seed 1]
//		[-ambulances 20] [-boats 10]
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/world"
)

const shutdownTimeout = 10 * time.Second

type config struct {
	addr, dataDir, webDir string
	benchFile, reportDir  string
	tick                  time.Duration
	seed                  uint64
	ambulances, boats     int
}

func main() {
	var cfg config
	flag.StringVar(&cfg.addr, "addr", "127.0.0.1:8080", "listen address")
	flag.StringVar(&cfg.dataDir, "data", "data", "directory holding graph.bin, facilities.json and flood data")
	flag.StringVar(&cfg.webDir, "web", "web", "directory holding the frontend")
	flag.StringVar(&cfg.benchFile, "bench", filepath.Join("bench", "results.csv"), "benchmark results written by cmd/bench")
	flag.StringVar(&cfg.reportDir, "reports", "bench", "directory holding scenarios.csv and fleet.csv from cmd/scenario")
	flag.DurationVar(&cfg.tick, "tick", 2*time.Second, "wall time per simulated hour of rain")
	flag.Uint64Var(&cfg.seed, "seed", 1, "seed for synthetic calls, so runs are reproducible")
	flag.IntVar(&cfg.ambulances, "ambulances", world.DefaultAmbulances, "ambulances in the fleet (0 keeps the default)")
	flag.IntVar(&cfg.boats, "boats", world.DefaultBoats, "rescue boats in the fleet (0 keeps the default)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(2)
	}
}

func run(ctx context.Context, cfg config) error {
	w, err := world.Load(cfg.dataDir, world.Options{Seed: cfg.seed, Ambulances: cfg.ambulances, Boats: cfg.boats})
	if err != nil {
		return err
	}
	deps := api.Deps{
		Graph: w.Graph, Facilities: w.Facilities, Depots: w.Depots, LoadTime: w.LoadTime, Flood: w.Flood, Driver: w.Driver,
		Engine: w.Engine, Corridor: w.Corridor, Triage: w.Triage, Fleet: w.Fleet, BenchFile: cfg.benchFile,
		ReportDir: cfg.reportDir,
	}
	server := api.New(deps)
	mux := http.NewServeMux()
	mux.Handle("/api/", server)
	mux.Handle("/", webFiles(cfg.webDir))
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	if err := w.Engine.Start(sim.ClockSettings{Interval: cfg.tick}); err != nil {
		return err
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
		deps.Engine.Run(background, func(result sim.StepResult) {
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

func webFiles(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
}
