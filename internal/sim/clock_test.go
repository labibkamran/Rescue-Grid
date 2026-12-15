// Tests for starting, pausing and reseeding the scenario clock on the engine fixture. The pause test waits three
// ticks to see that none fires, because a pause cannot be observed any other way.

package sim_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

func TestRunStepsWhileStartedUntilCancelled(t *testing.T) {
	e, store := newEngine(t)
	if err := e.Start(sim.ClockSettings{Interval: sim.MinTick}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	steps := 0

	e.Run(ctx, func(sim.StepResult) {
		steps++
		if steps == 3 {
			cancel()
		}
	})

	if steps != 3 || store.Load().Version != 3 {
		t.Errorf("Run made %d steps to version %d, want 3 steps then stop", steps, store.Load().Version)
	}
}

func TestStopPausesTheClockUntilStartedAgain(t *testing.T) {
	e, _ := newEngine(t)
	if err := e.Start(sim.ClockSettings{Interval: sim.MinTick}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stepped := make(chan struct{}, 10)
	var steps atomic.Int32
	go e.Run(ctx, func(sim.StepResult) {
		if steps.Add(1) == 1 {
			e.Stop()
		}
		stepped <- struct{}{}
	})
	<-stepped

	select {
	case <-stepped:
		t.Fatal("stepped while stopped")
	case <-time.After(3 * sim.MinTick):
	}
	if err := e.Start(sim.ClockSettings{Interval: sim.MinTick}); err != nil {
		t.Fatal(err)
	}
	<-stepped

	if got := steps.Load(); got != 2 {
		t.Errorf("steps = %d, want 2", got)
	}
}

func TestStartRejectsSettingsOutOfRange(t *testing.T) {
	tests := []struct {
		name     string
		settings sim.ClockSettings
	}{
		{"tick too short", sim.ClockSettings{Interval: time.Millisecond}},
		{"tick too long", sim.ClockSettings{Interval: 2 * time.Hour}},
		{"negative call rate", sim.ClockSettings{Interval: time.Second, Calls: &sim.CallConfig{FloodPerHour: -1}}},
		{"call rate too high", sim.ClockSettings{Interval: time.Second, Calls: &sim.CallConfig{DryPerHour: 300, FloodPerHour: 300}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, _ := newEngine(t)

			err := e.Start(tt.settings)

			if !errors.Is(err, sim.ErrInvalidClock) || e.Clock().Running {
				t.Errorf("Start = %v, running %v; want ErrInvalidClock and the clock still stopped", err, e.Clock().Running)
			}
		})
	}
}

func TestClockReportsTheSettingsInForce(t *testing.T) {
	e, _ := newEngine(t)
	calls := sim.CallConfig{Seed: 9, DryPerHour: 2, FloodPerHour: 40}

	if err := e.Start(sim.ClockSettings{Interval: 2 * time.Second, Calls: &calls}); err != nil {
		t.Fatal(err)
	}
	e.Stop()

	if got := e.Clock(); got.Running || got.Interval != 2*time.Second || got.Calls != calls || !got.SimTime.Equal(t0) {
		t.Errorf("clock = %+v, want stopped at 2s per hour with calls %+v at %v", got, calls, t0)
	}
}

func TestStartWithCallsRestartsTheCallStreamFromTheSeed(t *testing.T) {
	e, _, _ := newEngineWithTriage(t, 0)
	calls := sim.CallConfig{Seed: 7, DryPerHour: 20}
	if err := e.Start(sim.ClockSettings{Interval: time.Second, Calls: &calls}); err != nil {
		t.Fatal(err)
	}
	first := step(t, e).NewCalls
	if err := e.Start(sim.ClockSettings{Interval: time.Second, Calls: &calls}); err != nil {
		t.Fatal(err)
	}

	again := step(t, e).NewCalls

	if len(first) == 0 || len(again) != len(first) || again[0].Vertex != first[0].Vertex || again[0].People != first[0].People {
		t.Errorf("calls after reseeding = %+v, want the same draw as %+v", again, first)
	}
}
