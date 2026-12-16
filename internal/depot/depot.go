// Package depot holds the bases rescue units start from, read from the OSM extract: an ambulance station
// (emergency=ambulance_station) bases ambulances and a fire station (amenity=fire_station) bases boats, since in
// Karachi the fire brigade and rescue services run the flood boats (assumption). The Karachi extract names 20
// ambulance and 14 fire stations; unnamed ones are dropped, as for facilities. Depots are kept apart from facilities
// because they are never a destination: dispatch only ever drops people at hospitals and camps. Snap attaches each
// depot to its nearest road vertex and leaves out one farther than maxDistM, like facility.Snap.
package depot

import (
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

type Kind string

const (
	Ambulance Kind = "ambulance"
	Boat      Kind = "boat"
)

type Depot struct {
	ID     int     `json:"id"`
	Kind   Kind    `json:"kind"`
	Name   string  `json:"name"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
	Vertex int32   `json:"-"`
}

func Select(places []osmload.Place) []Depot {
	var out []Depot
	for _, p := range places {
		kind, ok := kindOf(p)
		if !ok || p.Name == "" {
			continue
		}
		out = append(out, Depot{ID: len(out), Kind: kind, Name: p.Name, Lat: p.Point.Lat, Lon: p.Point.Lon, Vertex: -1})
	}
	return out
}

func kindOf(p osmload.Place) (Kind, bool) {
	switch {
	case p.Emergency == "ambulance_station":
		return Ambulance, true
	case p.Amenity == "fire_station":
		return Boat, true
	}
	return "", false
}

func Snap(ds []Depot, idx *geo.Index, maxDistM float64) (snapped []Depot, dropped int) {
	for _, d := range ds {
		v, distM, found := idx.Nearest(geo.Point{Lat: d.Lat, Lon: d.Lon})
		if !found || distM > maxDistM {
			dropped++
			continue
		}
		d.Vertex = v
		snapped = append(snapped, d)
	}
	return snapped, dropped
}

func Vertices(ds []Depot, kind Kind) []int32 {
	var out []int32
	for _, d := range ds {
		if d.Kind == kind {
			out = append(out, d.Vertex)
		}
	}
	return out
}
