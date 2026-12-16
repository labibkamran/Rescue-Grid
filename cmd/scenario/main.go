// Command scenario runs the three flood scenarios of the project document's evaluation (section 9) with the LP and
// the greedy dispatcher and writes one row per run to bench/scenarios.csv: calls admitted, served and still waiting,
// average and worst response time, tracked routes re-routed, and the LP's objective against greedy's on the same
// rounds (see package scenario for how each is measured). The light storm peaks at -storm-peak mm/h, half the web
// page's default and an assumption; the replays are the cached 2020 and 2022 monsoons. Every run loads a fresh world
// from -data with seed -seed and a frozen clock, so each row is reproducible (A4).
//
// With -sweep it instead answers how many boats the city needs: each scenario runs with the LP dispatcher and
// sweepBoats boats (ambulances stay at the default 20), and one row per run goes to -fleet-out.
//
//	go run ./cmd/scenario [-out bench/scenarios.csv] [-data data] [-seed 1] [-routes 50] [-storm-peak 20]
//	go run ./cmd/scenario -sweep [-fleet-out bench/fleet.csv]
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

var sweepBoats = []int{5, 10, 20, 40}

type config struct {
	out, fleetOut, dataDir string
	seed                   uint64
	routes                 int
	stormPeak              float64
	sweep                  bool
}

type job struct {
	spec   scenario.Spec
	method sim.Method
	boats  int
}

type sweepRow struct {
	boats  int
	report scenario.Report
}

func main() {
	var cfg config
	flag.StringVar(&cfg.out, "out", filepath.Join("bench", "scenarios.csv"), "report file")
	flag.StringVar(&cfg.dataDir, "data", "data", "directory written by cmd/ingest")
	flag.Uint64Var(&cfg.seed, "seed", 1, "seed for calls, fleet and tracked routes")
	flag.IntVar(&cfg.routes, "routes", 50, "evacuation routes tracked for re-routing")
	flag.Float64Var(&cfg.stormPeak, "storm-peak", 20, "light storm peak in mm/h")
	flag.BoolVar(&cfg.sweep, "sweep", false, "run the fleet-size sweep instead of the LP-greedy comparison")
	flag.StringVar(&cfg.fleetOut, "fleet-out", filepath.Join("bench", "fleet.csv"), "fleet-size sweep report file")
	flag.Parse()
	if err := run(context.Background(), cfg); err != nil {
		slog.Error("scenario failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config) error {
	specs := []scenario.Spec{scenario.Storm("light-storm", cfg.stormPeak), scenario.Replay("2020"), scenario.Replay("2022")}
	if cfg.sweep {
		rows, err := runSweep(ctx, cfg, specs)
		if err != nil {
			return err
		}
		return writeFile(cfg.fleetOut, func(w io.Writer) error { return writeFleetCSV(w, cfg, rows) })
	}
	var reports []scenario.Report
	for _, spec := range specs {
		for _, m := range []sim.Method{sim.MethodLP, sim.MethodGreedy} {
			rep, err := runOne(ctx, cfg, job{spec: spec, method: m})
			if err != nil {
				return err
			}
			reports = append(reports, rep)
		}
	}
	return writeFile(cfg.out, func(w io.Writer) error { return writeCSV(w, cfg, reports) })
}

func runSweep(ctx context.Context, cfg config, specs []scenario.Spec) ([]sweepRow, error) {
	var rows []sweepRow
	for _, spec := range specs {
		for _, boats := range sweepBoats {
			rep, err := runOne(ctx, cfg, job{spec: spec, method: sim.MethodLP, boats: boats})
			if err != nil {
				return nil, err
			}
			rows = append(rows, sweepRow{boats: boats, report: rep})
		}
	}
	return rows, nil
}

func runOne(ctx context.Context, cfg config, j job) (scenario.Report, error) {
	frozen := time.Now()
	opts := world.Options{Seed: cfg.seed, Clock: func() time.Time { return frozen }, Boats: j.boats}
	w, err := world.Load(cfg.dataDir, opts)
	if err != nil {
		return scenario.Report{}, err
	}
	rep, err := scenario.Run(ctx, w, scenario.Options{Spec: j.spec, Method: j.method, Routes: cfg.routes, Seed: cfg.seed})
	if err != nil {
		return scenario.Report{}, err
	}
	slog.Info("ran", "scenario", rep.Scenario, "method", rep.Method, "boats", j.boats, "calls", rep.Calls, "served", rep.Served)
	return rep, nil
}

func writeFile(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := write(f); err != nil {
		return errors.Join(err, f.Close())
	}
	return f.Close()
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

func writeFleetCSV(out io.Writer, cfg config, rows []sweepRow) error {
	if _, err := fmt.Fprintf(out, "# seed=%d routes=%d storm_peak_mm_h=%g method=lp ambulances=20\n",
		cfg.seed, cfg.routes, cfg.stormPeak); err != nil {
		return err
	}
	w := csv.NewWriter(out)
	header := []string{"scenario", "boats", "calls", "served", "waiting", "served_pct", "avg_response_min", "worst_response_min"}
	if err := w.Write(header); err != nil {
		return err
	}
	for _, row := range rows {
		r := row.report
		record := []string{r.Scenario, strconv.Itoa(row.boats), strconv.Itoa(r.Calls), strconv.Itoa(r.Served),
			strconv.Itoa(r.Waiting), number(percent(r.Served, r.Calls)), minutes(r.AvgResponse), minutes(r.WorstResponse)}
		if err := w.Write(record); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func percent(part, whole int) float64 {
	if whole == 0 {
		return 100
	}
	return 100 * float64(part) / float64(whole)
}
