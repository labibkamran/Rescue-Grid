// Tests for GET /api/route/trace on testDeps: 0 -> 1 takes 90 s and 1 -> 2 takes 600 s.

package api_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

type stepAt struct {
	kind   route.StepKind
	vertex int32
	key    float64
	heap   int
}

func stepsAt(steps []api.TraceStep) []stepAt {
	out := []stepAt{}
	for _, s := range steps {
		out = append(out, stepAt{s.Kind, s.Vertex, s.Key, s.HeapSize})
	}
	return out
}

func TestTraceReturnsTheSearchStepByStep(t *testing.T) {
	var body api.TraceResponse

	code := get(t, api.New(testDeps(t)), "/api/route/trace?from=24.85,67.00&to=24.90,67.05&algo=dijkstra", &body)

	want := []stepAt{
		{route.StepExtract, 0, 0, 0}, {route.StepImprove, 1, 90, 1}, {route.StepExtract, 1, 90, 0},
		{route.StepImprove, 2, 690, 1}, {route.StepExtract, 2, 690, 0},
	}
	if code != http.StatusOK || !reflect.DeepEqual(stepsAt(body.Steps), want) || body.Truncated || body.Relaxed != 2 {
		t.Errorf("= %d, steps %v, truncated %v, relaxed %d; want %v", code, stepsAt(body.Steps), body.Truncated, body.Relaxed, want)
	}
	if body.Steps[4].Lat != 24.90 || body.TravelTimeSec != 690 || body.Algo != "dijkstra" {
		t.Errorf("last step at %v, travel %v, algo %q; want vertex 2 at 24.90, 690 s, dijkstra",
			body.Steps[4].Lat, body.TravelTimeSec, body.Algo)
	}
}

func TestTraceRunsALT(t *testing.T) {
	var body api.TraceResponse

	code := get(t, api.New(testDeps(t)), "/api/route/trace?from=24.85,67.00&to=24.90,67.05&algo=alt", &body)

	if code != http.StatusOK || body.Algo != "alt" || body.TravelTimeSec != 690 || len(body.Steps) == 0 {
		t.Errorf("= %d, algo %q, travel %v, %d steps; want 200, alt, 690 s and recorded steps",
			code, body.Algo, body.TravelTimeSec, len(body.Steps))
	}
}

func TestTraceCutAtMaxStepsKeepsTheWholeRoute(t *testing.T) {
	var body api.TraceResponse

	get(t, api.New(testDeps(t)), "/api/route/trace?from=24.85,67.00&to=24.90,67.05&maxSteps=2", &body)

	if len(body.Steps) != 2 || !body.Truncated || body.TravelTimeSec != 690 || body.Algo != "astar" {
		t.Errorf("%d steps, truncated %v, %v s by %q; want 2 steps, truncated, 690 s by astar",
			len(body.Steps), body.Truncated, body.TravelTimeSec, body.Algo)
	}
}

func TestTraceRejectsBadMaxSteps(t *testing.T) {
	for _, maxSteps := range []string{"0", "-5", "many", "200001"} {
		code := get(t, api.New(testDeps(t)), "/api/route/trace?from=24.85,67.00&to=24.90,67.05&maxSteps="+maxSteps, nil)
		if code != http.StatusBadRequest {
			t.Errorf("maxSteps=%s: status %d, want 400", maxSteps, code)
		}
	}
}
