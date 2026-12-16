// Tests for the hospital-reach grid. In testDeps the only hospital sits at vertex 2, which has no outgoing road, so
// help from it reaches vertex 2 alone and vertices 0 and 1 are cut off.

package api_test

import (
	"net/http"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
)

func TestReachGridsTravelTimeFromTheNearestHospital(t *testing.T) {
	var reach api.ReachResponse

	code := get(t, api.New(testDeps(t)), "/api/reach?vehicle=ambulance", &reach)

	if code != http.StatusOK || reach.Reached != 1 || reach.CutOff != 2 || len(reach.Cells) != 3 {
		t.Fatalf("GET /api/reach = %d %+v, want 1 vertex reached, 2 cut off, in 3 cells", code, reach)
	}
	if minutes := cellMinutes(reach.Cells); minutes[0] != nil || minutes[1] != nil || minutes[2] != 0.0 {
		t.Errorf("cell minutes %v, want the two cells south of the hospital cut off and the hospital's at 0", minutes)
	}
}

func TestReachRejectsAnUnknownVehicle(t *testing.T) {
	if code := get(t, api.New(testDeps(t)), "/api/reach?vehicle=helicopter", nil); code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", code)
	}
}

func cellMinutes(cells [][3]*float64) []any {
	var minutes []any
	for _, c := range cells {
		if c[2] == nil {
			minutes = append(minutes, nil)
			continue
		}
		minutes = append(minutes, *c[2])
	}
	return minutes
}
