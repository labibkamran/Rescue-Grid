// Tests for the flood driver's modes. The graph is one edge beside an underpass hotspot (slow at 8 mm, closed at
// 20 mm in three hours) under a single rain grid point.

package sim_test

import (
	"context"
	"errors"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

var (
	t0   = time.Date(2022, 7, 24, 12, 0, 0, 0, time.UTC)
	grid = []geo.Point{{Lat: 24.9, Lon: 67.0}}
)

func series(mm ...float64) *flood.RainSeries {
	s := &flood.RainSeries{Points: grid, MM: [][]float64{mm}}
	for h := range mm {
		s.Times = append(s.Times, t0.Add(time.Duration(h)*time.Hour))
	}
	return s
}

func newDriver(t *testing.T, live sim.FetchRain) (*sim.FloodDriver, *flood.Store) {
	t.Helper()
	g, err := graph.Build([]graph.Vertex{{Lat: 24.9, Lon: 67.0}, {Lat: 24.9, Lon: 67.001}},
		[]graph.Edge{{From: 0, To: 1, LengthM: 100, BaseTimeS: 10}})
	if err != nil {
		t.Fatal(err)
	}
	hotspot := flood.Hotspot{Kind: flood.Underpass, Point: geo.Point{Lat: 24.9, Lon: 67.0005}, SlowAtMM: 8, CloseAtMM: 20, RadiusM: 150}
	store := flood.NewStore(flood.DrySnapshot(1, t0))
	d := sim.NewFloodDriver(sim.FloodConfig{
		Model: flood.NewModel(g, grid, []flood.Hotspot{hotspot}), Store: store, Grid: grid,
		Replays: map[string]*flood.RainSeries{"2022": series(0, 5, 10, 15, 0)}, FetchLive: live,
	})
	return d, store
}

func steps(t *testing.T, d *sim.FloodDriver, n int) []float32 {
	t.Helper()
	var multipliers []float32
	for range n {
		snap, err := d.Step(context.Background(), t0)
		if err != nil {
			t.Fatal(err)
		}
		multipliers = append(multipliers, snap.Multiplier[0])
	}
	return multipliers
}

func TestReplayStepsThroughHoursAndHoldsTheLast(t *testing.T) {
	d, store := newDriver(t, nil)
	if err := d.SetReplay("2022"); err != nil {
		t.Fatal(err)
	}

	got := steps(t, d, 7)

	inf := flood.Closed()
	want := []float32{1, 1 + 0.5*5.0/30, 1 + 9*7.0/12, inf, inf, inf, inf}
	if !approxEqual(got, want) {
		t.Errorf("multipliers by hour = %v, want %v (dry, wet, slow, then closed held at the last hour)", got, want)
	}
	if s := d.Status(); s.Mode != sim.Replay || s.Hour != 4 || s.Hours != 5 || store.Load().Version != 7 {
		t.Errorf("status = %+v version %d, want replay at hour 4 of 5 after 7 publications", s, store.Load().Version)
	}
}

func approxEqual(got, want []float32) bool {
	return slices.EqualFunc(got, want, func(a, b float32) bool { return a == b || math.Abs(float64(a-b)) < 1e-4 })
}

func TestDryModePublishesOpenRoads(t *testing.T) {
	d, _ := newDriver(t, nil)
	if err := d.SetReplay("2022"); err != nil {
		t.Fatal(err)
	}
	steps(t, d, 4)

	d.SetDry()

	if got := steps(t, d, 1); got[0] != 1 {
		t.Errorf("dry multiplier = %v, want 1", got[0])
	}
}

func TestLiveModeUsesFetchedRain(t *testing.T) {
	d, _ := newDriver(t, func(context.Context) (*flood.RainSeries, error) { return series(9, 9, 9), nil })
	d.SetLive()

	if got := steps(t, d, 1); got[0] != flood.Closed() {
		t.Errorf("27 mm in three hours gave multiplier %v, want closed", got[0])
	}
}

func TestLiveModeReportsFetchFailure(t *testing.T) {
	offline := errors.New("offline")
	d, store := newDriver(t, func(context.Context) (*flood.RainSeries, error) { return nil, offline })
	d.SetLive()

	_, err := d.Step(context.Background(), t0)

	if !errors.Is(err, offline) || store.Load().Version != 0 {
		t.Errorf("err = %v, version %d; want the fetch error and nothing published", err, store.Load().Version)
	}
}

func TestStormAndUnknownReplay(t *testing.T) {
	d, _ := newDriver(t, nil)

	if err := d.SetReplay("1999"); err == nil {
		t.Error("SetReplay accepted an unknown replay")
	}
	if err := d.SetStorm(-5, t0); err == nil {
		t.Error("SetStorm accepted a negative peak")
	}
	if err := d.SetStorm(40, t0); err != nil || d.Status().Mode != sim.Storm || d.Status().Hours != 18 {
		t.Errorf("SetStorm(40) = %v, status %+v; want an 18-hour storm", err, d.Status())
	}
}

func TestModeChangesRaceSafelyWithSteps(t *testing.T) {
	d, _ := newDriver(t, nil)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 200 {
			if err := d.SetReplay("2022"); err != nil {
				t.Error(err)
				return
			}
			d.SetDry()
		}
	}()
	steps(t, d, 200)
	wg.Wait()
}
