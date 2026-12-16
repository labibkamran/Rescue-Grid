// End-to-end test of the ingest pipeline on the committed Karachi extract. It is an internal test (package main)
// because a command exposes no importable API; it calls run and reads the written files back through their public
// decoders. Skipped with -short because it parses the full extract.

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/depot"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func TestRunWritesReadableGraphFacilitiesAndDepots(t *testing.T) {
	if testing.Short() {
		t.Skip("parses the full Karachi extract")
	}
	out := t.TempDir()

	if err := run(context.Background(), filepath.Join("..", "..", defaultPBF), out); err != nil {
		t.Fatalf("run: %v", err)
	}

	g := decodeGraph(t, filepath.Join(out, "graph.bin"))
	if cl := g.Components(); len(cl.Size) != 1 {
		t.Errorf("graph.bin has %d components, want only the largest", len(cl.Size))
	}
	fs := readFacilities(t, filepath.Join(out, "facilities.json"))
	if len(fs) < 300 {
		t.Errorf("only %d facilities, want the ~330 hospitals and camps", len(fs))
	}
	ds := readDepots(t, filepath.Join(out, "depots.json"))
	if len(ds) != 34 {
		t.Errorf("%d depots, want the 20 named ambulance and 14 named fire stations", len(ds))
	}
	if leftovers, _ := filepath.Glob(filepath.Join(out, "*.tmp*")); len(leftovers) != 0 {
		t.Errorf("temporary files left behind: %v", leftovers)
	}
}

func decodeGraph(t *testing.T, path string) *graph.Graph {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := graph.Decode(f)
	if err != nil {
		t.Fatalf("Decode %s: %v", path, err)
	}
	return g
}

func readFacilities(t *testing.T, path string) []facility.Facility {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fs, err := facility.Read(f)
	if err != nil {
		t.Fatalf("Read %s: %v", path, err)
	}
	return fs
}

func readDepots(t *testing.T, path string) []depot.Depot {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ds, err := depot.Read(f)
	if err != nil {
		t.Fatalf("Read %s: %v", path, err)
	}
	return ds
}
