// Tests for the call endpoints on the hand-made test graph (vertex 0 at 24.85, 67.00).

package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/sorting"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

func postCall(t *testing.T, s http.Handler, body string) (int, triage.Call) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/calls", strings.NewReader(body)))
	var call triage.Call
	if rec.Code == http.StatusCreated {
		decodeInto(t, rec.Body.String(), &call)
	}
	return rec.Code, call
}

func TestAddCallSnapsToARoadAndScoresIt(t *testing.T) {
	deps := testDeps(t)

	code, call := postCall(t, api.New(deps), `{"lat":24.8501,"lon":67.0001,"people":3,"medical":true,"depthCM":60}`)

	if code != http.StatusCreated || call.ID != 1 || call.Lat != 24.85 || call.Lon != 67.00 || call.Score != 5+1.8+4 {
		t.Errorf("= %d %+v, want call 1 snapped to 24.85,67.00 with score 10.8", code, call)
	}
	if !call.CreatedAt.Equal(deps.Engine.SimTime()) {
		t.Errorf("createdAt = %v, want the scenario clock %v", call.CreatedAt, deps.Engine.SimTime())
	}
}

func TestAddCallRejectsBadBodies(t *testing.T) {
	tests := []struct{ name, body string }{
		{"far from any road", `{"lat":25.5,"lon":67.0,"people":3}`},
		{"latitude out of range", `{"lat":124.85,"lon":67.0,"people":3}`},
		{"nobody to rescue", `{"lat":24.85,"lon":67.0,"people":0}`},
		{"unknown field", `{"lat":24.85,"lon":67.0,"people":3,"priority":1}`},
		{"not JSON", `people=3`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := postCall(t, api.New(testDeps(t)), tt.body); code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", code)
			}
		})
	}
}

func TestCallsListInTriageOrderWithEverySort(t *testing.T) {
	for _, name := range sorting.Names() {
		t.Run(name, func(t *testing.T) {
			s := api.New(testDeps(t))
			postCall(t, s, `{"lat":24.85,"lon":67.0,"people":1}`)
			postCall(t, s, `{"lat":24.85,"lon":67.0,"people":2,"medical":true}`)
			postCall(t, s, `{"lat":24.85,"lon":67.0,"people":1}`)
			var body api.CallsResponse

			code := get(t, s, "/api/calls?sort="+name, &body)

			if code != http.StatusOK || body.Sort != name || !slices.Equal(callIDs(body.Calls), []int{2, 1, 3}) {
				t.Errorf("= %d %s %v, want calls 2, 1, 3", code, body.Sort, callIDs(body.Calls))
			}
		})
	}
}

func callIDs(calls []triage.Call) []int {
	ids := make([]int, len(calls))
	for i, c := range calls {
		ids[i] = c.ID
	}
	return ids
}

func TestCallsRejectsUnknownSort(t *testing.T) {
	if code := get(t, api.New(testDeps(t)), "/api/calls?sort=bogo", nil); code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", code)
	}
}

func TestAddCallIsAnnouncedOnTheEventStream(t *testing.T) {
	s := api.New(testDeps(t))
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	stream := openStream(t, srv)

	postCall(t, s, `{"lat":24.85,"lon":67.0,"people":1}`)

	if got := readEvent(t, stream); !strings.HasPrefix(got, "event: call\n") || !strings.Contains(got, `"id":1`) {
		t.Errorf("event = %q, want call 1", got)
	}
}

func decodeInto(t *testing.T, body string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(body), into); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
}
