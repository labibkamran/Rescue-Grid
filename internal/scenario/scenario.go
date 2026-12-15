// Package scenario runs a whole flood scenario on a loaded world and reports how the rescue went (project document,
// section 9: calls served, average and worst response time, re-routes, LP against greedy). Run sets the flood mode,
// tracks Options.Routes evacuation routes from seeded random vertices to seeded random hospitals, and steps the
// engine once per hour of rain, rebuilding the corridor matrix after each step as the server's keeper does.
//
// A call's response time is the hours it waited in the triage queue plus the routed travel time of the unit sent to
// it, measured on the flood snapshot of the round that sent it. Calls still waiting at the end are counted but have
// no response time. Re-routes count tracked routes recomputed because the flood changed under them; the world must be
// loaded with a frozen clock (world.Options.Clock) so the planner's timed refresh never adds to that count. The
// objective sums are taken over all rounds: Objective is what the run's method scored, GreedyObjective what greedy
// would have scored on the same round, so their gap compares the two methods on identical inputs.

package scenario

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/world"
)

type Spec struct {
	Name string
	Set  func(d *sim.FloodDriver, start time.Time) error
}

type Options struct {
	Spec   Spec
	Method sim.Method
	Routes int
	Seed   uint64
}

type Report struct {
	Scenario        string
	Method          sim.Method
	Hours           int
	Calls           int
	Served          int
	Waiting         int
	AvgResponse     time.Duration
	WorstResponse   time.Duration
	Reroutes        int
	Objective       float64
	GreedyObjective float64
}

func (r Report) GapPct() float64 {
	if r.GreedyObjective == 0 {
		return 0
	}
	return (r.Objective/r.GreedyObjective - 1) * 100
}

func Storm(name string, peakMMPerHour float64) Spec {
	return Spec{Name: name, Set: func(d *sim.FloodDriver, start time.Time) error {
		return d.SetStorm(peakMMPerHour, start)
	}}
}

func Replay(name string) Spec {
	return Spec{Name: "replay-" + name, Set: func(d *sim.FloodDriver, _ time.Time) error { return d.SetReplay(name) }}
}

func Run(ctx context.Context, w *world.World, opts Options) (Report, error) {
	if err := opts.Spec.Set(w.Driver, w.Engine.SimTime()); err != nil {
		return Report{}, fmt.Errorf("scenario %s: %w", opts.Spec.Name, err)
	}
	if _, err := w.Corridor.Refresh(w.Flood.Load()); err != nil {
		return Report{}, err
	}
	if _, err := w.Engine.Dispatch(ctx, opts.Method); err != nil {
		return Report{}, err
	}
	trackRoutes(w, opts)
	tally := newTally(opts)
	for range w.Driver.Status().Hours {
		res, err := w.Engine.Step(ctx)
		if err != nil {
			return Report{}, err
		}
		tally.add(res, w.Fleet.Units())
		if _, err := w.Corridor.Refresh(w.Flood.Load()); err != nil {
			return Report{}, err
		}
	}
	return tally.report(w.Triage.Len()), nil
}

func trackRoutes(w *world.World, opts Options) {
	var hospitals []int32
	for _, f := range w.Facilities {
		if f.Kind == facility.Hospital {
			hospitals = append(hospitals, f.Vertex)
		}
	}
	if len(hospitals) == 0 {
		return
	}
	rng := rand.New(rand.NewPCG(opts.Seed, opts.Seed^0x9e3779b97f4a7c15))
	for range opts.Routes {
		source := int32(rng.IntN(w.Graph.NumVertices()))
		w.Engine.Track(source, hospitals[rng.IntN(len(hospitals))], flood.Car)
	}
}

type tally struct {
	rep     Report
	created map[int]time.Time
	total   time.Duration
}

func newTally(opts Options) *tally {
	return &tally{rep: Report{Scenario: opts.Spec.Name, Method: opts.Method}, created: map[int]time.Time{}}
}

func (t *tally) add(res sim.StepResult, units []sim.UnitView) {
	t.rep.Hours++
	t.rep.Reroutes += len(res.Rerouted)
	for _, c := range res.NewCalls {
		t.created[c.ID] = c.CreatedAt
		t.rep.Calls++
	}
	if res.Round == nil {
		return
	}
	t.rep.Objective += res.Round.Objective
	t.rep.GreedyObjective += res.Round.GreedyObjective
	for _, a := range res.Round.Assignments {
		leg := units[a.UnitID-1].Leg
		response := res.SimTime.Sub(t.created[a.CallID]) + time.Duration(leg.CostSec*float64(time.Second))
		t.total += response
		t.rep.WorstResponse = max(t.rep.WorstResponse, response)
		t.rep.Served++
	}
}

func (t *tally) report(waiting int) Report {
	t.rep.Waiting = waiting
	if t.rep.Served > 0 {
		t.rep.AvgResponse = t.total / time.Duration(t.rep.Served)
	}
	return t.rep
}
