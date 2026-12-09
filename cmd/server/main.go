// Command server loads data/graph.bin and data/facilities.json (written by cmd/ingest), snaps each facility to its
// nearest road vertex, loads the flood hotspots and replays, and serves the JSON API under /api/ and the Leaflet
// frontend from web/. It listens on localhost by default because the engine is a single-laptop prototype, not a
// public service (project document, Scope). Every connection phase but the response has a timeout (event streams
// stay open), and SIGINT or SIGTERM shuts the server down gracefully: request contexts derive from the signal
// context, so open event streams end too.
//
//	go run ./cmd/server [-addr 127.0.0.1:8080] [-data data] [-web web]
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
	"syscall"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

const (
	maxSnapDistM    = 1000
	shutdownTimeout = 10 * time.Second
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	dataDir := flag.String("data", "data", "directory holding graph.bin and facilities.json")
	webDir := flag.String("web", "web", "directory holding the frontend")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *addr, *dataDir, *webDir); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(2)
	}
}

func run(ctx context.Context, addr, dataDir, webDir string) error {
	deps, err := load(dataDir)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", api.New(deps))
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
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
	loadTime := time.Since(start)
	slog.Info("loaded", "vertices", g.NumVertices(), "edges", g.NumEdges(),
		"facilities", len(snapped), "facilitiesOffGraph", dropped, "replays", driver.ReplayNames(),
		"ms", loadTime.Milliseconds())
	return api.Deps{Graph: g, Facilities: snapped, LoadTime: loadTime, Flood: store, Driver: driver}, nil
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
