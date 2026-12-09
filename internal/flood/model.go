// Model turns three-hour rain at the grid points into a Snapshot (project document, section 2; assumption A3).
// Each edge reads the rain at the grid point nearest its midpoint. An edge within a hotspot's radius follows that
// hotspot: dry below slowAtMM, a multiplier rising linearly from 1 to 10 between slowAtMM and closeAtMM (with an
// estimated water depth rising to 60 cm), and closed at closeAtMM or more. Every other edge gets a general wet-road
// slowdown of up to 1.5x at 30 mm, because traffic slows across the city in heavy rain. These figures are
// assumptions, not hydrology (out of scope); depth is for display only.
//
// NewModel precomputes the grid point and hotspot of every edge, so Snapshot is one O(E) pass per update.

package flood

import (
	"fmt"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

const (
	wetFullMM       = 30
	wetMaxFactor    = 1.5
	maxHotspotDepth = 60
	noHotspot       = -1
)

type Model struct {
	numEdges  int
	edgePoint []int32
	edgeHot   []int32
	hotspots  []Hotspot
	gridSize  int
}

func NewModel(g *graph.Graph, grid []geo.Point, hotspots []Hotspot) *Model {
	m := &Model{
		numEdges: g.NumEdges(), edgePoint: make([]int32, g.NumEdges()), edgeHot: make([]int32, g.NumEdges()),
		hotspots: hotspots, gridSize: len(grid),
	}
	lat, lon := make([]float64, len(hotspots)), make([]float64, len(hotspots))
	for i, h := range hotspots {
		lat[i], lon[i] = h.Point.Lat, h.Point.Lon
	}
	hotIndex := geo.NewIndex(lat, lon)
	maxRadiusM := 0.0
	for _, h := range hotspots {
		maxRadiusM = max(maxRadiusM, h.RadiusM)
	}
	for u := range int32(g.NumVertices()) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			v := g.Target[e]
			mid := geo.Point{Lat: (g.Lat[u] + g.Lat[v]) / 2, Lon: (g.Lon[u] + g.Lon[v]) / 2}
			m.edgePoint[e] = nearestGridPoint(grid, mid)
			m.edgeHot[e] = m.hotspotFor(hotIndex, mid, maxRadiusM)
		}
	}
	return m
}

func (m *Model) GridSize() int { return m.gridSize }

func (m *Model) HotspotEdges() int {
	count := 0
	for _, h := range m.edgeHot {
		if h != noHotspot {
			count++
		}
	}
	return count
}

func (m *Model) Snapshot(rain3h []float64, at time.Time) (*Snapshot, error) {
	if len(rain3h) != m.gridSize {
		return nil, fmt.Errorf("%w: %d rain values for %d grid points", ErrInvalidRain, len(rain3h), m.gridSize)
	}
	snap := &Snapshot{Multiplier: make([]float32, m.numEdges), DepthCM: make([]float32, m.numEdges), At: at}
	for e := range m.numEdges {
		rain := rain3h[m.edgePoint[e]]
		snap.Multiplier[e] = wetFactor(rain)
		if h := m.edgeHot[e]; h != noHotspot {
			m.applyHotspot(snap, e, m.hotspots[h], rain)
		}
	}
	return snap, nil
}

func (m *Model) applyHotspot(snap *Snapshot, e int, h Hotspot, rain float64) {
	if rain <= h.SlowAtMM {
		return
	}
	if rain >= h.CloseAtMM {
		snap.Multiplier[e], snap.DepthCM[e] = Closed(), maxHotspotDepth
		return
	}
	fraction := (rain - h.SlowAtMM) / (h.CloseAtMM - h.SlowAtMM)
	snap.Multiplier[e] = max(wetFactor(rain), float32(1+(MaxSlow-1)*fraction))
	snap.DepthCM[e] = float32(maxHotspotDepth * fraction)
}

func wetFactor(rain float64) float32 {
	return float32(1 + (wetMaxFactor-1)*min(rain, wetFullMM)/wetFullMM)
}

func (m *Model) hotspotFor(idx *geo.Index, mid geo.Point, maxRadiusM float64) int32 {
	h, distM, found := idx.NearestWithin(mid, maxRadiusM)
	if !found || distM > m.hotspots[h].RadiusM {
		return noHotspot
	}
	return h
}

func nearestGridPoint(grid []geo.Point, p geo.Point) int32 {
	best, bestM := int32(0), geo.HaversineM(grid[0], p)
	for i := 1; i < len(grid); i++ {
		if d := geo.HaversineM(grid[i], p); d < bestM {
			best, bestM = int32(i), d
		}
	}
	return best
}
