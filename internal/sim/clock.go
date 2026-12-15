// The scenario clock (project document, API: POST /api/sim/start and /api/sim/stop). Start sets the wall time per
// simulated hour and starts stepping; given call settings it also restarts the synthetic call stream from their seed,
// so a run is reproducible from that point (A4). Stop pauses after the step in progress, if any. Both wake Run, which
// waits on a fresh timer for the current interval each time round, so a new speed applies at once; the interval
// counts from the end of the previous step. A failed step (live rain offline) is logged and the loop goes on with the
// last snapshot, because a dispatcher still needs routes when the weather API is down. Run checks the context again
// after a tick because select picks at random when the tick and the cancellation are both ready.
//
// Limits: MinTick keeps a step (dispatch round, re-routing) inside its tick; MaxCallsPerHour keeps the Poisson draw,
// whose loop runs until a product falls below e^-mean, far from the float64 underflow near mean 745.

package sim

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"
)

const (
	MinTick         = 100 * time.Millisecond
	MaxTick         = time.Hour
	MaxCallsPerHour = 500
)

var ErrInvalidClock = errors.New("invalid clock settings")

type ClockSettings struct {
	Interval time.Duration
	Calls    *CallConfig
}

type ClockStatus struct {
	Running  bool
	Interval time.Duration
	Calls    CallConfig
	SimTime  time.Time
}

func (e *Engine) Start(s ClockSettings) error {
	if s.Interval < MinTick || s.Interval > MaxTick {
		return fmt.Errorf("%w: tick must be %v to %v, got %v", ErrInvalidClock, MinTick, MaxTick, s.Interval)
	}
	if s.Calls != nil {
		if err := validCalls(*s.Calls); err != nil {
			return err
		}
		e.cfg.Calls.reset(*s.Calls)
	}
	e.mu.Lock()
	e.running, e.interval = true, s.Interval
	e.mu.Unlock()
	e.wakeUp()
	return nil
}

func validCalls(c CallConfig) error {
	total := c.DryPerHour + c.FloodPerHour
	if c.DryPerHour < 0 || c.FloodPerHour < 0 || math.IsNaN(total) || total > MaxCallsPerHour {
		return fmt.Errorf("%w: call rates must be non-negative and sum to at most %d an hour", ErrInvalidClock, MaxCallsPerHour)
	}
	return nil
}

func (e *Engine) Stop() {
	e.mu.Lock()
	e.running = false
	e.mu.Unlock()
	e.wakeUp()
}

func (e *Engine) Clock() ClockStatus {
	calls := e.cfg.Calls.config()
	e.mu.Lock()
	defer e.mu.Unlock()
	return ClockStatus{Running: e.running, Interval: e.interval, Calls: calls, SimTime: e.simNow}
}

func (e *Engine) wakeUp() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) nextTick() <-chan time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return nil
	}
	return time.After(e.interval)
}

func (e *Engine) Run(ctx context.Context, onStep func(StepResult)) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-e.wake:
			continue
		case <-e.nextTick():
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
