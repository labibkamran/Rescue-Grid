// Tests for flood snapshots: weights, closures and race-free publication under concurrent readers.

package flood_test

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

func lineGraph(t *testing.T) *graph.Graph {
	t.Helper()
	g, err := graph.Build(make([]graph.Vertex, 3), []graph.Edge{
		{From: 0, To: 1, BaseTimeS: 10}, {From: 1, To: 2, BaseTimeS: 20}, {From: 0, To: 2, BaseTimeS: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestWeightAppliesMultiplierAndClosure(t *testing.T) {
	g := lineGraph(t)
	snap := flood.DrySnapshot(g.NumEdges(), time.Time{})
	edge01 := g.Offset[0]
	snap.Multiplier[edge01] = flood.Closed()

	dist := route.Dijkstra(g, 0, 2, snap.Weight(g)).Dist[2]

	if !snap.IsClosed(edge01) || dist != 100 {
		t.Errorf("with 0->1 closed: closed=%v dist=%v, want true and the 100 s direct edge", snap.IsClosed(edge01), dist)
	}
}

func TestDrySnapshotLeavesBaseTimes(t *testing.T) {
	g := lineGraph(t)
	w := flood.DrySnapshot(g.NumEdges(), time.Time{}).Weight(g)

	for e := range int32(g.NumEdges()) {
		if w(e) != float64(g.BaseTime[e]) {
			t.Errorf("dry weight of edge %d = %v, want %v", e, w(e), g.BaseTime[e])
		}
	}
}

func TestPublishNumbersVersionsAndReadersSeeWholeSnapshots(t *testing.T) {
	const edges, versions = 1000, 200
	store := flood.NewStore(flood.DrySnapshot(edges, time.Time{}))
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 2000 {
				snap := store.Load()
				want := snap.Multiplier[0]
				for _, m := range snap.Multiplier {
					if m != want {
						t.Errorf("version %d mixes multipliers %v and %v", snap.Version, want, m)
						return
					}
				}
			}
		}()
	}

	for v := range versions {
		next := flood.DrySnapshot(edges, time.Time{})
		for i := range next.Multiplier {
			next.Multiplier[i] = float32(1 + v%9)
		}
		store.Publish(next)
	}
	wg.Wait()

	if got := store.Load().Version; got != versions {
		t.Errorf("final version = %d, want %d", got, versions)
	}
}

func TestClosedIsPositiveInfinity(t *testing.T) {
	if !math.IsInf(float64(flood.Closed()), 1) {
		t.Errorf("Closed() = %v, want +Inf", flood.Closed())
	}
}
