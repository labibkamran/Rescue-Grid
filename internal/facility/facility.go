// Package facility holds the destinations of evacuation and dispatch: hospitals and relief camps.
//
// Select turns OSM places into facilities with a rule chosen by measuring the Karachi extract: a hospital qualifies
// when it is mapped as a campus outline or tagged emergency=yes, which keeps about 100 real hospitals and drops the
// hundreds of point-mapped dental offices and clinics that also carry amenity=hospital; a school qualifies as a
// relief camp when mapped as an outline (A5). Unnamed places are dropped because an operator cannot send anyone to
// them. OSM has almost no capacity data (one hospital in the extract has a beds tag), so capacities are assumptions:
// 50 people per hospital, 300 per camp. IDs follow input order, so the same extract always yields the same IDs.
package facility

import "github.com/labibkamran/Rescue-Grid/internal/osmload"

type Kind string

const (
	Hospital Kind = "hospital"
	Camp     Kind = "camp"
)

const (
	hospitalCapacity = 50
	campCapacity     = 300
)

type Facility struct {
	ID       int     `json:"id"`
	Kind     Kind    `json:"kind"`
	Name     string  `json:"name"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	Capacity int     `json:"capacity"`
	Vertex   int32   `json:"-"`
	Occupied int     `json:"-"`
}

func Select(places []osmload.Place) []Facility {
	var out []Facility
	for _, p := range places {
		kind, ok := kindOf(p)
		if !ok || p.Name == "" {
			continue
		}
		out = append(out, Facility{
			ID: len(out), Kind: kind, Name: p.Name, Lat: p.Point.Lat, Lon: p.Point.Lon, Capacity: capacityOf(kind),
		})
	}
	return out
}

func kindOf(p osmload.Place) (Kind, bool) {
	switch {
	case p.Amenity == "hospital" && (p.IsArea || p.Emergency == "yes"):
		return Hospital, true
	case p.Amenity == "school" && p.IsArea:
		return Camp, true
	}
	return "", false
}

func capacityOf(k Kind) int {
	if k == Hospital {
		return hospitalCapacity
	}
	return campCapacity
}
