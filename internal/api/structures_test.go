// Tests for the visualizer's data-structure demos: the triage heap demo replays inserts, sift-ups, extracts and
// sift-downs and serves the most urgent calls first; the simplex demo solves the fixed dispatch example in two phases
// to the optimum worked out by hand in its file: ambulance to the medical call, boat to the other, 6780.

package api_test

import (
	"cmp"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/pq"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

func heapOps(steps []pq.HeapStep) []pq.HeapOp {
	var ops []pq.HeapOp
	for _, s := range steps {
		if !slices.Contains(ops, s.Op) {
			ops = append(ops, s.Op)
		}
	}
	return ops
}

func extractedScores(resp api.HeapDemoResponse) []float64 {
	score := map[int]float64{}
	for _, c := range resp.Calls {
		score[c.ID] = c.Score
	}
	var scores []float64
	for _, s := range resp.Steps {
		if s.Op == pq.OpExtract {
			scores = append(scores, score[s.ID])
		}
	}
	return scores
}

func TestHeapDemoInsertsEveryCallAndServesHalfMostUrgentFirst(t *testing.T) {
	var resp api.HeapDemoResponse

	code := get(t, api.New(testDeps(t)), "/api/viz/heap?calls=12&seed=3", &resp)

	served := extractedScores(resp)
	last := resp.Steps[len(resp.Steps)-1]
	wantOps := []pq.HeapOp{pq.OpInsert, pq.OpSiftUp, pq.OpExtract, pq.OpSiftDown}
	if code != http.StatusOK || len(resp.Calls) != 12 || len(served) != 6 || len(last.Slots) != 6 {
		t.Fatalf("= %d, %d calls, %d served, %d left; want 12 calls, 6 served, 6 left", code, len(resp.Calls), len(served), len(last.Slots))
	}
	if !slices.IsSortedFunc(served, func(a, b float64) int { return cmp.Compare(b, a) }) || !reflect.DeepEqual(heapOps(resp.Steps), wantOps) {
		t.Errorf("served scores %v, ops %v; want descending scores and ops %v", served, heapOps(resp.Steps), wantOps)
	}
}

func TestHeapDemoIsReproducibleFromItsSeed(t *testing.T) {
	s := api.New(testDeps(t))
	var first, again, other api.HeapDemoResponse

	get(t, s, "/api/viz/heap?seed=5", &first)
	get(t, s, "/api/viz/heap?seed=5", &again)
	get(t, s, "/api/viz/heap?seed=6", &other)

	if !reflect.DeepEqual(first, again) || reflect.DeepEqual(first.Calls, other.Calls) {
		t.Error("seed 5 twice should give the same demo, and seed 6 a different one")
	}
}

func TestHeapDemoScoresCallsWithTheTriageFormula(t *testing.T) {
	var resp api.HeapDemoResponse

	get(t, api.New(testDeps(t)), "/api/viz/heap?calls=1", &resp)

	c := resp.Calls[0]
	if want := triage.DefaultWeights().Score(c, c.CreatedAt); c.Score < want-0.005 || c.Score > want+0.005 {
		t.Errorf("score = %v, want %v rounded to cents", c.Score, want)
	}
}

func TestHeapDemoRejectsBadParameters(t *testing.T) {
	for _, query := range []string{"calls=0", "calls=32", "calls=ten", "seed=-1"} {
		t.Run(query, func(t *testing.T) {
			if code := get(t, api.New(testDeps(t)), "/api/viz/heap?"+query, nil); code != http.StatusBadRequest {
				t.Errorf("= %d, want 400", code)
			}
		})
	}
}

func TestSimplexDemoSolvesTheExampleInTwoPhases(t *testing.T) {
	var resp api.SimplexDemoResponse

	code := get(t, api.New(testDeps(t)), "/api/viz/simplex", &resp)

	first, last := resp.Steps[0], resp.Steps[len(resp.Steps)-1]
	if code != http.StatusOK || resp.Status != "optimal" || resp.Value != 6780 || resp.Pivots < 1 {
		t.Fatalf("= %d %s %v after %d pivots, want optimal 6780", code, resp.Status, resp.Value, resp.Pivots)
	}
	if first.Phase != 1 || last.Phase != 2 || last.Enter != -1 || len(resp.Columns)+1 != len(first.Rows[0]) {
		t.Errorf("phases %d..%d, last enter %d, %d columns for rows of %d; want phase 1 to an optimal phase 2 and a name per column",
			first.Phase, last.Phase, last.Enter, len(resp.Columns), len(first.Rows[0]))
	}
}
