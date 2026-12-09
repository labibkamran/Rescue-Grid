// Tests for the benchmark CLI's arithmetic and output: median, the log-log slope fit, the CSV layout with its
// environment header, and the breadth-first ball that keeps its root. Internal test (package main) because a command
// exposes no importable API.

package main

import (
	"math"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func TestMedian(t *testing.T) {
	tests := []struct {
		xs   []float64
		want float64
	}{
		{[]float64{5}, 5},
		{[]float64{9, 1, 5}, 5},
		{[]float64{4, 1, 3, 2}, 2.5},
	}
	for _, tt := range tests {
		if got := median(tt.xs); got != tt.want {
			t.Errorf("median(%v) = %v, want %v", tt.xs, got, tt.want)
		}
	}
}

func TestLogLogSlopeRecoversThePower(t *testing.T) {
	tests := []struct {
		name  string
		power float64
	}{
		{"linear", 1}, {"quadratic", 2}, {"cubic", 3}, {"inverse", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := powerRows(tt.power, 10, 100, 1000)

			if got := logLogSlope(rows); math.Abs(got-tt.power) > 1e-9 {
				t.Errorf("slope = %v, want %v", got, tt.power)
			}
		})
	}
}

func powerRows(power float64, ns ...int) []row {
	rows := make([]row, len(ns))
	for i, n := range ns {
		rows[i] = row{size: size{n: n}, medianNs: 7 * math.Pow(float64(n), power)}
	}
	return rows
}

func TestLogLogSlopeNeedsTwoSizes(t *testing.T) {
	if got := logLogSlope(powerRows(2, 10)); !math.IsNaN(got) {
		t.Errorf("slope of one size = %v, want NaN", got)
	}
}

func TestWriteCSVPutsTheEnvironmentAboveTheRows(t *testing.T) {
	var out strings.Builder
	rows := []row{{algorithm: "sort/merge", size: size{n: 1000}, medianNs: 123456, theory: nLogN, ratio: 12.39, slope: 1.04}}

	err := writeCSV(&out, []string{"cpu: test", "go: go1.25"}, rows)

	want := "# cpu: test\n# go: go1.25\n" +
		"algorithm,n,m,median_ns,theory,ratio,expected_slope,measured_slope\n" +
		"sort/merge,1000,0,123456,n log n,12.39,1,1.04\n"
	if err != nil || out.String() != want {
		t.Errorf("= %v\n%s\nwant\n%s", err, out.String(), want)
	}
}

func TestBallKeepsTheFirstVerticesReachedAndItsRoot(t *testing.T) {
	vs := []graph.Vertex{{Lat: 24.9, Lon: 67.0}, {Lat: 24.9, Lon: 67.1}, {Lat: 24.9, Lon: 67.2}, {Lat: 24.9, Lon: 67.3}}
	g, err := graph.Build(vs, []graph.Edge{{From: 2, To: 1}, {From: 1, To: 0}, {From: 0, To: 3}})
	if err != nil {
		t.Fatal(err)
	}

	b, err := ball(g, 2, 2)

	if err != nil || b.g.NumVertices() != 2 || b.root != 1 || b.g.Lon[b.root] != 67.2 {
		t.Errorf("= %v, %d vertices rooted at %d; want vertices 1 and 2 with the root renumbered to 1", err, b.g.NumVertices(), b.root)
	}
}
