// Package reroute keeps active routes valid as the flood changes (project document, section 5). A flood update does
// not trigger a full recomputation: Affected picks the routes that use an edge whose multiplier rose, plus routes
// older than the refresh interval (a road that reopened may now give a shorter path). Recompute runs one A* job per
// affected route on a bounded pool of goroutines; each search owns its distance and heap arrays while the graph and
// the flood snapshot are shared read-only. The pool stops early when its context is cancelled. Fully dynamic
// shortest-path algorithms are out of scope; this is the practical design the document chooses.
package reroute

import (
	"context"
	"sync"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

type Route struct {
	ID             int
	Source, Target int32
	Vehicle        flood.Vehicle
	Vertices       []int32
	Edges          []int32
	CostSec        float64
	FloodVersion   uint64
	ComputedAt     time.Time
	Reachable      bool
}

type Options struct {
	Workers int
	Refresh time.Duration
}

type Planner struct {
	g     *graph.Graph
	astar *route.AStar
	opts  Options
}

func NewPlanner(g *graph.Graph, opts Options) *Planner {
	opts.Workers = max(opts.Workers, 1)
	return &Planner{g: g, astar: route.NewAStar(g), opts: opts}
}

func (p *Planner) Affected(routes []Route, prev, next *flood.Snapshot, now time.Time) []int {
	var affected []int
	for i, r := range routes {
		if now.Sub(r.ComputedAt) >= p.opts.Refresh || usesWorsenedEdge(r, prev, next) {
			affected = append(affected, i)
		}
	}
	return affected
}

func usesWorsenedEdge(r Route, prev, next *flood.Snapshot) bool {
	for _, e := range r.Edges {
		if next.Multiplier[e] > prev.Multiplier[e] {
			return true
		}
	}
	return false
}

func (p *Planner) Plan(r Route, snap *flood.Snapshot, now time.Time) Route {
	tree := p.astar.Search(r.Source, r.Target, snap.VehicleWeight(p.g, r.Vehicle))
	vertices, edges, ok := tree.PathTo(r.Target)
	r.Vertices, r.Edges, r.Reachable = vertices, edges, ok
	r.CostSec, r.FloodVersion, r.ComputedAt = tree.Dist[r.Target], snap.Version, now
	return r
}

func (p *Planner) Recompute(ctx context.Context, routes []Route, snap *flood.Snapshot, now time.Time) ([]Route, error) {
	out := make([]Route, len(routes))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range p.opts.Workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				out[i] = p.Plan(routes[i], snap, now)
			}
		}()
	}
	err := feed(ctx, jobs, len(routes))
	wg.Wait()
	if err != nil {
		return nil, err
	}
	return out, nil
}

func feed(ctx context.Context, jobs chan<- int, n int) error {
	defer close(jobs)
	for i := range n {
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case jobs <- i:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
