// Command ingest converts the OSM extract into the files the server loads: data/graph.bin (the largest connected
// component of the drivable road graph, O1), data/facilities.json (hospitals and relief camps) and data/depots.json
// (ambulance and fire stations units start from). Each is written to a temporary file and renamed into place, so an
// interrupted run never leaves a half-written cache behind.
//
//	go run ./cmd/ingest [-pbf karachi-map/....osm.pbf] [-out data]
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/depot"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

const defaultPBF = "karachi-map/planet_66.757,24.774_67.443,25.126.osm.pbf"

func main() {
	pbf := flag.String("pbf", defaultPBF, "OpenStreetMap PBF extract")
	out := flag.String("out", "data", "output directory for graph.bin, facilities.json and depots.json")
	flag.Parse()
	if err := run(context.Background(), *pbf, *out); err != nil {
		slog.Error("ingest failed", "err", err)
		os.Exit(2)
	}
}

func run(ctx context.Context, pbf, outDir string) error {
	start := time.Now()
	res, err := osmload.LoadFile(ctx, pbf)
	if err != nil {
		return err
	}
	full := res.Graph
	g, _ := full.LargestComponent()
	slog.Info("graph built", "vertices", g.NumVertices(), "edges", g.NumEdges(),
		"droppedVertices", full.NumVertices()-g.NumVertices(), "skippedRoads", res.SkippedRoads,
		"seconds", time.Since(start).Seconds())
	if err := writeAtomic(filepath.Join(outDir, "graph.bin"), g.Encode); err != nil {
		return err
	}
	places, err := osmload.LoadPlaces(ctx, pbf)
	if err != nil {
		return err
	}
	fs, ds := facility.Select(places), depot.Select(places)
	slog.Info("places selected", "facilities", len(fs), "depots", len(ds), "places", len(places))
	err = writeAtomic(filepath.Join(outDir, "facilities.json"), func(w io.Writer) error {
		return facility.Write(w, fs)
	})
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(outDir, "depots.json"), func(w io.Writer) error {
		return depot.Write(w, ds)
	})
}

func writeAtomic(path string, write func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := write(tmp); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
