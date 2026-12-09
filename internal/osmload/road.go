// Package osmload turns an OpenStreetMap PBF extract into the CSR road graph: it keeps drivable ways, resolves their
// speed and direction from tags, splits them at intersections and computes edge length and base travel time.
//
// Default speeds per highway class follow assumption A2 (primary 60 km/h, residential 30 km/h); a parseable
// maxspeed tag overrides the default and is clamped to 5..130 km/h. Links (primary_link...) share their parent's
// class and speed. motorway, motorway_link and junction=roundabout are one-way unless tagged oneway=no, as OSM
// specifies. oneway=reversible roads are treated as two-way because their direction changes by time of day.
package osmload

import (
	"strconv"
	"strings"

	"github.com/paulmach/osm"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

type Direction uint8

const (
	BothWays Direction = iota
	Forward
	Backward
)

type Road struct {
	Nodes     []osm.NodeID
	Class     graph.RoadClass
	SpeedKmh  float64
	Direction Direction
}

const (
	minSpeedKmh = 5
	maxSpeedKmh = 130
	kmhPerMph   = 1.609344
)

var classByHighway = map[string]graph.RoadClass{
	"motorway": graph.Motorway, "motorway_link": graph.Motorway,
	"trunk": graph.Trunk, "trunk_link": graph.Trunk,
	"primary": graph.Primary, "primary_link": graph.Primary,
	"secondary": graph.Secondary, "secondary_link": graph.Secondary,
	"tertiary": graph.Tertiary, "tertiary_link": graph.Tertiary,
	"unclassified": graph.Unclassified, "road": graph.Unclassified,
	"residential":   graph.Residential,
	"living_street": graph.LivingStreet,
	"service":       graph.Service,
}

var defaultSpeedKmh = map[graph.RoadClass]float64{
	graph.Motorway: 80, graph.Trunk: 70, graph.Primary: 60, graph.Secondary: 50, graph.Tertiary: 40,
	graph.Unclassified: 30, graph.Residential: 30, graph.LivingStreet: 15, graph.Service: 20,
}

func RoadFromWay(w *osm.Way) (Road, bool) {
	class, drivable := classByHighway[w.Tags.Find("highway")]
	if !drivable || len(w.Nodes) < 2 || isClosedToCars(w.Tags) {
		return Road{}, false
	}
	nodes := make([]osm.NodeID, len(w.Nodes))
	for i, n := range w.Nodes {
		nodes[i] = n.ID
	}
	return Road{
		Nodes:     nodes,
		Class:     class,
		SpeedKmh:  speedKmh(class, w.Tags.Find("maxspeed")),
		Direction: direction(w.Tags),
	}, true
}

func isClosedToCars(tags osm.Tags) bool {
	access := tags.Find("motor_vehicle")
	if access == "" {
		access = tags.Find("access")
	}
	return access == "no" || access == "private"
}

func speedKmh(class graph.RoadClass, maxspeed string) float64 {
	tagged, ok := parseMaxspeed(maxspeed)
	if !ok {
		return defaultSpeedKmh[class]
	}
	return min(max(tagged, minSpeedKmh), maxSpeedKmh)
}

func parseMaxspeed(raw string) (float64, bool) {
	value, isMph := strings.CutSuffix(strings.TrimSpace(raw), "mph")
	speed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || speed <= 0 {
		return 0, false
	}
	if isMph {
		speed *= kmhPerMph
	}
	return speed, true
}

func direction(tags osm.Tags) Direction {
	switch tags.Find("oneway") {
	case "yes", "true", "1":
		return Forward
	case "-1", "reverse":
		return Backward
	case "no", "false", "0", "reversible", "alternating":
		return BothWays
	}
	highway := tags.Find("highway")
	if highway == "motorway" || highway == "motorway_link" || tags.Find("junction") == "roundabout" {
		return Forward
	}
	return BothWays
}
