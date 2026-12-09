// Tests for the rain-to-multiplier rules. The test graph has one edge next to an underpass hotspot (slow at 12 mm,
// closed at 30 mm, 150 m radius) and one edge 2 km away that only gets the general wet-road slowdown.

package flood_test

import (
	"math"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

var underpass = flood.Hotspot{
	Name: "test underpass", Kind: flood.Underpass, Point: geo.Point{Lat: 24.9000, Lon: 67.0005},
	SlowAtMM: 12, CloseAtMM: 30, RadiusM: 150,
}

func hotspotGraph(t *testing.T) (*graph.Graph, int32, int32) {
	t.Helper()
	vs := []graph.Vertex{{Lat: 24.9, Lon: 67.000}, {Lat: 24.9, Lon: 67.001}, {Lat: 24.9, Lon: 67.020}, {Lat: 24.9, Lon: 67.021}}
	g, err := graph.Build(vs, []graph.Edge{{From: 0, To: 1, BaseTimeS: 10}, {From: 2, To: 3, BaseTimeS: 10}})
	if err != nil {
		t.Fatal(err)
	}
	return g, g.Offset[0], g.Offset[2]
}

func TestSnapshotAppliesHotspotAndWetRules(t *testing.T) {
	g, nearEdge, farEdge := hotspotGraph(t)
	model := flood.NewModel(g, []geo.Point{{Lat: 24.9, Lon: 67.01}}, []flood.Hotspot{underpass})
	inf := math.Inf(1)
	tests := []struct {
		rainMM           float64
		near, far, depth float64
	}{
		{0, 1, 1, 0},
		{10, 1 + 0.5*10.0/30, 1 + 0.5*10.0/30, 0},
		{21, 5.5, 1.35, 30},
		{29.1, 1 + 9*17.1/18, 1 + 0.5*29.1/30, 60 * 17.1 / 18},
		{30, inf, 1.5, 60},
		{80, inf, 1.5, 60},
	}
	for _, tt := range tests {
		snap, err := model.Snapshot([]float64{tt.rainMM}, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		near, far, depth := float64(snap.Multiplier[nearEdge]), float64(snap.Multiplier[farEdge]), float64(snap.DepthCM[nearEdge])
		if !approxEqual(near, tt.near) || !approxEqual(far, tt.far) || !approxEqual(depth, tt.depth) {
			t.Errorf("rain %v mm: near %v far %v depth %v, want %v %v %v", tt.rainMM, near, far, depth, tt.near, tt.far, tt.depth)
		}
	}
}

func approxEqual(a, b float64) bool {
	return a == b || math.Abs(a-b) < 1e-5
}

func TestSnapshotReadsNearestGridPoint(t *testing.T) {
	g, nearEdge, farEdge := hotspotGraph(t)
	grid := []geo.Point{{Lat: 24.9, Lon: 66.99}, {Lat: 24.9, Lon: 67.03}}
	model := flood.NewModel(g, grid, []flood.Hotspot{underpass})

	snap, err := model.Snapshot([]float64{50, 0}, time.Time{})

	if err != nil || !snap.IsClosed(nearEdge) || snap.Multiplier[farEdge] != 1 {
		t.Errorf("near %v far %v (err %v), want near closed by the west point and far dry from the east point",
			snap.Multiplier[nearEdge], snap.Multiplier[farEdge], err)
	}
}

func TestSnapshotRejectsWrongRainLength(t *testing.T) {
	g, _, _ := hotspotGraph(t)
	model := flood.NewModel(g, []geo.Point{{Lat: 24.9, Lon: 67}}, nil)

	if _, err := model.Snapshot([]float64{1, 2}, time.Time{}); err == nil {
		t.Error("accepted two rain values for a one-point grid")
	}
}
