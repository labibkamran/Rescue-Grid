// Tests for GET /api/route/nearest on the test graph, where the only hospital sits at vertex 2.

package api_test

import (
	"net/http"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
)

func TestNearestHospitalRoute(t *testing.T) {
	s := api.New(testDeps(t))
	var body api.NearestResponse

	code := get(t, s, "/api/route/nearest?from=24.85,67.00&kind=hospital", &body)

	if code != http.StatusOK || body.Facility.Name != "Civil" || body.Route.TravelTimeSec != 690 {
		t.Errorf("= %d %+v, want Civil hospital 690 s away", code, body)
	}
}

func TestNearestHospitalCutOffByFlood(t *testing.T) {
	s := api.New(floodedDeps(t, flood.Closed()))

	code := get(t, s, "/api/route/nearest?from=24.85,67.00&kind=hospital", nil)

	if code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 when the only road to the hospital is closed", code)
	}
}

func TestNearestRejectsBadInput(t *testing.T) {
	tests := []struct {
		name, query string
		want        int
	}{
		{"unknown kind", "from=24.85,67.00&kind=mall", http.StatusBadRequest},
		{"missing from", "kind=hospital", http.StatusBadRequest},
		{"no camp exists", "from=24.85,67.00&kind=camp", http.StatusNotFound},
		{"unknown vehicle", "from=24.85,67.00&kind=hospital&vehicle=truck", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code := get(t, api.New(testDeps(t)), "/api/route/nearest?"+tt.query, nil); code != tt.want {
				t.Errorf("status = %d, want %d", code, tt.want)
			}
		})
	}
}
