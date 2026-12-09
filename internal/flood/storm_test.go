// Tests for the scripted storm: shape, movement and input validation.

package flood_test

import (
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

func peakHour(mm []float64) int {
	best := 0
	for h, v := range mm {
		if v > mm[best] {
			best = h
		}
	}
	return best
}

func TestStormMovesWestToEast(t *testing.T) {
	grid := []geo.Point{{Lat: 24.9, Lon: 66.95}, {Lat: 24.9, Lon: 67.10}, {Lat: 24.9, Lon: 67.25}}

	storm, err := flood.Storm(grid, time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), 30, 24)

	if err != nil {
		t.Fatal(err)
	}
	west, centre, east := peakHour(storm.MM[0]), peakHour(storm.MM[1]), peakHour(storm.MM[2])
	if !(west < centre && centre < east) {
		t.Errorf("peak hours west %d centre %d east %d, want increasing", west, centre, east)
	}
	if len(storm.Times) != 24 || !storm.Times[23].Equal(storm.Times[0].Add(23*time.Hour)) {
		t.Errorf("times = %d hours, want 24 consecutive hours", len(storm.Times))
	}
}

func TestStormNeverExceedsPeakAndIsRepeatable(t *testing.T) {
	grid := flood.KarachiGrid()
	a, errA := flood.Storm(grid, time.Time{}, 40, 12)
	b, errB := flood.Storm(grid, time.Time{}, 40, 12)
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}

	for p := range grid {
		for h := range 12 {
			if v := a.MM[p][h]; v < 0 || v > 40 || v != b.MM[p][h] {
				t.Fatalf("point %d hour %d = %v (second run %v), want 0..40 and identical", p, h, v, b.MM[p][h])
			}
		}
	}
}

func TestStormRejectsBadParameters(t *testing.T) {
	tests := []struct {
		name  string
		peak  float64
		hours int
		grid  []geo.Point
	}{
		{"negative peak", -1, 12, flood.KarachiGrid()},
		{"peak above cap", flood.MaxStormPeakMM + 1, 12, flood.KarachiGrid()},
		{"zero hours", 30, 0, flood.KarachiGrid()},
		{"no grid", 30, 12, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := flood.Storm(tt.grid, time.Time{}, tt.peak, tt.hours); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
