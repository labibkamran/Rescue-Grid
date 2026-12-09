// GET /api/apsp shows the facility-to-facility travel-time matrix and proves the two APSP methods agree (project
// document, API: "Matrix, runtime, check that both agree"). It takes the corridor graph the background keeper built
// for the latest flood snapshot, runs both Floyd-Warshall and Johnson on it, reports each runtime and the largest
// difference between them, and returns the requested method's matrix restricted to facilities. Times are rounded to
// 0.1 s and an unreachable pair is -1, because JSON has no infinity. 503 means the first corridor build is not done.

package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/apsp"
)

const agreeTolerance = 1e-6

type APSPResponse struct {
	Algo             string      `json:"algo"`
	FloodVersion     uint64      `json:"floodVersion"`
	CorridorVertices int         `json:"corridorVertices"`
	CorridorEdges    int         `json:"corridorEdges"`
	FloydMs          float64     `json:"floydMs"`
	JohnsonMs        float64     `json:"johnsonMs"`
	Agree            bool        `json:"agree"`
	MaxDiffSec       float64     `json:"maxDiffSec"`
	Facilities       []int       `json:"facilities"`
	MatrixSec        [][]float64 `json:"matrixSec"`
}

func (s *Server) handleAPSP(w http.ResponseWriter, r *http.Request) {
	algo := r.URL.Query().Get("algo")
	if algo == "" {
		algo = "johnson"
	}
	if algo != "floyd" && algo != "johnson" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("algo must be floyd or johnson, got %q", algo))
		return
	}
	state := s.deps.Corridor.Current()
	if state == nil {
		writeError(w, http.StatusServiceUnavailable, errors.New("corridor matrix is still being built"))
		return
	}
	floyd, floydTime, errF := timed(apsp.FloydWarshall, state.Corridor.Graph)
	johnson, johnsonTime, errJ := timed(apsp.Johnson, state.Corridor.Graph)
	if err := errors.Join(errF, errJ); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	chosen := johnson
	if algo == "floyd" {
		chosen = floyd
	}
	maxDiff := maxDifference(floyd, johnson)
	ids, matrix := s.facilityMatrix(state.Corridor.Vertices, chosen)
	writeJSON(w, http.StatusOK, APSPResponse{
		Algo: algo, FloodVersion: state.FloodVersion,
		CorridorVertices: state.Corridor.Graph.NumVertices(), CorridorEdges: state.Corridor.Graph.NumEdges(),
		FloydMs: milliseconds(floydTime), JohnsonMs: milliseconds(johnsonTime),
		Agree: maxDiff <= agreeTolerance, MaxDiffSec: maxDiff, Facilities: ids, MatrixSec: matrix,
	})
}

func timed(solve func(*apsp.Digraph) (*apsp.Matrix, error), d *apsp.Digraph) (*apsp.Matrix, time.Duration, error) {
	start := time.Now()
	m, err := solve(d)
	return m, time.Since(start), err
}

func milliseconds(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func maxDifference(a, b *apsp.Matrix) float64 {
	worst := 0.0
	for i := range a.Dist {
		x, y := a.Dist[i], b.Dist[i]
		if math.IsInf(x, 1) != math.IsInf(y, 1) {
			return math.MaxFloat64
		}
		if !math.IsInf(x, 1) {
			worst = max(worst, math.Abs(x-y))
		}
	}
	return worst
}

func (s *Server) facilityMatrix(corridor []int32, m *apsp.Matrix) ([]int, [][]float64) {
	row := make(map[int32]int32, len(corridor))
	for i, v := range corridor {
		row[v] = int32(i)
	}
	var ids []int
	var rows []int32
	for _, f := range s.deps.Facilities {
		if i, ok := row[f.Vertex]; ok {
			ids, rows = append(ids, f.ID), append(rows, i)
		}
	}
	matrix := make([][]float64, len(rows))
	for a, i := range rows {
		matrix[a] = make([]float64, len(rows))
		for b, j := range rows {
			matrix[a][b] = roundedSeconds(m.At(i, j))
		}
	}
	return ids, matrix
}

func roundedSeconds(sec float64) float64 {
	if math.IsInf(sec, 1) {
		return -1
	}
	return math.Round(sec*10) / 10
}
