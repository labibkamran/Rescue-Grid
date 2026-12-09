// Tests for per-vehicle edge weights on a dry, a deep-but-open and a closed edge.

package flood_test

import (
	"math"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func TestVehicleWeights(t *testing.T) {
	g, err := graph.Build(make([]graph.Vertex, 2), []graph.Edge{
		{From: 0, To: 1, LengthM: 300, BaseTimeS: 30},
		{From: 0, To: 1, LengthM: 300, BaseTimeS: 30},
		{From: 0, To: 1, LengthM: 300, BaseTimeS: 30},
	})
	if err != nil {
		t.Fatal(err)
	}
	snap := flood.DrySnapshot(3, time.Time{})
	dry, deep, closed := int32(0), int32(1), int32(2)
	snap.Multiplier[deep], snap.Multiplier[closed] = 6, flood.Closed()
	inf := math.Inf(1)
	tests := []struct {
		vehicle           flood.Vehicle
		dry, deep, closed float64
	}{
		{flood.Car, 30, 180, inf},
		{flood.Ambulance, 30, inf, inf},
		{flood.Boat, 30, 180, 100},
	}
	for _, tt := range tests {
		t.Run(string(tt.vehicle), func(t *testing.T) {
			w := snap.VehicleWeight(g, tt.vehicle)

			if w(dry) != tt.dry || w(deep) != tt.deep || w(closed) != tt.closed {
				t.Errorf("weights dry/deep/closed = %v/%v/%v, want %v/%v/%v",
					w(dry), w(deep), w(closed), tt.dry, tt.deep, tt.closed)
			}
		})
	}
}

func TestParseVehicle(t *testing.T) {
	tests := []struct {
		raw     string
		want    flood.Vehicle
		wantErr bool
	}{
		{"", flood.Car, false},
		{"ambulance", flood.Ambulance, false},
		{"boat", flood.Boat, false},
		{"helicopter", "", true},
	}
	for _, tt := range tests {
		got, err := flood.ParseVehicle(tt.raw)
		if got != tt.want || (err != nil) != tt.wantErr {
			t.Errorf("ParseVehicle(%q) = %q, %v; want %q, error %v", tt.raw, got, err, tt.want, tt.wantErr)
		}
	}
}
