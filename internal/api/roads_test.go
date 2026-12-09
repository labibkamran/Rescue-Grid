// Tests for the arterial road layer.

package api_test

import (
	"net/http"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
)

func TestRoadsListsTwoWayArterialOnceAndSkipsMinorRoads(t *testing.T) {
	s := api.New(testDeps(t))
	var fc struct {
		Type     string `json:"type"`
		Features []struct {
			Properties struct {
				Class string `json:"class"`
			} `json:"properties"`
			Geometry struct {
				Type        string         `json:"type"`
				Coordinates [][][2]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}

	code := get(t, s, "/api/graph/roads", &fc)

	if code != http.StatusOK || fc.Type != "FeatureCollection" || len(fc.Features) != 1 {
		t.Fatalf("GET /api/graph/roads = %d %+v, want one primary feature", code, fc)
	}
	f := fc.Features[0]
	if f.Properties.Class != "primary" || f.Geometry.Type != "MultiLineString" || len(f.Geometry.Coordinates) != 1 {
		t.Errorf("feature = %+v, want the two-way primary road 0-1 once", f)
	}
	if got := f.Geometry.Coordinates[0]; got[0] != [2]float64{67.00, 24.85} || got[1] != [2]float64{67.01, 24.86} {
		t.Errorf("line = %v, want [[67 24.85] [67.01 24.86]] in [lon, lat] order", got)
	}
}
