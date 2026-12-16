// Tests for serving the scenario and fleet-size reports written by cmd/scenario.

package api_test

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
)

func reportServer(t *testing.T, files map[string]string) http.Handler {
	t.Helper()
	deps := testDeps(t)
	deps.ReportDir = t.TempDir()
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(deps.ReportDir, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return api.New(deps)
}

func TestReportReturnsSettingsColumnsAndRows(t *testing.T) {
	s := reportServer(t, map[string]string{"fleet.csv": "# seed=1 method=lp\nscenario,boats\nreplay-2022,5\nreplay-2022,40\n"})
	var rep api.ReportResponse

	code := get(t, s, "/api/reports/fleet", &rep)

	want := api.ReportResponse{
		Settings: []string{"seed=1 method=lp"},
		Columns:  []string{"scenario", "boats"},
		Rows:     [][]string{{"replay-2022", "5"}, {"replay-2022", "40"}},
	}
	if code != http.StatusOK || !reflect.DeepEqual(rep, want) {
		t.Errorf("GET /api/reports/fleet = %d %+v, want 200 %+v", code, rep, want)
	}
}

func TestReportErrors(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want int
	}{
		{"unknown report", "/api/reports/passwords", http.StatusNotFound},
		{"path outside the report directory", "/api/reports/..%2Fgo.mod", http.StatusNotFound},
		{"report not generated yet", "/api/reports/scenarios", http.StatusNotFound},
		{"malformed csv", "/api/reports/fleet", http.StatusInternalServerError},
	}
	s := reportServer(t, map[string]string{"fleet.csv": "a,b\n\"unclosed\n"})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code := get(t, s, tt.url, nil); code != tt.want {
				t.Errorf("GET %s = %d, want %d", tt.url, code, tt.want)
			}
		})
	}
}
