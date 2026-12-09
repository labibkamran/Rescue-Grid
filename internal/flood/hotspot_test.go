// Tests for reading and validating the hotspot GeoJSON file.

package flood_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

func feature(geometry, props string) string {
	return `{"type":"FeatureCollection","features":[{"type":"Feature","geometry":` + geometry + `,"properties":` + props + `}]}`
}

const point = `{"type":"Point","coordinates":[67.049,24.9093]}`

func TestReadHotspotsParsesPointFeatures(t *testing.T) {
	in := feature(point, `{"name":"Liaquatabad Underpass","kind":"underpass","slowAtMM":8,"closeAtMM":20,"radiusM":150}`)

	got, err := flood.ReadHotspots(strings.NewReader(in))

	want := flood.Hotspot{
		Name: "Liaquatabad Underpass", Kind: flood.Underpass, Point: geo.Point{Lat: 24.9093, Lon: 67.049},
		SlowAtMM: 8, CloseAtMM: 20, RadiusM: 150,
	}
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("ReadHotspots = %+v, %v; want [%+v]", got, err, want)
	}
}

func TestReadHotspotsRejectsInvalidEntries(t *testing.T) {
	tests := []struct {
		name, geometry, props string
	}{
		{"line geometry", `{"type":"LineString","coordinates":[67,24.9]}`, `{"kind":"underpass","slowAtMM":8,"closeAtMM":20,"radiusM":150}`},
		{"unknown kind", point, `{"kind":"lake","slowAtMM":8,"closeAtMM":20,"radiusM":150}`},
		{"close before slow", point, `{"kind":"underpass","slowAtMM":20,"closeAtMM":8,"radiusM":150}`},
		{"zero slow threshold", point, `{"kind":"underpass","slowAtMM":0,"closeAtMM":8,"radiusM":150}`},
		{"no radius", point, `{"kind":"underpass","slowAtMM":8,"closeAtMM":20}`},
		{"latitude out of range", `{"type":"Point","coordinates":[67,124.9]}`, `{"kind":"underpass","slowAtMM":8,"closeAtMM":20,"radiusM":150}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := flood.ReadHotspots(strings.NewReader(feature(tt.geometry, tt.props)))

			if !errors.Is(err, flood.ErrInvalidHotspot) {
				t.Errorf("err = %v, want ErrInvalidHotspot", err)
			}
		})
	}
}

func TestCommittedHotspotFileIsValid(t *testing.T) {
	f, err := os.Open("../../data/hotspots.geojson")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	hotspots, err := flood.ReadHotspots(f)

	if err != nil || len(hotspots) != 97 {
		t.Errorf("data/hotspots.geojson: %d hotspots, err %v; want 97 valid hotspots", len(hotspots), err)
	}
}
