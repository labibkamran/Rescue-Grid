// Tests for turning OSM way tags into drivable roads.

package osmload_test

import (
	"math"
	"testing"

	"github.com/paulmach/osm"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

func way(tags ...string) *osm.Way {
	w := &osm.Way{Nodes: osm.WayNodes{{ID: 1}, {ID: 2}, {ID: 3}}}
	for i := 0; i+1 < len(tags); i += 2 {
		w.Tags = append(w.Tags, osm.Tag{Key: tags[i], Value: tags[i+1]})
	}
	return w
}

func TestRoadFromWayKeepsOnlyDrivableHighways(t *testing.T) {
	tests := []struct {
		name     string
		way      *osm.Way
		drivable bool
	}{
		{"residential", way("highway", "residential"), true},
		{"trunk link", way("highway", "trunk_link"), true},
		{"footway", way("highway", "footway"), false},
		{"steps", way("highway", "steps"), false},
		{"construction", way("highway", "construction"), false},
		{"not a highway", way("waterway", "drain"), false},
		{"private service road", way("highway", "service", "access", "private"), false},
		{"no motor vehicles", way("highway", "residential", "motor_vehicle", "no"), false},
		{"single node", &osm.Way{Nodes: osm.WayNodes{{ID: 1}}, Tags: osm.Tags{{Key: "highway", Value: "primary"}}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := osmload.RoadFromWay(tt.way)

			if ok != tt.drivable {
				t.Errorf("drivable = %v, want %v", ok, tt.drivable)
			}
		})
	}
}

func TestRoadFromWayResolvesSpeed(t *testing.T) {
	tests := []struct {
		name string
		way  *osm.Way
		want float64
	}{
		{"primary default", way("highway", "primary"), 60},
		{"residential default", way("highway", "residential"), 30},
		{"link uses parent speed", way("highway", "primary_link"), 60},
		{"numeric maxspeed", way("highway", "residential", "maxspeed", "40"), 40},
		{"mph maxspeed", way("highway", "trunk", "maxspeed", "50 mph"), 50 * 1.609344},
		{"unparseable maxspeed falls back", way("highway", "secondary", "maxspeed", "signals"), 50},
		{"absurd maxspeed is clamped", way("highway", "motorway", "maxspeed", "300"), 130},
		{"zero maxspeed falls back", way("highway", "tertiary", "maxspeed", "0"), 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			road, ok := osmload.RoadFromWay(tt.way)

			if !ok || math.Abs(road.SpeedKmh-tt.want) > 1e-9 {
				t.Errorf("speed = %v (ok=%v), want %v", road.SpeedKmh, ok, tt.want)
			}
		})
	}
}

func TestRoadFromWayResolvesDirection(t *testing.T) {
	tests := []struct {
		name string
		way  *osm.Way
		want osmload.Direction
	}{
		{"untagged street is two-way", way("highway", "residential"), osmload.BothWays},
		{"oneway yes", way("highway", "primary", "oneway", "yes"), osmload.Forward},
		{"oneway -1", way("highway", "primary", "oneway", "-1"), osmload.Backward},
		{"motorway is implied one-way", way("highway", "motorway"), osmload.Forward},
		{"roundabout is implied one-way", way("highway", "tertiary", "junction", "roundabout"), osmload.Forward},
		{"motorway tagged oneway no", way("highway", "motorway", "oneway", "no"), osmload.BothWays},
		{"reversible counts as two-way", way("highway", "primary", "oneway", "reversible"), osmload.BothWays},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			road, ok := osmload.RoadFromWay(tt.way)

			if !ok || road.Direction != tt.want {
				t.Errorf("direction = %v (ok=%v), want %v", road.Direction, ok, tt.want)
			}
		})
	}
}

func TestRoadFromWayKeepsNodeOrderAndClass(t *testing.T) {
	road, ok := osmload.RoadFromWay(way("highway", "secondary_link"))

	if !ok || road.Class != graph.Secondary || len(road.Nodes) != 3 || road.Nodes[0] != 1 || road.Nodes[2] != 3 {
		t.Errorf("road = %+v, want class Secondary and nodes [1 2 3]", road)
	}
}
