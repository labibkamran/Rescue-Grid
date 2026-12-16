// Tests for tracked routes and step events on the hand-made test graph (0 <-> 1 90 s, 1 -> 2 600 s). The test
// replay "2022" is one hour of 40 mm, which slows every road 1.5x.

package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
)

const trackQuery = "/api/routes?from=24.85,67.00&to=24.90,67.05"

func do(t *testing.T, s http.Handler, method, url string, into any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(method, url, nil))
	if into != nil && rec.Code < 300 {
		if err := json.NewDecoder(rec.Body).Decode(into); err != nil {
			t.Fatalf("decode %s %s: %v", method, url, err)
		}
	}
	return rec.Code
}

func TestTrackListAndUntrackRoute(t *testing.T) {
	s := api.New(testDeps(t))
	var created api.TrackedRoute
	var listed []api.TrackedRoute

	createCode := do(t, s, http.MethodPost, trackQuery+"&vehicle=ambulance", &created)
	listCode := get(t, s, "/api/routes", &listed)
	deleteCode := do(t, s, http.MethodDelete, "/api/routes/1", nil)
	deleteAgainCode := do(t, s, http.MethodDelete, "/api/routes/1", nil)

	if createCode != http.StatusCreated || created.ID != 1 || !created.Reachable || created.TravelTimeSec != 690 || created.LengthM != 7500 {
		t.Errorf("POST = %d %+v, want 201 route 1 of 690 s over 7500 m", createCode, created)
	}
	if listCode != http.StatusOK || len(listed) != 1 || listed[0].Vehicle != "ambulance" {
		t.Errorf("GET = %d %+v, want the one ambulance route", listCode, listed)
	}
	if deleteCode != http.StatusNoContent || deleteAgainCode != http.StatusNotFound {
		t.Errorf("DELETE twice = %d then %d, want 204 then 404", deleteCode, deleteAgainCode)
	}
}

func TestTrackUnreachableRouteEncodesWithoutPath(t *testing.T) {
	var created api.TrackedRoute

	code := do(t, api.New(testDeps(t)), http.MethodPost, "/api/routes?from=24.90,67.05&to=24.85,67.00", &created)

	if code != http.StatusCreated || created.Reachable || created.TravelTimeSec != 0 {
		t.Errorf("= %d %+v, want 201 with an unreachable route and no travel time", code, created)
	}
}

func TestTrackRejectsBadInput(t *testing.T) {
	tests := []struct{ name, method, url string }{
		{"unknown vehicle", http.MethodPost, trackQuery + "&vehicle=truck"},
		{"missing to", http.MethodPost, "/api/routes?from=24.85,67.00"},
		{"id not a number", http.MethodDelete, "/api/routes/first"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code := do(t, api.New(testDeps(t)), tt.method, tt.url, nil); code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", code)
			}
		})
	}
}

func TestPublishStepStreamsFloodThenTheRoundThenReroutedRoutes(t *testing.T) {
	deps := testDeps(t)
	s := api.New(deps)
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)
	do(t, s, http.MethodPost, trackQuery, nil)
	if err := deps.Driver.SetReplay("2022"); err != nil {
		t.Fatal(err)
	}
	result, err := deps.Engine.Step(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	s.PublishStep(result)

	if got := readEvent(t, stream); !strings.HasPrefix(got, "event: flood\n") || !strings.Contains(got, `"version":1`) {
		t.Errorf("first event = %q, want flood version 1", got)
	}
	if got := readEvent(t, stream); !strings.HasPrefix(got, "event: round\n") {
		t.Errorf("second event = %q, want the step's dispatch round", got)
	}
	if got := readEvent(t, stream); !strings.HasPrefix(got, "event: route\n") || !strings.Contains(got, `"travelTimeSec":1035`) {
		t.Errorf("third event = %q, want route 1 slowed to 1035 s", got)
	}
}
