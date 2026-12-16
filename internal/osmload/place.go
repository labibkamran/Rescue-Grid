// Places are candidate facilities and depots read from the same extract: amenity=hospital, amenity=school because
// schools often serve as relief camps (A5), and amenity=fire_station and emergency=ambulance_station, where rescue
// units are based. Emergency holds the emergency tag's value. A place mapped as a node keeps its position; one
// mapped as a closed way (a building or campus outline) is placed at the mean of its distinct outline nodes, which
// lies inside the convex outlines these campuses have and is accurate enough to snap to the nearest road. Places
// mapped only as multipolygon relations are not read; the measured extract has 887 hospitals, 1,319 schools, 15 fire stations and 20 ambulance
// stations as nodes or ways.

package osmload

import (
	"context"
	"fmt"

	"github.com/paulmach/osm"
	"github.com/paulmach/osm/osmpbf"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

type Place struct {
	OSMID     int64
	Amenity   string
	Name      string
	Point     geo.Point
	IsArea    bool
	Emergency string
}

var placeAmenities = map[string]bool{"hospital": true, "school": true, "fire_station": true}

func isPlace(tags osm.Tags) bool {
	return placeAmenities[tags.Find("amenity")] || tags.Find("emergency") == "ambulance_station"
}

func PlaceFromNode(n *osm.Node) (Place, bool) {
	if !isPlace(n.Tags) {
		return Place{}, false
	}
	p := placeFromTags(n.Tags)
	p.OSMID, p.Point = int64(n.ID), geo.Point{Lat: n.Lat, Lon: n.Lon}
	return p, true
}

func PlaceFromWay(w *osm.Way, coords map[osm.NodeID]geo.Point) (Place, bool) {
	if !isPlace(w.Tags) || len(w.Nodes) == 0 {
		return Place{}, false
	}
	outline := w.Nodes
	if len(outline) > 1 && outline[0].ID == outline[len(outline)-1].ID {
		outline = outline[:len(outline)-1]
	}
	var sum geo.Point
	for _, n := range outline {
		c, ok := coords[n.ID]
		if !ok {
			return Place{}, false
		}
		sum.Lat, sum.Lon = sum.Lat+c.Lat, sum.Lon+c.Lon
	}
	p := placeFromTags(w.Tags)
	count := float64(len(outline))
	p.OSMID, p.IsArea, p.Point = int64(w.ID), true, geo.Point{Lat: sum.Lat / count, Lon: sum.Lon / count}
	return p, true
}

func placeFromTags(tags osm.Tags) Place {
	return Place{Amenity: tags.Find("amenity"), Name: tags.Find("name"), Emergency: tags.Find("emergency")}
}

func LoadPlaces(ctx context.Context, path string) ([]Place, error) {
	var places []Place
	var outlines []*osm.Way
	err := scanFile(ctx, path, func(s *osmpbf.Scanner) {
		s.SkipRelations = true
		s.FilterNode = func(n *osm.Node) bool { return isPlace(n.Tags) }
		s.FilterWay = func(w *osm.Way) bool { return isPlace(w.Tags) }
	}, func(obj osm.Object) {
		switch o := obj.(type) {
		case *osm.Node:
			if p, ok := PlaceFromNode(o); ok {
				places = append(places, p)
			}
		case *osm.Way:
			outlines = append(outlines, o)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("read places: %w", err)
	}
	return appendOutlinePlaces(ctx, path, places, outlines)
}

func appendOutlinePlaces(ctx context.Context, path string, places []Place, outlines []*osm.Way) ([]Place, error) {
	needed := make(map[osm.NodeID]bool)
	for _, w := range outlines {
		for _, n := range w.Nodes {
			needed[n.ID] = true
		}
	}
	coords, err := readCoords(ctx, path, needed)
	if err != nil {
		return nil, err
	}
	for _, w := range outlines {
		if p, ok := PlaceFromWay(w, coords); ok {
			places = append(places, p)
		}
	}
	return places, nil
}
