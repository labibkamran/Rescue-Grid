// Snap attaches each facility to its nearest road vertex. A facility farther than maxDistM from every vertex lies
// outside the routable network (for example on a fragment dropped with the small components) and is left out and
// counted, rather than attached to a far-away road that would make its travel times fiction. IDs are kept as they
// are, so they stay stable across graph rebuilds.

package facility

import "github.com/labibkamran/Rescue-Grid/internal/geo"

func Snap(fs []Facility, idx *geo.Index, maxDistM float64) (snapped []Facility, dropped int) {
	for _, f := range fs {
		v, distM, found := idx.Nearest(geo.Point{Lat: f.Lat, Lon: f.Lon})
		if !found || distM > maxDistM {
			dropped++
			continue
		}
		f.Vertex = v
		snapped = append(snapped, f)
	}
	return snapped, dropped
}
