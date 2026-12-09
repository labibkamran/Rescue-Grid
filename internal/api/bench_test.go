// Tests for GET /api/bench/latest: a results file in cmd/bench's layout, a missing file, and a malformed one.

package api_test

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
)

func benchServer(t *testing.T, contents string) http.Handler {
	t.Helper()
	deps := testDeps(t)
	deps.BenchFile = filepath.Join(t.TempDir(), "results.csv")
	if contents != "" {
		if err := os.WriteFile(deps.BenchFile, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return api.New(deps)
}

func TestBenchServesTheEnvironmentAndRows(t *testing.T) {
	s := benchServer(t, "# cpu: test\n# go: go1.25\n"+
		"algorithm,n,m,median_ns,theory,ratio,expected_slope,measured_slope\n"+
		"sort/merge,1000,0,141016,n log n,14.15,1,1.068\n"+
		"dispatch/lp,5,0,188913,measured,,,4.506\n")
	var body api.BenchResponse

	code := get(t, s, "/api/bench/latest", &body)

	ratio, one, slope, lpSlope := 14.15, 1.0, 1.068, 4.506
	want := api.BenchResponse{
		Environment: []string{"cpu: test", "go: go1.25"},
		Rows: []api.BenchRow{
			{Algorithm: "sort/merge", N: 1000, MedianNs: 141016, Theory: "n log n", Ratio: &ratio, ExpectedSlope: &one, MeasuredSlope: &slope},
			{Algorithm: "dispatch/lp", N: 5, MedianNs: 188913, Theory: "measured", MeasuredSlope: &lpSlope},
		},
	}
	if code != http.StatusOK || !reflect.DeepEqual(body, want) {
		t.Errorf("= %d %+v, want %+v", code, body, want)
	}
}

func TestBenchStatus(t *testing.T) {
	tests := []struct {
		name, contents string
		want           int
	}{
		{"missing file", "", http.StatusNotFound},
		{"wrong header", "algo,n\nsort,1\n", http.StatusInternalServerError},
		{"bad number", "algorithm,n,m,median_ns,theory,ratio,expected_slope,measured_slope\nsort,ten,0,1,n,,,\n", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code := get(t, benchServer(t, tt.contents), "/api/bench/latest", nil); code != tt.want {
				t.Errorf("status = %d, want %d", code, tt.want)
			}
		})
	}
}
