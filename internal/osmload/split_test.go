// Tests for splitting roads into graph edges at intersections.

package osmload_test

import (
	"math"
	"testing"

	"github.com/paulmach/osm"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

var plusShape = map[osm.NodeID]geo.Point{
	1: {Lat: 24.90, Lon: 67.00},
	2: {Lat: 24.90, Lon: 67.01},
	3: {Lat: 24.90, Lon: 67.02},
	4: {Lat: 24.91, Lon: 67.01},
	5: {Lat: 24.89, Lon: 67.01},
}

func road(dir osmload.Direction, nodes ...osm.NodeID) osmload.Road {
	return osmload.Road{Nodes: nodes, Class: graph.Primary, SpeedKmh: 36, Direction: dir}
}

func mustBuild(t *testing.T, roads []osmload.Road, coords map[osm.NodeID]geo.Point) osmload.BuildResult {
	t.Helper()
	res, err := osmload.BuildGraph(roads, coords)
	if err != nil {
		t.Fatalf("BuildGraph: %v", err)
	}
	return res
}

func TestBuildGraphSplitsAtSharedNodes(t *testing.T) {
	roads := []osmload.Road{
		road(osmload.BothWays, 1, 2, 3),
		road(osmload.BothWays, 4, 2, 5),
	}

	g := mustBuild(t, roads, plusShape).Graph

	if g.NumVertices() != 5 || g.NumEdges() != 8 {
		t.Errorf("plus shape has V=%d E=%d, want V=5 E=8 (4 arms, both directions)", g.NumVertices(), g.NumEdges())
	}
}

func TestBuildGraphMergesShapeNodesIntoOneEdge(t *testing.T) {
	roads := []osmload.Road{road(osmload.Forward, 1, 2, 3)}

	g := mustBuild(t, roads, plusShape).Graph

	if g.NumVertices() != 2 || g.NumEdges() != 1 {
		t.Fatalf("got V=%d E=%d, want V=2 E=1 (node 2 is only a shape point)", g.NumVertices(), g.NumEdges())
	}
	wantM := geo.HaversineM(plusShape[1], plusShape[2]) + geo.HaversineM(plusShape[2], plusShape[3])
	if math.Abs(float64(g.LengthM[0])-wantM) > 0.01 {
		t.Errorf("length = %v m, want %v m", g.LengthM[0], wantM)
	}
	if wantS := wantM / 10; math.Abs(float64(g.BaseTime[0])-wantS) > 0.01 {
		t.Errorf("base time at 36 km/h = %v s, want %v s", g.BaseTime[0], wantS)
	}
}

func TestBuildGraphRespectsDirection(t *testing.T) {
	tests := []struct {
		name     string
		dir      osmload.Direction
		from, to int64
	}{
		{"forward follows node order", osmload.Forward, 1, 3},
		{"backward reverses node order", osmload.Backward, 3, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := mustBuild(t, []osmload.Road{road(tt.dir, 1, 2, 3)}, plusShape).Graph

			from, to := onlyEdgeOSMIDs(t, g)

			if from != tt.from || to != tt.to {
				t.Errorf("edge runs %d->%d, want %d->%d", from, to, tt.from, tt.to)
			}
		})
	}
}

func onlyEdgeOSMIDs(t *testing.T, g *graph.Graph) (int64, int64) {
	t.Helper()
	if g.NumEdges() != 1 {
		t.Fatalf("got %d edges, want exactly 1", g.NumEdges())
	}
	for v := range int32(g.NumVertices()) {
		if g.Offset[v+1] > g.Offset[v] {
			return g.OSMID[v], g.OSMID[g.Target[g.Offset[v]]]
		}
	}
	return 0, 0
}

func TestBuildGraphDropsSelfLoops(t *testing.T) {
	roads := []osmload.Road{road(osmload.BothWays, 1, 2, 4, 1)}

	g := mustBuild(t, roads, plusShape).Graph

	if g.NumEdges() != 0 {
		t.Errorf("closed loop with one vertex produced %d edges, want 0", g.NumEdges())
	}
}

func TestBuildGraphSkipsRoadsWithMissingNodes(t *testing.T) {
	roads := []osmload.Road{
		road(osmload.BothWays, 1, 2, 3),
		road(osmload.BothWays, 3, 99),
	}

	res := mustBuild(t, roads, plusShape)

	if res.SkippedRoads != 1 || res.Graph.NumEdges() != 2 {
		t.Errorf("skipped=%d E=%d, want skipped=1 E=2", res.SkippedRoads, res.Graph.NumEdges())
	}
}

func TestBuildGraphIsDeterministic(t *testing.T) {
	roads := []osmload.Road{road(osmload.BothWays, 1, 2, 3), road(osmload.BothWays, 4, 2, 5)}

	a := mustBuild(t, roads, plusShape).Graph
	b := mustBuild(t, roads, plusShape).Graph

	for v := range a.OSMID {
		if a.OSMID[v] != b.OSMID[v] {
			t.Fatalf("vertex %d differs between runs: %d vs %d", v, a.OSMID[v], b.OSMID[v])
		}
	}
}
