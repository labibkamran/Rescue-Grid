// Tests for the urgency score and the weights file.

package triage_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

var t0 = time.Date(2022, 7, 24, 14, 0, 0, 0, time.UTC)

func TestScoreFollowsTheDocumentFormula(t *testing.T) {
	tests := []struct {
		name  string
		call  triage.Call
		after time.Duration
		want  float64
	}{
		{"one dry person", triage.Call{People: 1}, 0, 2},
		{"medical, 60 cm, 3 people", triage.Call{People: 3, Medical: true, DepthCM: 60}, 0, 5 + 1.8 + 4},
		{"waited 30 minutes", triage.Call{People: 1}, 30 * time.Minute, 2 + 3},
		{"clock behind the call counts no wait", triage.Call{People: 1}, -time.Hour, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.call.CreatedAt = t0

			got := triage.DefaultWeights().Score(tt.call, t0.Add(tt.after))

			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("score = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReadWeights(t *testing.T) {
	tests := []struct {
		name, body string
		ok         bool
	}{
		{"document defaults", `{"medical":5,"depthPerM":3,"people":2,"waitPerMinute":0.1}`, true},
		{"negative weight", `{"medical":-5,"depthPerM":3,"people":2,"waitPerMinute":0.1}`, false},
		{"unknown field", `{"medical":5,"severity":1}`, false},
		{"not JSON", `medical=5`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := triage.ReadWeights(strings.NewReader(tt.body))

			if (err == nil) != tt.ok {
				t.Errorf("err = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}
