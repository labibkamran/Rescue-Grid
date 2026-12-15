// Loading the flood scenario: hotspots from data/hotspots.geojson, monsoon replays cached by cmd/fetchreplay under
// data/replay/ (named by file, e.g. 2022), and the Open-Meteo client for live rain. Replays are optional, so a
// fresh checkout without them still serves dry, storm and live modes. liveHours covers the three-hour rain window
// with margin for an hour the API has not filled in yet.

package world

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

const liveHours = 6

func loadFlood(dataDir string, g *graph.Graph, store *flood.Store) (*sim.FloodDriver, error) {
	hotspots, err := readFile(filepath.Join(dataDir, "hotspots.geojson"), flood.ReadHotspots)
	if err != nil {
		return nil, err
	}
	replays, err := readReplays(filepath.Join(dataDir, "replay"))
	if err != nil {
		return nil, err
	}
	grid := flood.KarachiGrid()
	return sim.NewFloodDriver(sim.FloodConfig{
		Model: flood.NewModel(g, grid, hotspots), Store: store, Grid: grid,
		Replays: replays, FetchLive: liveRain(flood.NewOpenMeteo(), grid),
	}), nil
}

func readReplays(dir string) (map[string]*flood.RainSeries, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	replays := make(map[string]*flood.RainSeries, len(paths))
	for _, path := range paths {
		series, err := readFile(path, flood.ReadOpenMeteo)
		if err != nil {
			return nil, err
		}
		replays[strings.TrimSuffix(filepath.Base(path), ".json")] = series
	}
	return replays, nil
}

func readFile[T any](path string, read func(io.Reader) (T, error)) (T, error) {
	f, err := os.Open(path)
	if err != nil {
		var zero T
		return zero, err
	}
	defer f.Close()
	v, err := read(f)
	if err != nil {
		return v, fmt.Errorf("%s: %w", path, err)
	}
	return v, nil
}

func liveRain(client *flood.OpenMeteo, grid []geo.Point) sim.FetchRain {
	return func(ctx context.Context) (*flood.RainSeries, error) {
		body, err := client.FetchRecent(ctx, grid, liveHours)
		if err != nil {
			return nil, err
		}
		return flood.ReadOpenMeteo(bytes.NewReader(body))
	}
}
