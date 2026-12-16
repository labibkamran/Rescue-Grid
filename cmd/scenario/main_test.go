// Tests for the scenario CLI's report file and a full run on the worldtest road without replays. Internal test
// (package main) because a command exposes no importable API.

package main

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/scenario"
	"github.com/labibkamran/Rescue-Grid/internal/world/worldtest"
)

func TestWriteCSVOpensWithTheRunSettings(t *testing.T) {
	var out strings.Builder
	reports := []scenario.Report{{
		Scenario: "light-storm", Method: "lp", Hours: 18, Calls: 40, Served: 38, Waiting: 2,
		AvgResponse: 90 * time.Second, WorstResponse: time.Hour, Reroutes: 7, Objective: 110, GreedyObjective: 100,
	}}

	if err := writeCSV(&out, config{seed: 1, routes: 50, stormPeak: 20}, reports); err != nil {
		t.Fatal(err)
	}

	want := "# seed=1 routes=50 storm_peak_mm_h=20\n" +
		"scenario,method,hours,calls,served,waiting,avg_response_min,worst_response_min,reroutes,objective,greedy_objective,gap_pct\n" +
		"light-storm,lp,18,40,38,2,1.5,60.0,7,110.0,100.0,10.0\n"
	if out.String() != want {
		t.Errorf("csv =\n%s\nwant\n%s", out.String(), want)
	}
}

func TestRunNamesAMissingReplay(t *testing.T) {
	cfg := config{out: filepath.Join(t.TempDir(), "s.csv"), dataDir: worldtest.WriteDir(t, worldtest.Bases), seed: 1, stormPeak: 20}

	err := run(context.Background(), cfg)

	if err == nil || !strings.Contains(err.Error(), "replay-2020") {
		t.Errorf("err = %v, want one naming replay-2020", err)
	}
}

func TestWriteFleetCSVListsServedShareByBoats(t *testing.T) {
	var out strings.Builder
	rows := []sweepRow{
		{boats: 5, report: scenario.Report{Scenario: "replay-2022", Calls: 400, Served: 100, Waiting: 300,
			AvgResponse: 2 * time.Hour, WorstResponse: 5 * time.Hour}},
		{boats: 40, report: scenario.Report{Scenario: "replay-2022", Calls: 400, Served: 396, Waiting: 4,
			AvgResponse: 30 * time.Minute, WorstResponse: 2 * time.Hour}},
	}

	if err := writeFleetCSV(&out, config{seed: 1, routes: 50, stormPeak: 20}, rows); err != nil {
		t.Fatal(err)
	}

	want := "# seed=1 routes=50 storm_peak_mm_h=20 method=lp ambulances=20\n" +
		"scenario,boats,calls,served,waiting,served_pct,avg_response_min,worst_response_min\n" +
		"replay-2022,5,400,100,300,25.0,120.0,300.0\n" +
		"replay-2022,40,400,396,4,99.0,30.0,120.0\n"
	if out.String() != want {
		t.Errorf("csv =\n%s\nwant\n%s", out.String(), want)
	}
}

func TestRunSweepRunsEveryScenarioWithEachFleetSize(t *testing.T) {
	cfg := config{dataDir: worldtest.WriteDir(t, worldtest.Bases), seed: 1}

	rows, err := runSweep(context.Background(), cfg, []scenario.Spec{scenario.Storm("storm", 0)})

	if err != nil {
		t.Fatalf("runSweep: %v", err)
	}
	var boats []int
	for _, r := range rows {
		boats = append(boats, r.boats)
	}
	if !slices.Equal(boats, sweepBoats) || rows[0].report.Scenario != "storm" {
		t.Errorf("rows for boats %v of %q, want one storm row per size in %v", boats, rows[0].report.Scenario, sweepBoats)
	}
}
