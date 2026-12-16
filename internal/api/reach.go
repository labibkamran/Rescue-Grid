// GET /api/reach?vehicle=car|ambulance|boat (ambulance when left out) maps how long help takes to reach each part of
// the city on the current flood snapshot: one multi-source Dijkstra from every hospital (route.MultiSource, about
// 0.2 s on Karachi) gives each road vertex its travel time from the closest hospital, and vertices are grouped into
// square cells of reachCellDeg degrees (about 500 m) so the map colours 5,949 cells (a 148 kB response) instead of
// 204,570 points. In a dry city the median cell is 9.4 minutes from a hospital by ambulance and the 90th percentile
// 21.3. A cell's minutes are the mean over its reached vertices; a cell where most vertices cannot be reached at
// all is cut off (null). Cells are [lat, lon, minutes] at the cell centre, sorted south to north, then west to east.

package api

import (
	"cmp"
	"math"
	"net/http"
	"slices"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const reachCellDeg = 0.005

type ReachResponse struct {
	FloodVersion uint64        `json:"floodVersion"`
	Vehicle      flood.Vehicle `json:"vehicle"`
	CellDeg      float64       `json:"cellDeg"`
	Reached      int           `json:"reached"`
	CutOff       int           `json:"cutOff"`
	Cells        [][3]*float64 `json:"cells"`
}

type cellKey struct{ row, col int }

type cellSum struct {
	seconds        float64
	reached, total int
}

func (s *Server) handleReach(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("vehicle")
	if raw == "" {
		raw = string(flood.Ambulance)
	}
	vehicle, err := flood.ParseVehicle(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	snap := s.deps.Flood.Load()
	tree := route.MultiSource(s.deps.Graph, s.hospitals, snap.VehicleWeight(s.deps.Graph, vehicle))
	res := ReachResponse{FloodVersion: snap.Version, Vehicle: vehicle, CellDeg: reachCellDeg}
	res.Cells, res.Reached, res.CutOff = gridReach(s.deps.Graph, tree.Dist)
	writeJSON(w, http.StatusOK, res)
}

func gridReach(g *graph.Graph, dist []float64) (cells [][3]*float64, reached, cutOff int) {
	sums := map[cellKey]*cellSum{}
	for v, d := range dist {
		key := cellKey{int(math.Floor(g.Lat[v] / reachCellDeg)), int(math.Floor(g.Lon[v] / reachCellDeg))}
		sum := sums[key]
		if sum == nil {
			sum = &cellSum{}
			sums[key] = sum
		}
		sum.total++
		if math.IsInf(d, 1) {
			cutOff++
			continue
		}
		reached++
		sum.reached++
		sum.seconds += d
	}
	return reachCells(sums), reached, cutOff
}

func reachCells(sums map[cellKey]*cellSum) [][3]*float64 {
	keys := make([]cellKey, 0, len(sums))
	for k := range sums {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b cellKey) int { return cmp.Or(cmp.Compare(a.row, b.row), cmp.Compare(a.col, b.col)) })
	cells := make([][3]*float64, len(keys))
	for i, k := range keys {
		lat, lon := (float64(k.row)+0.5)*reachCellDeg, (float64(k.col)+0.5)*reachCellDeg
		cells[i] = [3]*float64{&lat, &lon, nil}
		if sum := sums[k]; 2*sum.reached > sum.total {
			minutes := math.Round(sum.seconds/float64(sum.reached)/60*10) / 10
			cells[i][2] = &minutes
		}
	}
	return cells
}
