// Tests for haversine distance against hand-computed arc lengths.

package geo_test

import (
	"math"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

func TestHaversineM(t *testing.T) {
	oneDegreeM := 6371008.8 * math.Pi / 180
	tests := []struct {
		name string
		a, b geo.Point
		want float64
	}{
		{"same point is zero", geo.Point{Lat: 24.86, Lon: 67.0}, geo.Point{Lat: 24.86, Lon: 67.0}, 0},
		{"one degree of latitude", geo.Point{Lat: 24, Lon: 67}, geo.Point{Lat: 25, Lon: 67}, oneDegreeM},
		{"one degree of longitude on the equator", geo.Point{Lat: 0, Lon: 67}, geo.Point{Lat: 0, Lon: 68}, oneDegreeM},
		{"antipodes are half the circumference", geo.Point{Lat: 0, Lon: 0}, geo.Point{Lat: 0, Lon: 180}, oneDegreeM * 180},
		{"saddar to gulshan", geo.Point{Lat: 24.8607, Lon: 67.0011}, geo.Point{Lat: 24.8932, Lon: 67.0281}, 4525.3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := geo.HaversineM(tt.a, tt.b)
			if math.Abs(got-tt.want) > 1 {
				t.Errorf("HaversineM = %.1f m, want %.1f m", got, tt.want)
			}
		})
	}
}

func TestHaversineMIsSymmetric(t *testing.T) {
	a := geo.Point{Lat: 24.8607, Lon: 67.0011}
	b := geo.Point{Lat: 25.1, Lon: 66.9}
	if geo.HaversineM(a, b) != geo.HaversineM(b, a) {
		t.Error("distance a->b differs from b->a")
	}
}
