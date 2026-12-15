// Command scenario runs the three flood scenarios of the project document's evaluation (section 9) with the LP and
// the greedy dispatcher and writes one row per run to bench/scenarios.csv: calls admitted, served and still waiting,
// average and worst response time, tracked routes re-routed, and the LP's objective against greedy's on the same
// rounds (see package scenario for how each is measured). The light storm peaks at -storm-peak mm/h, half the web
// page's default and an assumption; the replays are the cached 2020 and 2022 monsoons. Every run loads a fresh world
// from -data with seed -seed and a frozen clock, so each row is reproducible (A4).
//
//	go run ./cmd/scenario [-out bench/scenarios.csv] [-data data] [-seed 1] [-routes 50] [-storm-peak 20]
package main

import (
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/scenario"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/world"
)

type config struct {
	out, dataDir string
	seed         uint64
	routes       int
	stormPeak    float64
}

func main() {
	var cfg config
	flag.StringVar(&cfg.out, "out", filepath.Join("bench", "scenarios.csv"), "report file")
	flag.StringVar(&cfg.dataDir, "data", "data", "directory written by cmd/ingest")
	flag.Uint64Var(&cfg.seed, "seed", 1, "seed for calls, fleet and tracked routes")
	flag.IntVar(&cfg.routes, "routes", 50, "evacuation routes tracked for re-routing")
	flag.Float64Var(&cfg.stormPeak, "storm-peak", 20, "light storm peak in mm/h")
	flag.Parse()
	if err := run(context.Background(), cfg); err != nil {
		slog.Error("scenario failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config) error {
	specs := []scenario.Spec{scenario.Storm("light-storm", cfg.stormPeak), scenario.Replay("2020"), scenario.Replay("2022")}
	var reports []scenario.Report
	for _, spec := range specs {
		for _, m := range []sim.Method{sim.MethodLP, sim.MethodGreedy} {
			rep, err := runOne(ctx, cfg, spec, m)
			if err != nil {
				return err
			}
			slog.Info("ran", "scenario", rep.Scenario, "method", rep.Method, "calls", rep.Calls, "served", rep.Served)
			reports = append(reports, rep)
		}
	}
	f, err := os.Create(cfg.out)
	if err != nil {
		return err
	}
	if err := writeCSV(f, cfg, reports); err != nil {
		return errors.Join(err, f.Close())
	}
	return f.Close()
}

func runOne(ctx context.Context, cfg config, spec scenario.Spec, m sim.Method) (scenario.Report, error) {
	frozen := time.Now()
	w, err := world.Load(cfg.dataDir, world.Options{Seed: cfg.seed, Clock: func() time.Time { return frozen }})
	if err != nil {
		return scenario.Report{}, err
	}
	return scenario.Run(ctx, w, scenario.Options{Spec: spec, Method: m, Routes: cfg.routes, Seed: cfg.seed})
}

func writeCSV(out io.Writer, cfg config, reports []scenario.Report) error {
	if _, err := fmt.Fprintf(out, "# seed=%d routes=%d storm_peak_mm_h=%g\n", cfg.seed, cfg.routes, cfg.stormPeak); err != nil {
		return err
	}
	w := csv.NewWriter(out)
	header := []string{"scenario", "method", "hours", "calls", "served", "waiting", "avg_response_min",
		"worst_response_min", "reroutes", "objective", "greedy_objective", "gap_pct"}
	if err := w.Write(header); err != nil {
		return err
	}
	for _, r := range reports {
		record := []string{r.Scenario, string(r.Method), strconv.Itoa(r.Hours), strconv.Itoa(r.Calls),
			strconv.Itoa(r.Served), strconv.Itoa(r.Waiting), minutes(r.AvgResponse), minutes(r.WorstResponse),
			strconv.Itoa(r.Reroutes), number(r.Objective), number(r.GreedyObjective), number(r.GapPct())}
		if err := w.Write(record); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func minutes(d time.Duration) string { return number(d.Minutes()) }

func number(x float64) string { return strconv.FormatFloat(x, 'f', 1, 64) }
