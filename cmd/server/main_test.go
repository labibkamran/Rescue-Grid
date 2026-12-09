// Tests for loading the server's data files. Internal test (package main) because a command exposes no importable
// API; the fixtures are written with the same public encoders cmd/ingest uses.

package main

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

var bases = []facility.Facility{
	{ID: 0, Kind: facility.Hospital, Name: "hospital", Lat: 24.90, Lon: 67.05, Capacity: 50},
	{ID: 1, Kind: facility.Camp, Name: "camp", Lat: 24.86, Lon: 67.01, Capacity: 300},
}

func writeFixtures(t *testing.T, fs []facility.Facility) string {
	t.Helper()
	dir := t.TempDir()
	g, err := graph.Build([]graph.Vertex{{Lat: 24.86, Lon: 67.01}, {Lat: 24.90, Lon: 67.05}},
		[]graph.Edge{{From: 0, To: 1, LengthM: 6000, BaseTimeS: 400}})
	if err != nil {
		t.Fatal(err)
	}
	gf, err := os.Create(filepath.Join(dir, "graph.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer gf.Close()
	if err := g.Encode(gf); err != nil {
		t.Fatal(err)
	}
	ff, err := os.Create(filepath.Join(dir, "facilities.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer ff.Close()
	if err := facility.Write(ff, fs); err != nil {
		t.Fatal(err)
	}
	hotspots := `{"type":"FeatureCollection","features":[]}`
	if err := os.WriteFile(filepath.Join(dir, "hotspots.geojson"), []byte(hotspots), 0o600); err != nil {
		t.Fatal(err)
	}
	weights := `{"medical":5,"depthPerM":3,"people":2,"waitPerMinute":0.1}`
	if err := os.WriteFile(filepath.Join(dir, "triage.json"), []byte(weights), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadSnapsFacilitiesAndDropsOffGraphOnes(t *testing.T) {
	dir := writeFixtures(t, []facility.Facility{
		{ID: 0, Kind: facility.Hospital, Name: "on graph", Lat: 24.9001, Lon: 67.0501, Capacity: 50},
		{ID: 1, Kind: facility.Camp, Name: "20 km away", Lat: 25.08, Lon: 67.05, Capacity: 300},
		{ID: 2, Kind: facility.Camp, Name: "on graph", Lat: 24.8601, Lon: 67.0101, Capacity: 300},
	})

	deps, err := load(dir, 1)

	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if deps.Graph.NumVertices() != 2 || len(deps.Facilities) != 2 || deps.Facilities[0].Vertex != 1 || deps.Facilities[1].Vertex != 0 {
		t.Errorf("deps = V=%d facilities %+v, want V=2, facility 0 at vertex 1 and facility 2 at vertex 0",
			deps.Graph.NumVertices(), deps.Facilities)
	}
}

func TestLoadExplainsMissingDataFiles(t *testing.T) {
	_, err := load(t.TempDir(), 1)

	if err == nil || !strings.Contains(err.Error(), "go run ./cmd/ingest") {
		t.Errorf("err = %v, want a hint to run cmd/ingest", err)
	}
}

func TestRunFailsWhenPortIsTaken(t *testing.T) {
	dir := writeFixtures(t, bases)
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()

	err = run(context.Background(), config{addr: taken.Addr().String(), dataDir: dir, webDir: t.TempDir(), tick: time.Second})

	if err == nil || !strings.Contains(err.Error(), "address already in use") {
		t.Errorf("run on a taken port = %v, want an address-in-use error", err)
	}
}

func TestRunShutsDownWhenContextIsCancelled(t *testing.T) {
	dir := writeFixtures(t, bases)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := run(ctx, config{addr: "127.0.0.1:0", dataDir: dir, webDir: t.TempDir(), tick: time.Millisecond}); err != nil {
		t.Errorf("run after cancel = %v, want clean shutdown", err)
	}
}

func TestLoadNamesReplaysByFile(t *testing.T) {
	dir := writeFixtures(t, bases)
	fixture, err := os.ReadFile(filepath.Join("..", "..", "internal", "flood", "testdata", "openmeteo_2020-08-27.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "replay"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "replay", "2020.json"), fixture, 0o600); err != nil {
		t.Fatal(err)
	}

	deps, err := load(dir, 1)

	if err != nil || !slices.Equal(deps.Driver.ReplayNames(), []string{"2020"}) {
		t.Errorf("load = %v, replays %v; want replay 2020", err, deps.Driver.ReplayNames())
	}
}

func TestLoadRejectsBrokenHotspots(t *testing.T) {
	dir := writeFixtures(t, bases)
	if err := os.WriteFile(filepath.Join(dir, "hotspots.geojson"), []byte(`{"features":`), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := load(dir, 1)

	if err == nil || !strings.Contains(err.Error(), "hotspots.geojson") {
		t.Errorf("err = %v, want an error naming hotspots.geojson", err)
	}
}
