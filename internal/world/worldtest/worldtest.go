// Package worldtest writes a small data directory that world.Load accepts: a two-way road between two vertices
// (24.86,67.01 and 24.90,67.05) with the given facilities, no depots, no hotspots and default triage weights. Bases puts a
// hospital and a camp on that road, enough for the fleet to station its ambulances and boats.
package worldtest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

var Bases = []facility.Facility{
	{ID: 0, Kind: facility.Hospital, Name: "hospital", Lat: 24.90, Lon: 67.05, Capacity: 50},
	{ID: 1, Kind: facility.Camp, Name: "camp", Lat: 24.86, Lon: 67.01, Capacity: 300},
}

func WriteDir(t *testing.T, fs []facility.Facility) string {
	t.Helper()
	dir := t.TempDir()
	g, err := graph.Build([]graph.Vertex{{Lat: 24.86, Lon: 67.01}, {Lat: 24.90, Lon: 67.05}},
		[]graph.Edge{{From: 0, To: 1, LengthM: 6000, BaseTimeS: 400}, {From: 1, To: 0, LengthM: 6000, BaseTimeS: 400}})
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
	if err := os.WriteFile(filepath.Join(dir, "depots.json"), []byte("[]"), 0o600); err != nil {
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
