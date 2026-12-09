// Places are candidate facilities read from the same extract: amenity=hospital, and amenity=school because schools
// often serve as relief camps (A5). A place mapped as a node keeps its position; one mapped as a closed way (a
// building or campus outline) is placed at the mean of its distinct outline nodes, which lies inside the convex outlines
// these campuses have and is accurate enough to snap to the nearest road. Places mapped only as multipolygon
// relations are not read; the measured extract has 887 hospitals and 1,319 schools as nodes or ways.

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
	Emergency bool
}

var placeAmenities = map[string]bool{"hospital": true, "school": true}

func PlaceFromNode(n *osm.Node) (Place, bool) {
	if !placeAmenities[n.Tags.Find("amenity")] {
		return Place{}, false
	}
	p := placeFromTags(n.Tags)
	p.OSMID, p.Point = int64(n.ID), geo.Point{Lat: n.Lat, Lon: n.Lon}
	return p, true
}

func PlaceFromWay(w *osm.Way, coords map[osm.NodeID]geo.Point) (Place, bool) {
	if !placeAmenities[w.Tags.Find("amenity")] || len(w.Nodes) == 0 {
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
	return Place{Amenity: tags.Find("amenity"), Name: tags.Find("name"), Emergency: tags.Find("emergency") == "yes"}
}

func LoadPlaces(ctx context.Context, path string) ([]Place, error) {
	var places []Place
	var outlines []*osm.Way
	err := scanFile(ctx, path, func(s *osmpbf.Scanner) {
		s.SkipRelations = true
		s.FilterNode = func(n *osm.Node) bool { return placeAmenities[n.Tags.Find("amenity")] }
		s.FilterWay = func(w *osm.Way) bool { return placeAmenities[w.Tags.Find("amenity")] }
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
