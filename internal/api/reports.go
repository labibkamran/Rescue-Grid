// GET /api/reports/{name} serves a report written by cmd/scenario for the scenario page: "scenarios" is the LP
// against greedy comparison (bench/scenarios.csv) and "fleet" the fleet-size sweep (bench/fleet.csv), both under
// Deps.ReportDir. Only those two names are served, so the path can never leave the directory. The file's # lines are
// the run's settings; the first CSV row names the columns and the rest are returned as strings for the page to read.
// A report not generated yet is a 404 that names the command.

package api

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var reports = map[string]struct{ file, command string }{
	"scenarios": {"scenarios.csv", "go run ./cmd/scenario"},
	"fleet":     {"fleet.csv", "go run ./cmd/scenario -sweep"},
}

type ReportResponse struct {
	Settings []string   `json:"settings"`
	Columns  []string   `json:"columns"`
	Rows     [][]string `json:"rows"`
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	report, ok := reports[r.PathValue("name")]
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("no report named %q", r.PathValue("name")))
		return
	}
	data, err := os.ReadFile(filepath.Join(s.deps.ReportDir, report.file))
	if errors.Is(err, fs.ErrNotExist) {
		writeError(w, http.StatusNotFound, fmt.Errorf("no %s yet (run: %s)", report.file, report.command))
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("read %s: %w", report.file, err))
		return
	}
	res, err := parseReport(string(data))
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("parse %s: %w", report.file, err))
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func parseReport(data string) (ReportResponse, error) {
	res := ReportResponse{Settings: []string{}, Rows: [][]string{}}
	var table strings.Builder
	for line := range strings.Lines(data) {
		if setting, ok := strings.CutPrefix(line, "# "); ok {
			res.Settings = append(res.Settings, strings.TrimSpace(setting))
		} else {
			table.WriteString(line)
		}
	}
	records, err := csv.NewReader(strings.NewReader(table.String())).ReadAll()
	if err != nil {
		return ReportResponse{}, err
	}
	if len(records) == 0 {
		return ReportResponse{}, errors.New("no header row")
	}
	res.Columns, res.Rows = records[0], append(res.Rows, records[1:]...)
	return res, nil
}
