// Tests for the grid index: it must agree with a brute-force scan.

package geo_test

import (
	"math/rand/v2"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

func bruteNearest(lat, lon []float64, p geo.Point) (int32, float64) {
	best, bestD := int32(-1), 0.0
	for i := range lat {
		d := geo.HaversineM(p, geo.Point{Lat: lat[i], Lon: lon[i]})
		if best == -1 || d < bestD {
			best, bestD = int32(i), d
		}
	}
	return best, bestD
}

func TestNearestMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	lat, lon := make([]float64, 5000), make([]float64, 5000)
	for i := range lat {
		lat[i], lon[i] = 24.78+rng.Float64()*0.34, 66.85+rng.Float64()*0.5
	}
	idx := geo.NewIndex(lat, lon)

	for range 500 {
		p := geo.Point{Lat: 24.7 + rng.Float64()*0.5, Lon: 66.8 + rng.Float64()*0.6}
		gotID, gotD, found := idx.Nearest(p)
		wantID, wantD := bruteNearest(lat, lon, p)

		if !found || gotD != wantD {
			t.Fatalf("Nearest(%v) = %d at %.2f m, brute force %d at %.2f m", p, gotID, gotD, wantID, wantD)
		}
	}
}

func TestNearestWithinMatchesBruteForceUnderTheLimit(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	lat, lon := make([]float64, 100), make([]float64, 100)
	for i := range lat {
		lat[i], lon[i] = 24.78+rng.Float64()*0.34, 66.85+rng.Float64()*0.5
	}
	idx := geo.NewIndex(lat, lon)
	const limitM = 1500

	for range 2000 {
		p := geo.Point{Lat: 24.78 + rng.Float64()*0.34, Lon: 66.85 + rng.Float64()*0.5}
		gotID, gotD, found := idx.NearestWithin(p, limitM)
		wantID, wantD := bruteNearest(lat, lon, p)

		if found != (wantD <= limitM) || (found && gotID != wantID) {
			t.Fatalf("NearestWithin(%v) = %d at %.0f m (found=%v), brute force %d at %.0f m", p, gotID, gotD, found, wantID, wantD)
		}
	}
}

func TestNearestFindsDistantPointOutsideSearchStart(t *testing.T) {
	idx := geo.NewIndex([]float64{25.1}, []float64{67.3})

	id, _, found := idx.Nearest(geo.Point{Lat: 24.8, Lon: 66.9})

	if !found || id != 0 {
		t.Errorf("Nearest = %d (found=%v), want 0", id, found)
	}
}

func TestNearestOnEmptyIndex(t *testing.T) {
	idx := geo.NewIndex(nil, nil)

	if _, _, found := idx.Nearest(geo.Point{Lat: 24.9, Lon: 67}); found {
		t.Error("empty index reported a nearest point")
	}
}
