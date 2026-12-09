// Tests for corridor selection and construction on hand-made graphs, and on the Karachi graph when data/graph.bin
// exists (skipped with -short): corridor distances must never undercut road distances, and stay close to them.

package apsp_test

import (
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/apsp"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func line(t *testing.T, n int, class graph.RoadClass) *graph.Graph {
	t.Helper()
	vs := make([]graph.Vertex, n)
	var edges []graph.Edge
	for i := range n {
		vs[i] = graph.Vertex{Lat: 24.9, Lon: 67 + float64(i)*0.02}
		if i > 0 {
			edges = append(edges,
				graph.Edge{From: int32(i - 1), To: int32(i), BaseTimeS: 60, Class: class},
				graph.Edge{From: int32(i), To: int32(i - 1), BaseTimeS: 60, Class: class})
		}
	}
	g, err := graph.Build(vs, edges)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestCorridorVerticesKeepsRequiredAndOneJunctionPerCell(t *testing.T) {
	g, err := graph.Build(
		[]graph.Vertex{{Lat: 24.90, Lon: 67.00}, {Lat: 24.91, Lon: 67.00}, {Lat: 24.89, Lon: 67.00}, {Lat: 24.90, Lon: 67.01},
			{Lat: 24.90, Lon: 66.99}, {Lat: 24.905, Lon: 67.005}, {Lat: 25.10, Lon: 67.30}},
		[]graph.Edge{
			{From: 0, To: 1, Class: graph.Primary}, {From: 2, To: 0, Class: graph.Trunk}, {From: 0, To: 3, Class: graph.Primary},
			{From: 4, To: 0, Class: graph.Residential}, {From: 5, To: 1, Class: graph.Primary}, {From: 5, To: 2, Class: graph.Primary},
			{From: 5, To: 3, Class: graph.Primary},
		})
	if err != nil {
		t.Fatal(err)
	}

	got := apsp.CorridorVertices(g, []int32{6}, 1)

	if !slices.Equal(got, []int32{0, 6}) {
		t.Errorf("corridor vertices = %v, want junction 0 (first in its cell, ahead of junction 5) and required 6", got)
	}
}

func TestCorridorDistancesEqualRoadDistancesOnALine(t *testing.T) {
	g := line(t, 9, graph.Residential)
	vertices := []int32{0, 2, 5, 8}

	c, err := apsp.BuildCorridor(g, vertices, route.BaseTime(g), 2)
	if err != nil {
		t.Fatal(err)
	}
	m, err := apsp.FloydWarshall(c.Graph)

	if err != nil || m.At(0, 3) != 8*60 || m.At(3, 1) != 6*60 || c.Graph.NumEdges() != 10 {
		t.Errorf("err %v, dist(0->8) %v, dist(8->2) %v, %d edges; want 480 s, 360 s and 10 links (8 outgoing plus 5->0 and 2->8 from the reverse pass)",
			err, m.At(0, 3), m.At(3, 1), c.Graph.NumEdges())
	}
}

func TestCorridorReachesAnOutlyingVertex(t *testing.T) {
	g := line(t, 12, graph.Residential)
	vertices := []int32{0, 1, 2, 11}

	c, err := apsp.BuildCorridor(g, vertices, route.BaseTime(g), 2)
	if err != nil {
		t.Fatal(err)
	}
	m, err := apsp.FloydWarshall(c.Graph)

	if err != nil || m.At(0, 3) != 11*60 {
		t.Errorf("dist(0 -> 11) = %v (err %v), want 660 s: vertex 11 is nobody's near neighbour but must stay reachable", m.At(0, 3), err)
	}
}

func TestBuildCorridorRejectsDuplicateVertices(t *testing.T) {
	g := line(t, 3, graph.Primary)

	if _, err := apsp.BuildCorridor(g, []int32{0, 2, 0}, route.BaseTime(g), 2); err == nil {
		t.Error("BuildCorridor accepted a vertex listed twice")
	}
}

func TestKarachiCorridorTracksRoadDistances(t *testing.T) {
	if testing.Short() {
		t.Skip("needs data/graph.bin")
	}
	f, err := os.Open("../../data/graph.bin")
	if err != nil {
		t.Skip("data/graph.bin missing (run: go run ./cmd/ingest)")
	}
	defer f.Close()
	g, err := graph.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	vertices := apsp.CorridorVertices(g, nil, 0.01)
	start := time.Now()
	c, err := apsp.BuildCorridor(g, vertices, route.BaseTime(g), 16)
	if err != nil {
		t.Fatal(err)
	}
	built := time.Since(start)

	m, err := apsp.Johnson(c.Graph)

	if err != nil {
		t.Fatal(err)
	}
	solved := time.Since(start) - built
	stretch := sampleStretch(g, c, m, 200)
	t.Logf("V'=%d E'=%d built in %v, solved in %v; stretch median %.3f, p95 %.3f", len(vertices), c.Graph.NumEdges(),
		built, solved, stretch[len(stretch)/2], stretch[len(stretch)*95/100])
	if stretch[0] < 1-1e-6 || stretch[len(stretch)/2] > 1.05 {
		t.Errorf("stretch min %.4f median %.3f, want corridor never shorter than roads and median within 5%%", stretch[0], stretch[len(stretch)/2])
	}
}

func sampleStretch(g *graph.Graph, c *apsp.Corridor, m *apsp.Matrix, pairs int) []float64 {
	rng := rand.New(rand.NewPCG(5, 6))
	var stretch []float64
	for range pairs {
		i, j := int32(rng.IntN(len(c.Vertices))), int32(rng.IntN(len(c.Vertices)))
		road := route.Dijkstra(g, c.Vertices[i], c.Vertices[j], route.BaseTime(g)).Dist[c.Vertices[j]]
		if i != j && !math.IsInf(road, 1) && !math.IsInf(m.At(i, j), 1) {
			stretch = append(stretch, m.At(i, j)/road)
		}
	}
	slices.Sort(stretch)
	return stretch
}
