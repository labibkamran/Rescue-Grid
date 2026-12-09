// Command bench runs the benchmark suite behind objective O7 and writes bench/results.csv (project document,
// Benchmarks: measured runtime against theory). For every algorithm and input size it records the median of -repeats
// timed runs, each after a forced garbage collection; the theoretical bound g(n); the ratio T(n) / g(n), which
// settles to a constant when the bound is right; and the least-squares slope of log T against log n beside the
// slope the bound predicts (1 for n log n, 2 for n^2, 3 for V^3). Inputs come from fixed seeds (A4). Timed runs that
// sort include an O(n) copy of the input, small beside the sort. The Karachi routing and re-routing suites need
// data/graph.bin (go run ./cmd/ingest) and are skipped without it. The file opens with # lines naming the CPU, RAM,
// Go version and OS, because a timing means nothing without its machine.
//
//	go run ./cmd/bench [-out bench/results.csv] [-data data] [-repeats 5]
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"time"
)

type theory struct {
	name  string
	slope float64
	g     func(n, m float64) float64
}

type size struct{ n, m int }

type benchCase struct {
	algorithm string
	theory    theory
	sizes     []size
	prepare   func(s size) func() error
}

type row struct {
	algorithm string
	size      size
	medianNs  float64
	theory    theory
	ratio     float64
	slope     float64
}

func main() {
	out := flag.String("out", filepath.Join("bench", "results.csv"), "results file")
	dataDir := flag.String("data", "data", "directory holding graph.bin")
	repeats := flag.Int("repeats", 5, "timed runs per size; the median is kept")
	flag.Parse()
	if err := run(*out, *dataDir, *repeats); err != nil {
		slog.Error("bench failed", "err", err)
		os.Exit(1)
	}
}

func run(out, dataDir string, repeats int) error {
	if repeats < 1 {
		return fmt.Errorf("repeats must be at least 1, got %d", repeats)
	}
	cases, err := suite(dataDir)
	if err != nil {
		return err
	}
	var rows []row
	for _, c := range cases {
		slog.Info("measuring", "algorithm", c.algorithm, "sizes", len(c.sizes))
		measured, err := measure(c, repeats)
		if err != nil {
			return fmt.Errorf("%s: %w", c.algorithm, err)
		}
		rows = append(rows, measured...)
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := writeCSV(f, environment(), rows); err != nil {
		return fmt.Errorf("write %s: %w", out, err)
	}
	return f.Close()
}

func measure(c benchCase, repeats int) ([]row, error) {
	rows := make([]row, len(c.sizes))
	for i, s := range c.sizes {
		timed := c.prepare(s)
		times := make([]float64, repeats)
		for r := range times {
			runtime.GC()
			start := time.Now()
			if err := timed(); err != nil {
				return nil, err
			}
			times[r] = float64(time.Since(start).Nanoseconds())
		}
		rows[i] = row{algorithm: c.algorithm, size: s, medianNs: median(times), theory: c.theory, ratio: math.NaN()}
		if c.theory.g != nil {
			rows[i].ratio = rows[i].medianNs / c.theory.g(float64(s.n), float64(s.m))
		}
	}
	slope := logLogSlope(rows)
	for i := range rows {
		rows[i].slope = slope
	}
	return rows, nil
}

func median(xs []float64) float64 {
	sorted := slices.Sorted(slices.Values(xs))
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

func logLogSlope(rows []row) float64 {
	if len(rows) < 2 {
		return math.NaN()
	}
	var sx, sy, sxx, sxy float64
	for _, r := range rows {
		x, y := math.Log(float64(r.size.n)), math.Log(r.medianNs)
		sx, sy, sxx, sxy = sx+x, sy+y, sxx+x*x, sxy+x*y
	}
	k := float64(len(rows))
	return (k*sxy - sx*sy) / (k*sxx - sx*sx)
}

func writeCSV(w io.Writer, env []string, rows []row) error {
	for _, line := range env {
		if _, err := fmt.Fprintf(w, "# %s\n", line); err != nil {
			return err
		}
	}
	cw := csv.NewWriter(w)
	header := []string{"algorithm", "n", "m", "median_ns", "theory", "ratio", "expected_slope", "measured_slope"}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, r := range rows {
		record := []string{
			r.algorithm, strconv.Itoa(r.size.n), strconv.Itoa(r.size.m), strconv.FormatFloat(r.medianNs, 'f', 0, 64),
			r.theory.name, number(r.ratio), number(r.theory.slope), number(r.slope),
		}
		if err := cw.Write(record); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func number(x float64) string {
	if math.IsNaN(x) {
		return ""
	}
	return strconv.FormatFloat(x, 'g', 4, 64)
}
