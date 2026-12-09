// Index answers nearest-point queries with a uniform grid of 0.005 degree cells (about 555 m by 505 m at Karachi's
// latitude). A query scans square rings of cells around the query cell; once a candidate at distance d is found it
// keeps going only while an unscanned ring could still hold something closer, i.e. while (ring-1) * smallest cell
// side < d. With road vertices spread over the city, a query touches a handful of cells instead of all 200,000
// points. The search also stops once a ring encloses every occupied cell, so an empty or distant query ends quickly.
// NearestWithin also stops at the first ring beyond a distance limit; for sparse points (97 flood hotspots) it is
// what keeps a query from scanning out to the far edge of the city. The stop rule assumes cells are small relative
// to Earth's curvature, which holds for a city extract.

package geo

import "math"

const (
	cellDeg      = 0.005
	metresPerDeg = earthRadiusM * math.Pi / 180
	minCellSideM = cellDeg * metresPerDeg * 0.5
)

type cell struct{ x, y int32 }

type Index struct {
	lat, lon []float64
	cells    map[cell][]int32
	low      cell
	high     cell
}

func NewIndex(lat, lon []float64) *Index {
	idx := &Index{lat: lat, lon: lon, cells: make(map[cell][]int32)}
	for i := range lat {
		c := cellOf(Point{Lat: lat[i], Lon: lon[i]})
		idx.cells[c] = append(idx.cells[c], int32(i))
		if i == 0 {
			idx.low, idx.high = c, c
		}
		idx.low = cell{min(idx.low.x, c.x), min(idx.low.y, c.y)}
		idx.high = cell{max(idx.high.x, c.x), max(idx.high.y, c.y)}
	}
	return idx
}

func (idx *Index) Nearest(p Point) (id int32, distM float64, found bool) {
	return idx.NearestWithin(p, math.Inf(1))
}

func (idx *Index) NearestWithin(p Point, maxDistM float64) (id int32, distM float64, found bool) {
	center := cellOf(p)
	id, distM = -1, math.Inf(1)
	lastRing := idx.ringsToCover(center)
	for ring := int32(0); ring <= lastRing; ring++ {
		if float64(ring-1)*minCellSideM > min(distM, maxDistM) {
			break
		}
		for _, c := range ringCells(center, ring) {
			for _, i := range idx.cells[c] {
				if d := HaversineM(p, Point{Lat: idx.lat[i], Lon: idx.lon[i]}); d < distM && d <= maxDistM {
					id, distM, found = i, d, true
				}
			}
		}
	}
	return id, distM, found
}

func (idx *Index) ringsToCover(center cell) int32 {
	if len(idx.cells) == 0 {
		return -1
	}
	dx := max(abs(center.x-idx.low.x), abs(center.x-idx.high.x))
	dy := max(abs(center.y-idx.low.y), abs(center.y-idx.high.y))
	return max(dx, dy)
}

func abs(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func cellOf(p Point) cell {
	return cell{x: int32(math.Floor(p.Lon / cellDeg)), y: int32(math.Floor(p.Lat / cellDeg))}
}

func ringCells(center cell, ring int32) []cell {
	if ring == 0 {
		return []cell{center}
	}
	cells := make([]cell, 0, 8*ring)
	for d := -ring; d <= ring; d++ {
		cells = append(cells,
			cell{center.x + d, center.y - ring}, cell{center.x + d, center.y + ring})
	}
	for d := -ring + 1; d <= ring-1; d++ {
		cells = append(cells,
			cell{center.x - ring, center.y + d}, cell{center.x + ring, center.y + d})
	}
	return cells
}
