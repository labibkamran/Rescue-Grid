// Tests for reading candidate facilities from OSM nodes and outlines.

package osmload_test

import (
	"context"
	"math"
	"testing"

	"github.com/paulmach/osm"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

func TestPlaceFromNode(t *testing.T) {
	tests := []struct {
		name string
		tags osm.Tags
		ok   bool
	}{
		{"hospital", osm.Tags{{Key: "amenity", Value: "hospital"}, {Key: "name", Value: "Civil Hospital"}}, true},
		{"school", osm.Tags{{Key: "amenity", Value: "school"}}, true},
		{"fire station", osm.Tags{{Key: "amenity", Value: "fire_station"}}, true},
		{"ambulance station", osm.Tags{{Key: "emergency", Value: "ambulance_station"}}, true},
		{"clinic is not a facility", osm.Tags{{Key: "amenity", Value: "clinic"}}, false},
		{"defibrillator is not a station", osm.Tags{{Key: "emergency", Value: "defibrillator"}}, false},
		{"untagged node", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := osmload.PlaceFromNode(&osm.Node{ID: 1, Lat: 24.86, Lon: 67.01, Tags: tt.tags})

			if ok != tt.ok {
				t.Errorf("ok = %v, want %v", ok, tt.ok)
			}
		})
	}
}

func TestPlaceFromNodeKeepsIdentityAndEmergencyTag(t *testing.T) {
	tags := osm.Tags{{Key: "amenity", Value: "hospital"}, {Key: "name", Value: "Jinnah"}, {Key: "emergency", Value: "yes"}}

	p, ok := osmload.PlaceFromNode(&osm.Node{ID: 42, Lat: 24.85, Lon: 67.04, Tags: tags})

	want := osmload.Place{OSMID: 42, Amenity: "hospital", Name: "Jinnah", Point: geo.Point{Lat: 24.85, Lon: 67.04}, Emergency: "yes"}
	if !ok || p != want {
		t.Errorf("place = %+v, want %+v", p, want)
	}
}

func TestPlaceFromWayUsesMeanOfDistinctOutlineNodes(t *testing.T) {
	coords := map[osm.NodeID]geo.Point{
		1: {Lat: 24.0, Lon: 67.0}, 2: {Lat: 24.0, Lon: 67.2}, 3: {Lat: 24.2, Lon: 67.2}, 4: {Lat: 24.2, Lon: 67.0},
	}
	closedSquare := &osm.Way{
		ID:    7,
		Nodes: osm.WayNodes{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 1}},
		Tags:  osm.Tags{{Key: "amenity", Value: "school"}},
	}

	p, ok := osmload.PlaceFromWay(closedSquare, coords)

	if !ok || !p.IsArea || p.OSMID != 7 {
		t.Fatalf("place = %+v (ok=%v), want area 7", p, ok)
	}
	if math.Abs(p.Point.Lat-24.1) > 1e-12 || math.Abs(p.Point.Lon-67.1) > 1e-12 {
		t.Errorf("centre = %v, want (24.1, 67.1)", p.Point)
	}
}

func TestPlaceFromWayRejectsOutlineWithMissingNode(t *testing.T) {
	w := &osm.Way{Nodes: osm.WayNodes{{ID: 1}, {ID: 99}}, Tags: osm.Tags{{Key: "amenity", Value: "hospital"}}}

	if _, ok := osmload.PlaceFromWay(w, map[osm.NodeID]geo.Point{1: {}}); ok {
		t.Error("accepted an outline with a node missing from the extract")
	}
}

func TestLoadPlacesReadsKarachiFacilities(t *testing.T) {
	if testing.Short() {
		t.Skip("parses the full Karachi extract")
	}

	places, err := osmload.LoadPlaces(context.Background(), karachiPBF)

	if err != nil {
		t.Fatalf("LoadPlaces: %v", err)
	}
	counts := map[string]int{}
	for _, p := range places {
		counts[p.Amenity]++
		if p.Emergency == "ambulance_station" {
			counts["ambulance_station"]++
		}
	}
	if counts["hospital"] != 887 || counts["school"] != 1319 || counts["fire_station"] != 15 || counts["ambulance_station"] != 20 {
		t.Errorf("counts = %v, want 887 hospitals, 1319 schools, 15 fire and 20 ambulance stations", counts)
	}
}
