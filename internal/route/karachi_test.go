// Objective O3 on the real Karachi graph: Dijkstra and A* agree on 1,000 random pairs, A* expands fewer vertices,
// and a query answers in under 200 ms; ALT agrees with Dijkstra on 300 pairs and settles fewer vertices than A*. Skipped with -short because it parses the full extract; it loads the PBF
// rather than data/graph.bin so the test does not depend on cmd/ingest having run. Under -race the detector slows
// searches about tenfold, so the test checks 50 pairs and skips the timing objective.

package route_test

import (
	"context"
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/osmload"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const karachiPBF = "../../karachi-map/planet_66.757,24.774_67.443,25.126.osm.pbf"

func TestDijkstraAndAStarAgreeOnKarachi(t *testing.T) {
	if testing.Short() {
		t.Skip("parses the full Karachi extract")
	}
	res, err := osmload.LoadFile(context.Background(), karachiPBF)
	if err != nil {
		t.Fatal(err)
	}
	g, _ := res.Graph.LargestComponent()
	w, astar := route.BaseTime(g), route.NewAStar(g)
	rng := rand.New(rand.NewPCG(2026, 12))
	var settledD, settledA int
	var slowest time.Duration
	pairs := 1000
	if raceEnabled {
		pairs = 50
	}

	for range pairs {
		s, d := int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))
		dj := route.Dijkstra(g, s, d, w)
		start := time.Now()
		as := astar.Search(s, d, w)
		slowest = max(slowest, time.Since(start))

		if math.Abs(dj.Dist[d]-as.Dist[d]) > 1e-6*max(1, dj.Dist[d]) {
			t.Fatalf("%d->%d: A* %v s, Dijkstra %v s", s, d, as.Dist[d], dj.Dist[d])
		}
		settledD, settledA = settledD+dj.Settled, settledA+as.Settled
	}

	t.Logf("%d pairs: Dijkstra settled %d, A* %d (%.1f%%), slowest A* query %v",
		pairs, settledD, settledA, 100*float64(settledA)/float64(settledD), slowest)
	if settledA >= settledD {
		t.Errorf("A* settled %d vertices, not fewer than Dijkstra's %d", settledA, settledD)
	}
	if slowest > 200*time.Millisecond && !raceEnabled {
		t.Errorf("slowest A* query took %v, objective O3 targets under 200 ms", slowest)
	}
}

func TestALTAgreesWithDijkstraAndBeatsAStarOnKarachi(t *testing.T) {
	if testing.Short() {
		t.Skip("parses the full Karachi extract")
	}
	res, err := osmload.LoadFile(context.Background(), karachiPBF)
	if err != nil {
		t.Fatal(err)
	}
	g, _ := res.Graph.LargestComponent()
	w, astar := route.BaseTime(g), route.NewAStar(g)
	start := time.Now()
	alt := route.NewLandmarks(g, route.DefaultLandmarks, route.BaseTime)
	built := time.Since(start)
	rng := rand.New(rand.NewPCG(2026, 16))
	var settledD, settledA, settledALT int
	pairs := 300
	if raceEnabled {
		pairs = 30
	}

	for range pairs {
		s, d := int32(rng.IntN(g.NumVertices())), int32(rng.IntN(g.NumVertices()))
		dj, as, lm := route.Dijkstra(g, s, d, w), astar.Search(s, d, w), alt.Search(s, d, w)

		if math.Abs(dj.Dist[d]-lm.Dist[d]) > 1e-6*max(1, dj.Dist[d]) {
			t.Fatalf("%d->%d: ALT %v s, Dijkstra %v s", s, d, lm.Dist[d], dj.Dist[d])
		}
		settledD, settledA, settledALT = settledD+dj.Settled, settledA+as.Settled, settledALT+lm.Settled
	}

	t.Logf("%d landmarks built in %v; %d pairs settled: Dijkstra %d, A* %d (%.1f%%), ALT %d (%.1f%%)",
		route.DefaultLandmarks, built, pairs, settledD, settledA, 100*float64(settledA)/float64(settledD),
		settledALT, 100*float64(settledALT)/float64(settledD))
	if settledALT >= settledA {
		t.Errorf("ALT settled %d vertices, not fewer than A*'s %d", settledALT, settledA)
	}
}
