// Tests for GET and POST /api/flood/mode. testDeps holds one replay, "2022".

package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
)

func postMode(t *testing.T, s http.Handler, body string) (int, api.FloodModeResponse) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/flood/mode", strings.NewReader(body)))
	var resp api.FloodModeResponse
	if rec.Code == http.StatusOK {
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode: %v", err)
		}
	}
	return rec.Code, resp
}

func TestFloodModeStartsDryAndListsReplays(t *testing.T) {
	var body api.FloodModeResponse

	code := get(t, api.New(testDeps(t)), "/api/flood/mode", &body)

	if code != http.StatusOK || body.Mode != sim.Dry || !slices.Equal(body.Replays, []string{"2022"}) {
		t.Errorf("= %d %+v, want dry with replay 2022", code, body)
	}
}

func TestSetFloodMode(t *testing.T) {
	tests := []struct {
		name, body string
		want       sim.Mode
	}{
		{"replay", `{"mode":"replay","replay":"2022"}`, sim.Replay},
		{"storm", `{"mode":"storm","peakMMPerHour":40}`, sim.Storm},
		{"live", `{"mode":"live"}`, sim.Live},
		{"dry", `{"mode":"dry"}`, sim.Dry},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, resp := postMode(t, api.New(testDeps(t)), tt.body)

			if code != http.StatusOK || resp.Mode != tt.want {
				t.Errorf("= %d %+v, want 200 in mode %s", code, resp, tt.want)
			}
		})
	}
}

func TestSetFloodModeRejectsBadBodies(t *testing.T) {
	tests := []struct{ name, body string }{
		{"not JSON", `mode=dry`},
		{"unknown mode", `{"mode":"tsunami"}`},
		{"unknown field", `{"mode":"dry","speed":3}`},
		{"unknown replay", `{"mode":"replay","replay":"1999"}`},
		{"storm peak out of range", `{"mode":"storm","peakMMPerHour":900}`},
		{"oversized body", `{"mode":"dry","replay":"` + strings.Repeat("x", 5000) + `"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := postMode(t, api.New(testDeps(t)), tt.body); code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", code)
			}
		})
	}
}
