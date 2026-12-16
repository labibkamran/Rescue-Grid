// Tests for choosing depots from OSM places and attaching them to road vertices.

package depot_test

import (
	"reflect"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/depot"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

func TestSelectKindOfDepot(t *testing.T) {
	tests := []struct {
		name  string
		place osmload.Place
		want  []depot.Kind
	}{
		{"ambulance station bases ambulances", osmload.Place{Name: "Edhi Centre", Emergency: "ambulance_station"}, []depot.Kind{depot.Ambulance}},
		{"fire station bases boats", osmload.Place{Amenity: "fire_station", Name: "Fire Station"}, []depot.Kind{depot.Boat}},
		{"unnamed station", osmload.Place{Amenity: "fire_station"}, nil},
		{"hospital is not a depot", osmload.Place{Amenity: "hospital", Name: "Civil", Emergency: "yes"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []depot.Kind
			for _, d := range depot.Select([]osmload.Place{tt.place}) {
				got = append(got, d.Kind)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("kinds = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSelectNumbersDepotsInInputOrderWithTheirPosition(t *testing.T) {
	places := []osmload.Place{
		{Amenity: "fire_station", Name: "A", Point: geo.Point{Lat: 24.9, Lon: 67.1}},
		{Amenity: "school", Name: "skipped"},
		{Name: "B", Emergency: "ambulance_station", Point: geo.Point{Lat: 24.8, Lon: 67.0}},
	}

	got := depot.Select(places)

	want := []depot.Depot{
		{ID: 0, Kind: depot.Boat, Name: "A", Lat: 24.9, Lon: 67.1, Vertex: -1},
		{ID: 1, Kind: depot.Ambulance, Name: "B", Lat: 24.8, Lon: 67.0, Vertex: -1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Select = %+v, want %+v", got, want)
	}
}

func TestSnapAttachesNearestVertexAndDropsFarDepots(t *testing.T) {
	idx := geo.NewIndex([]float64{24.860, 24.900}, []float64{67.010, 67.050})
	ds := []depot.Depot{
		{ID: 4, Lat: 24.9001, Lon: 67.0501},
		{ID: 9, Lat: 24.95, Lon: 67.05},
		{ID: 2, Lat: 24.8601, Lon: 67.0101},
	}

	got, dropped := depot.Snap(ds, idx, 1000)

	want := []depot.Depot{{ID: 4, Lat: 24.9001, Lon: 67.0501, Vertex: 1}, {ID: 2, Lat: 24.8601, Lon: 67.0101, Vertex: 0}}
	if dropped != 1 || !reflect.DeepEqual(got, want) {
		t.Errorf("Snap = %+v dropped %d, want %+v and 1 dropped (5 km from any road)", got, dropped, want)
	}
}

func TestVerticesOfKindListsOnlyThatKind(t *testing.T) {
	ds := []depot.Depot{{Kind: depot.Boat, Vertex: 7}, {Kind: depot.Ambulance, Vertex: 3}, {Kind: depot.Boat, Vertex: 5}}

	if got := depot.Vertices(ds, depot.Boat); !reflect.DeepEqual(got, []int32{7, 5}) {
		t.Errorf("boat depots = %v, want [7 5]", got)
	}
}
