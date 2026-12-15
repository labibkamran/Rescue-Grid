// Tests for the scenario CLI's report file and a full run on the worldtest road without replays. Internal test
// (package main) because a command exposes no importable API.

package main

import (
	"context"
	"path/filepath"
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
