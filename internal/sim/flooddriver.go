// Package sim runs the scenario: the flood driver, and later synthetic calls and unit movement on a shared clock.
//
// FloodDriver feeds rain into the flood model one simulated hour per Step, in one of four modes: dry (no rain),
// storm (flood.Storm at a chosen peak), replay (a cached 2020 or 2022 archive) and live (the last hours from
// Open-Meteo, fetched on every step through the injected FetchRain, so tests stay offline). Each step turns the
// three-hour rain into a snapshot and publishes it to the store. A storm or replay that runs out of hours holds its
// last hour. A mutex serialises mode changes and steps because the API changes the mode while the scenario loop
// steps; the live fetch runs outside the lock so a slow network never blocks a mode change.
package sim

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

type Mode string

const (
	Dry    Mode = "dry"
	Storm  Mode = "storm"
	Replay Mode = "replay"
	Live   Mode = "live"
)

const (
	rainWindowHours = 3
	stormHours      = 18
)

type FetchRain func(ctx context.Context) (*flood.RainSeries, error)

type FloodConfig struct {
	Model     *flood.Model
	Store     *flood.Store
	Grid      []geo.Point
	Replays   map[string]*flood.RainSeries
	FetchLive FetchRain
}

type FloodDriver struct {
	cfg FloodConfig

	mu     sync.Mutex
	mode   Mode
	label  string
	series *flood.RainSeries
	hour   int
}

type FloodStatus struct {
	Mode    Mode      `json:"mode"`
	Label   string    `json:"label"`
	Hour    int       `json:"hour"`
	Hours   int       `json:"hours"`
	RainAt  time.Time `json:"rainAt,omitzero"`
	Version uint64    `json:"version"`
}

func NewFloodDriver(cfg FloodConfig) *FloodDriver {
	return &FloodDriver{cfg: cfg, mode: Dry}
}

func (d *FloodDriver) ReplayNames() []string {
	names := make([]string, 0, len(d.cfg.Replays))
	for name := range d.cfg.Replays {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (d *FloodDriver) SetDry() { d.set(Dry, "", nil) }

func (d *FloodDriver) SetLive() { d.set(Live, "Open-Meteo", nil) }

func (d *FloodDriver) SetStorm(peakMMPerHour float64, start time.Time) error {
	series, err := flood.Storm(d.cfg.Grid, start, peakMMPerHour, stormHours)
	if err != nil {
		return err
	}
	d.set(Storm, fmt.Sprintf("%.0f mm/h peak", peakMMPerHour), series)
	return nil
}

func (d *FloodDriver) SetReplay(name string) error {
	series, ok := d.cfg.Replays[name]
	if !ok {
		return fmt.Errorf("no replay named %q (have %v)", name, d.ReplayNames())
	}
	d.set(Replay, name, series)
	return nil
}

func (d *FloodDriver) set(mode Mode, label string, series *flood.RainSeries) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.mode, d.label, d.series, d.hour = mode, label, series, 0
}

func (d *FloodDriver) Step(ctx context.Context, now time.Time) (*flood.Snapshot, error) {
	rain, at, err := d.nextRain(ctx, now)
	if err != nil {
		return nil, err
	}
	snap, err := d.cfg.Model.Snapshot(rain, at)
	if err != nil {
		return nil, err
	}
	return d.cfg.Store.Publish(snap), nil
}

func (d *FloodDriver) nextRain(ctx context.Context, now time.Time) ([]float64, time.Time, error) {
	d.mu.Lock()
	mode := d.mode
	if mode != Live {
		defer d.mu.Unlock()
		return d.advanceSeries(now)
	}
	d.mu.Unlock()
	series, err := d.cfg.FetchLive(ctx)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("live rain: %w", err)
	}
	if len(series.Points) != len(d.cfg.Grid) {
		return nil, time.Time{}, fmt.Errorf("live rain has %d points, grid has %d", len(series.Points), len(d.cfg.Grid))
	}
	last := len(series.Times) - 1
	return series.Trailing(last, rainWindowHours), series.Times[last], nil
}

func (d *FloodDriver) advanceSeries(now time.Time) ([]float64, time.Time, error) {
	if d.series == nil {
		return make([]float64, len(d.cfg.Grid)), now, nil
	}
	rain, at := d.series.Trailing(d.hour, rainWindowHours), d.series.Times[d.hour]
	d.hour = min(d.hour+1, len(d.series.Times)-1)
	return rain, at, nil
}

func (d *FloodDriver) Status() FloodStatus {
	d.mu.Lock()
	defer d.mu.Unlock()
	status := FloodStatus{Mode: d.mode, Label: d.label, Hour: d.hour, Version: d.cfg.Store.Load().Version}
	if d.series != nil {
		status.Hours = len(d.series.Times)
		status.RainAt = d.series.Times[d.hour]
	}
	return status
}
