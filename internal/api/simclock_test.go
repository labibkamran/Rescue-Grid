// Tests for GET /api/sim and POST /api/sim/start and /api/sim/stop. testDeps builds its engine stopped, with calls
// from seed 1 at no flood rate; no test runs the loop, so starting only changes the clock's state.

package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
)

func postSim(t *testing.T, s http.Handler, path, body string) (int, api.SimStatus) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	var status api.SimStatus
	if rec.Code == http.StatusOK {
		if err := json.NewDecoder(rec.Body).Decode(&status); err != nil {
			t.Fatalf("decode: %v", err)
		}
	}
	return rec.Code, status
}

func TestSimStatusStartsStopped(t *testing.T) {
	var status api.SimStatus

	code := get(t, api.New(testDeps(t)), "/api/sim", &status)

	if code != http.StatusOK || status.Running || status.Seed != 1 {
		t.Errorf("= %d %+v, want stopped with seed 1", code, status)
	}
}

func TestSimStartAppliesSeedSpeedAndCallRate(t *testing.T) {
	s := api.New(testDeps(t))

	code, status := postSim(t, s, "/api/sim/start", `{"seed":42,"tickSec":0.5,"floodCallsPerHour":60}`)

	if code != http.StatusOK || !status.Running || status.Seed != 42 || status.TickSec != 0.5 || status.FloodCallsPerHour != 60 {
		t.Errorf("= %d %+v, want running at 0.5 s per hour, seed 42, 60 flood calls an hour", code, status)
	}
}

func TestSimStartWithAnEmptyBodyResumesWithTheSameSettings(t *testing.T) {
	s := api.New(testDeps(t))
	postSim(t, s, "/api/sim/start", `{"seed":42,"tickSec":3}`)
	postSim(t, s, "/api/sim/stop", "")

	code, status := postSim(t, s, "/api/sim/start", "")

	if code != http.StatusOK || !status.Running || status.Seed != 42 || status.TickSec != 3 {
		t.Errorf("= %d %+v, want running again at 3 s per hour with seed 42", code, status)
	}
}

func TestSimStopPausesTheClock(t *testing.T) {
	s := api.New(testDeps(t))
	postSim(t, s, "/api/sim/start", `{"tickSec":1}`)

	code, status := postSim(t, s, "/api/sim/stop", "")

	if code != http.StatusOK || status.Running || status.TickSec != 1 {
		t.Errorf("= %d %+v, want stopped and the speed kept", code, status)
	}
}

func TestSimStartRejectsBadInput(t *testing.T) {
	tests := []struct{ name, body string }{
		{"tick too short", `{"tickSec":0.01}`},
		{"tick too long", `{"tickSec":7200}`},
		{"negative call rate", `{"tickSec":1,"floodCallsPerHour":-5}`},
		{"call rate too high", `{"tickSec":1,"floodCallsPerHour":1000}`},
		{"unknown field", `{"tickSec":1,"speed":2}`},
		{"malformed", `{"tickSec":`},
		{"negative seed", `{"tickSec":1,"seed":-1}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := api.New(testDeps(t))

			code, _ := postSim(t, s, "/api/sim/start", tt.body)

			var status api.SimStatus
			get(t, s, "/api/sim", &status)
			if code != http.StatusBadRequest || status.Running {
				t.Errorf("= %d, running %v; want 400 and the clock still stopped", code, status.Running)
			}
		})
	}
}
