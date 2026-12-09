// GET /api/bench/latest serves the last benchmark run, bench/results.csv as written by cmd/bench, for the benchmark
// view (project document, API). The file's # lines describe the machine and come back as environment; each data row
// becomes one entry. Empty ratio or slope cells (no bound, or one size) come back as null. The file is read on every
// request: it is small and changes only when the suite is rerun. A missing file is a 404 that names the command.

package api

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
)

var benchColumns = []string{"algorithm", "n", "m", "median_ns", "theory", "ratio", "expected_slope", "measured_slope"}

type BenchRow struct {
	Algorithm     string   `json:"algorithm"`
	N             int      `json:"n"`
	M             int      `json:"m"`
	MedianNs      float64  `json:"medianNs"`
	Theory        string   `json:"theory"`
	Ratio         *float64 `json:"ratio"`
	ExpectedSlope *float64 `json:"expectedSlope"`
	MeasuredSlope *float64 `json:"measuredSlope"`
}

type BenchResponse struct {
	Environment []string   `json:"environment"`
	Rows        []BenchRow `json:"rows"`
}

func (s *Server) handleBench(w http.ResponseWriter, _ *http.Request) {
	data, err := os.ReadFile(s.deps.BenchFile)
	if errors.Is(err, fs.ErrNotExist) {
		writeError(w, http.StatusNotFound, errors.New("no benchmark results yet (run: go run ./cmd/bench)"))
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("read benchmark results: %w", err))
		return
	}
	res, err := parseBench(string(data))
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("parse benchmark results: %w", err))
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func parseBench(data string) (BenchResponse, error) {
	res := BenchResponse{Environment: []string{}, Rows: []BenchRow{}}
	var table strings.Builder
	for line := range strings.Lines(data) {
		if env, ok := strings.CutPrefix(line, "# "); ok {
			res.Environment = append(res.Environment, strings.TrimSpace(env))
		} else {
			table.WriteString(line)
		}
	}
	records, err := csv.NewReader(strings.NewReader(table.String())).ReadAll()
	if err != nil {
		return BenchResponse{}, err
	}
	if len(records) == 0 || !slices.Equal(records[0], benchColumns) {
		return BenchResponse{}, fmt.Errorf("header must be %v", benchColumns)
	}
	for i, rec := range records[1:] {
		row, err := benchRow(rec)
		if err != nil {
			return BenchResponse{}, fmt.Errorf("row %d: %w", i+1, err)
		}
		res.Rows = append(res.Rows, row)
	}
	return res, nil
}

func benchRow(rec []string) (BenchRow, error) {
	n, errN := strconv.Atoi(rec[1])
	m, errM := strconv.Atoi(rec[2])
	median, errMedian := strconv.ParseFloat(rec[3], 64)
	ratio, errRatio := optionalFloat(rec[5])
	expected, errExpected := optionalFloat(rec[6])
	measured, errMeasured := optionalFloat(rec[7])
	if err := errors.Join(errN, errM, errMedian, errRatio, errExpected, errMeasured); err != nil {
		return BenchRow{}, err
	}
	return BenchRow{
		Algorithm: rec[0], N: n, M: m, MedianNs: median, Theory: rec[4],
		Ratio: ratio, ExpectedSlope: expected, MeasuredSlope: measured,
	}, nil
}

func optionalFloat(cell string) (*float64, error) {
	if cell == "" {
		return nil, nil
	}
	x, err := strconv.ParseFloat(cell, 64)
	if err != nil {
		return nil, err
	}
	return &x, nil
}
