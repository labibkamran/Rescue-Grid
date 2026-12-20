// Tests for loading a world from a data directory written by worldtest.

package world_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/world"
	"github.com/labibkamran/Rescue-Grid/internal/world/worldtest"
)

func TestLoadSnapsFacilitiesAndDropsOffGraphOnes(t *testing.T) {
	dir := worldtest.WriteDir(t, []facility.Facility{
		{ID: 0, Kind: facility.Hospital, Name: "on graph", Lat: 24.9001, Lon: 67.0501, Capacity: 50},
		{ID: 1, Kind: facility.Camp, Name: "20 km away", Lat: 25.08, Lon: 67.05, Capacity: 300},
		{ID: 2, Kind: facility.Camp, Name: "on graph", Lat: 24.8601, Lon: 67.0101, Capacity: 300},
	})

	w, err := world.Load(dir, world.Options{Seed: 1})

	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if w.Graph.NumVertices() != 2 || len(w.Facilities) != 2 || w.Facilities[0].Vertex != 1 || w.Facilities[1].Vertex != 0 {
		t.Errorf("world = V=%d facilities %+v, want V=2, facility 0 at vertex 1 and facility 2 at vertex 0",
			w.Graph.NumVertices(), w.Facilities)
	}
}

func TestLoadStationsUnitsAtSnappedDepots(t *testing.T) {
	dir := worldtest.WriteDir(t, worldtest.Bases)
	depots := `[{"id":0,"kind":"ambulance","name":"on graph","lat":24.8601,"lon":67.0101},` +
		`{"id":1,"kind":"boat","name":"on graph","lat":24.8601,"lon":67.0101},` +
		`{"id":2,"kind":"boat","name":"20 km away","lat":25.08,"lon":67.05}]`
	if err := os.WriteFile(filepath.Join(dir, "depots.json"), []byte(depots), 0o600); err != nil {
		t.Fatal(err)
	}

	w, err := world.Load(dir, world.Options{Seed: 1})

	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(w.Depots) != 2 || w.Depots[0].Vertex != 0 || w.Depots[1].Vertex != 0 {
		t.Errorf("depots = %+v, want the two on-graph depots at vertex 0", w.Depots)
	}
	if away := slices.IndexFunc(w.Fleet.Units(), func(u sim.UnitView) bool { return u.Vertex != 0 }); away >= 0 {
		t.Errorf("unit %+v starts away from the depots at vertex 0", w.Fleet.Units()[away])
	}
}

func TestLoadSizesTheFleet(t *testing.T) {
	tests := []struct {
		name       string
		opts       world.Options
		ambulances int
		boats      int
	}{
		{"defaults", world.Options{Seed: 1}, 20, 10},
		{"chosen size", world.Options{Seed: 1, Ambulances: 3, Boats: 40}, 3, 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, err := world.Load(worldtest.WriteDir(t, worldtest.Bases), tt.opts)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}

			kinds := map[string]int{}
			for _, u := range w.Fleet.Units() {
				kinds[u.Kind]++
			}

			if kinds["ambulance"] != tt.ambulances || kinds["boat"] != tt.boats {
				t.Errorf("fleet %v, want %d ambulances and %d boats", kinds, tt.ambulances, tt.boats)
			}
		})
	}
}

func TestLoadRejectsANegativeFleet(t *testing.T) {
	dir := worldtest.WriteDir(t, worldtest.Bases)

	_, err := world.Load(dir, world.Options{Boats: -1})

	if !errors.Is(err, world.ErrInvalidFleet) {
		t.Errorf("Load with -1 boats = %v, want ErrInvalidFleet", err)
	}
}

func TestLoadExplainsMissingDataFiles(t *testing.T) {
	_, err := world.Load(t.TempDir(), world.Options{Seed: 1})

	if err == nil || !strings.Contains(err.Error(), "go run ./cmd/ingest") {
		t.Errorf("err = %v, want a hint to run cmd/ingest", err)
	}
}

func TestLoadNamesReplaysByFile(t *testing.T) {
	dir := worldtest.WriteDir(t, worldtest.Bases)
	fixture, err := os.ReadFile(filepath.Join("..", "flood", "testdata", "openmeteo_2020-08-27.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "replay"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "replay", "2020.json"), fixture, 0o600); err != nil {
		t.Fatal(err)
	}

	w, err := world.Load(dir, world.Options{Seed: 1})

	if err != nil || !slices.Equal(w.Driver.ReplayNames(), []string{"2020"}) {
		t.Fatalf("Load = %v, want replay 2020", err)
	}
}

func TestLoadRejectsBrokenHotspots(t *testing.T) {
	dir := worldtest.WriteDir(t, worldtest.Bases)
	if err := os.WriteFile(filepath.Join(dir, "hotspots.geojson"), []byte(`{"features":`), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := world.Load(dir, world.Options{Seed: 1})

	if err == nil || !strings.Contains(err.Error(), "hotspots.geojson") {
		t.Errorf("err = %v, want an error naming hotspots.geojson", err)
	}
}
