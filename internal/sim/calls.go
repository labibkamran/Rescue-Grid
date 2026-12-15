// CallGenerator invents emergency calls, because real call intake is out of scope (assumption A4: calls and fleet
// are synthetic, from a fixed seed, so every run is reproducible). Each simulated hour draws a Poisson number of
// calls with mean DryPerHour plus FloodPerHour scaled by how much of the city is under water (saturating at
// saturationEdges flooded directed edges, about the 2022 peak). Each call comes from a random flooded road when the city is
// flooded with probability floodedShare, carrying that road's water depth, and otherwise from a random intersection.
// People per call is 1 to 10, and about one call in five needs medical care. These rates are assumptions, not data.
// A mutex guards the stream because the API may reseed it (Engine.Start) while the scenario loop draws from it.

package sim

import (
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

const (
	saturationEdges = 8000
	floodedShare    = 0.8
	medicalShare    = 0.2
	maxCallPeople   = 10
)

type CallConfig struct {
	Seed         uint64
	DryPerHour   float64
	FloodPerHour float64
}

type CallGenerator struct {
	g *graph.Graph

	mu  sync.Mutex
	cfg CallConfig
	rng *rand.Rand
}

func NewCallGenerator(g *graph.Graph, cfg CallConfig) *CallGenerator {
	cg := &CallGenerator{g: g}
	cg.reset(cfg)
	return cg
}

func (cg *CallGenerator) reset(cfg CallConfig) {
	cg.mu.Lock()
	defer cg.mu.Unlock()
	cg.cfg, cg.rng = cfg, rand.New(rand.NewPCG(cfg.Seed, cfg.Seed^0x9e3779b97f4a7c15))
}

func (cg *CallGenerator) config() CallConfig {
	cg.mu.Lock()
	defer cg.mu.Unlock()
	return cg.cfg
}

func (cg *CallGenerator) Next(snap *flood.Snapshot, at time.Time) []triage.Call {
	cg.mu.Lock()
	defer cg.mu.Unlock()
	flooded := cg.floodedEdges(snap)
	wet := min(1, float64(len(flooded))/saturationEdges)
	count := cg.poisson(cg.cfg.DryPerHour + cg.cfg.FloodPerHour*wet)
	calls := make([]triage.Call, count)
	for i := range calls {
		calls[i] = cg.call(snap, flooded, at)
	}
	return calls
}

func (cg *CallGenerator) call(snap *flood.Snapshot, flooded [][2]int32, at time.Time) triage.Call {
	c := triage.Call{
		People: 1 + cg.rng.IntN(maxCallPeople), Medical: cg.rng.Float64() < medicalShare, CreatedAt: at,
	}
	if len(flooded) > 0 && cg.rng.Float64() < floodedShare {
		edge := flooded[cg.rng.IntN(len(flooded))]
		c.Vertex, c.DepthCM = edge[0], float64(snap.DepthCM[edge[1]])
	} else {
		c.Vertex = int32(cg.rng.IntN(cg.g.NumVertices()))
	}
	c.Lat, c.Lon = cg.g.Lat[c.Vertex], cg.g.Lon[c.Vertex]
	return c
}

func (cg *CallGenerator) floodedEdges(snap *flood.Snapshot) [][2]int32 {
	var flooded [][2]int32
	for u := range int32(cg.g.NumVertices()) {
		for e := cg.g.Offset[u]; e < cg.g.Offset[u+1]; e++ {
			if snap.DepthCM[e] > 0 {
				flooded = append(flooded, [2]int32{u, e})
			}
		}
	}
	return flooded
}

func (cg *CallGenerator) poisson(mean float64) int {
	limit, product, k := math.Exp(-mean), cg.rng.Float64(), 0
	for product > limit {
		product *= cg.rng.Float64()
		k++
	}
	return k
}
