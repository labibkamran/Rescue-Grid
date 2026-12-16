// Tests for choosing facilities from OSM places.

package facility_test

import (
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

func TestSelectAppliesFacilityRule(t *testing.T) {
	tests := []struct {
		name  string
		place osmload.Place
		want  []facility.Kind
	}{
		{"hospital campus", osmload.Place{Amenity: "hospital", Name: "Civil", IsArea: true}, []facility.Kind{facility.Hospital}},
		{"emergency hospital node", osmload.Place{Amenity: "hospital", Name: "Jinnah", Emergency: "yes"}, []facility.Kind{facility.Hospital}},
		{"school campus becomes camp", osmload.Place{Amenity: "school", Name: "Govt School", IsArea: true}, []facility.Kind{facility.Camp}},
		{"point hospital without emergency", osmload.Place{Amenity: "hospital", Name: "Dental Hospital"}, nil},
		{"point school", osmload.Place{Amenity: "school", Name: "Tuition Centre"}, nil},
		{"unnamed campus", osmload.Place{Amenity: "hospital", IsArea: true}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := kinds(facility.Select([]osmload.Place{tt.place}))

			if !slices.Equal(got, tt.want) {
				t.Errorf("selected kinds %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSelectAssignsSequentialIDsAndCapacities(t *testing.T) {
	places := []osmload.Place{
		{Amenity: "school", Name: "A", IsArea: true, Point: geo.Point{Lat: 24.9, Lon: 67.1}},
		{Amenity: "hospital", Name: "skipped"},
		{Amenity: "hospital", Name: "B", IsArea: true, Point: geo.Point{Lat: 24.8, Lon: 67.0}},
	}

	got := facility.Select(places)

	want := []facility.Facility{
		{ID: 0, Kind: facility.Camp, Name: "A", Lat: 24.9, Lon: 67.1, Capacity: 300},
		{ID: 1, Kind: facility.Hospital, Name: "B", Lat: 24.8, Lon: 67.0, Capacity: 50},
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Select = %+v, want %+v", got, want)
	}
}

func kinds(fs []facility.Facility) []facility.Kind {
	var out []facility.Kind
	for _, f := range fs {
		out = append(out, f.Kind)
	}
	return out
}
