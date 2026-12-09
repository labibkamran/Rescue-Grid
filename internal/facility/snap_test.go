// Tests for attaching facilities to road vertices.

package facility_test

import (
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

func TestSnapAttachesNearestVertexAndDropsFarFacilities(t *testing.T) {
	idx := geo.NewIndex([]float64{24.860, 24.900}, []float64{67.010, 67.050})
	fs := []facility.Facility{
		{ID: 4, Name: "near vertex 1", Lat: 24.9001, Lon: 67.0501},
		{ID: 9, Name: "5 km from any road", Lat: 24.95, Lon: 67.05},
		{ID: 2, Name: "near vertex 0", Lat: 24.8601, Lon: 67.0101},
	}

	got, dropped := facility.Snap(fs, idx, 1000)

	if dropped != 1 || len(got) != 2 {
		t.Fatalf("kept %d dropped %d, want 2 kept and 1 dropped", len(got), dropped)
	}
	if got[0].ID != 4 || got[0].Vertex != 1 || got[1].ID != 2 || got[1].Vertex != 0 {
		t.Errorf("snapped = %+v, want id 4 -> vertex 1 and id 2 -> vertex 0", got)
	}
}
