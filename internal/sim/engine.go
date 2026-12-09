// Engine is the scenario loop (project document, section 5 and Phase 3): every tick it advances the flood driver by
// one simulated hour, finds the tracked routes the new snapshot affects and recomputes them on the reroute pool, and
// reports what changed. Run calls Step on a fixed interval; a failed step (live rain offline) is logged and the loop
// goes on with the last snapshot, because a dispatcher still needs routes when the weather API is down. Run checks
// the context again after a tick because select picks at random when the tick and the cancellation are both ready.
//
// The scenario keeps its own clock, one simulated hour per step to match the hourly rain, starting at the wall time the
// engine was made. Each step new synthetic calls join the triage queue stamped with that clock, and every waiting
// call is aged to it, so a call left waiting for three steps has waited three hours.
//
// Tracked routes are copied out under the lock and recomputed without it, so Track and Untrack never wait for a
// recomputation; a route untracked meanwhile is dropped when the results merge back. Routes are kept in ID order.

package sim

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/reroute"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

const simStep = time.Hour

type EngineConfig struct {
	Driver  *FloodDriver
	Store   *flood.Store
	Planner *reroute.Planner
	Calls   *CallGenerator
	Triage  *triage.Queue
	Clock   func() time.Time
}

type StepResult struct {
	Flood    FloodStatus
	SimTime  time.Time
	NewCalls []triage.Call
	Rerouted []reroute.Route
}

type Engine struct {
	cfg EngineConfig

	mu     sync.Mutex
	routes []reroute.Route
	nextID int
	simNow time.Time
}

func NewEngine(cfg EngineConfig) *Engine {
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	return &Engine{cfg: cfg, simNow: cfg.Clock()}
}

func (e *Engine) SimTime() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.simNow
}

func (e *Engine) Track(source, target int32, vehicle flood.Vehicle) reroute.Route {
	r := reroute.Route{Source: source, Target: target, Vehicle: vehicle}
	r = e.cfg.Planner.Plan(r, e.cfg.Store.Load(), e.cfg.Clock())
	e.mu.Lock()
	defer e.mu.Unlock()
	e.nextID++
	r.ID = e.nextID
	e.routes = append(e.routes, r)
	return r
}

func (e *Engine) Untrack(id int) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := len(e.routes)
	e.routes = slices.DeleteFunc(e.routes, func(r reroute.Route) bool { return r.ID == id })
	return len(e.routes) < n
}

func (e *Engine) Routes() []reroute.Route {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Clone(e.routes)
}

func (e *Engine) Step(ctx context.Context) (StepResult, error) {
	now := e.cfg.Clock()
	prev := e.cfg.Store.Load()
	next, err := e.cfg.Driver.Step(ctx, now)
	if err != nil {
		return StepResult{}, err
	}
	simNow := e.advanceClock()
	calls, err := e.admitCalls(next, simNow)
	if err != nil {
		return StepResult{}, err
	}
	routes := e.Routes()
	var stale []reroute.Route
	for _, i := range e.cfg.Planner.Affected(routes, prev, next, now) {
		stale = append(stale, routes[i])
	}
	fresh, err := e.cfg.Planner.Recompute(ctx, stale, next, now)
	if err != nil {
		return StepResult{}, err
	}
	return StepResult{Flood: e.cfg.Driver.Status(), SimTime: simNow, NewCalls: calls, Rerouted: e.merge(fresh)}, nil
}

func (e *Engine) advanceClock() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.simNow = e.simNow.Add(simStep)
	return e.simNow
}

func (e *Engine) admitCalls(snap *flood.Snapshot, simNow time.Time) ([]triage.Call, error) {
	generated := e.cfg.Calls.Next(snap, simNow)
	admitted := make([]triage.Call, 0, len(generated))
	for _, c := range generated {
		added, err := e.cfg.Triage.Add(c, simNow)
		if err != nil {
			return nil, err
		}
		admitted = append(admitted, added)
	}
	return admitted, e.cfg.Triage.Age(simNow)
}

func (e *Engine) merge(fresh []reroute.Route) []reroute.Route {
	e.mu.Lock()
	defer e.mu.Unlock()
	kept := fresh[:0]
	for _, r := range fresh {
		i := slices.IndexFunc(e.routes, func(t reroute.Route) bool { return t.ID == r.ID })
		if i >= 0 {
			e.routes[i] = r
			kept = append(kept, r)
		}
	}
	return kept
}

func (e *Engine) Run(ctx context.Context, interval time.Duration, onStep func(StepResult)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if ctx.Err() != nil {
			return
		}
		result, err := e.Step(ctx)
		if err != nil {
			if ctx.Err() == nil {
				slog.Warn("scenario step failed; keeping the last flood state", "err", err)
			}
			continue
		}
		onStep(result)
	}
}
