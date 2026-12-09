// Tests for the triage queue: order by score, arrival order on ties, aging, and both aging paths (IncreaseKey for a
// few changed scores, bottom-up rebuild for many) against a brute-force ranking.

package triage_test

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

func mustAdd(t *testing.T, q *triage.Queue, c triage.Call, now time.Time) triage.Call {
	t.Helper()
	added, err := q.Add(c, now)
	if err != nil {
		t.Fatal(err)
	}
	return added
}

func ids(calls []triage.Call) []int {
	out := make([]int, len(calls))
	for i, c := range calls {
		out[i] = c.ID
	}
	return out
}

func TestTakeReturnsMostUrgentFirstAndTiesByArrival(t *testing.T) {
	q := triage.NewQueue(triage.DefaultWeights())
	mustAdd(t, q, triage.Call{People: 1, CreatedAt: t0}, t0)
	mustAdd(t, q, triage.Call{People: 2, Medical: true, CreatedAt: t0}, t0)
	mustAdd(t, q, triage.Call{People: 1, CreatedAt: t0}, t0)
	mustAdd(t, q, triage.Call{People: 8, DepthCM: 50, CreatedAt: t0}, t0)

	got := q.Take(3)

	if !slices.Equal(ids(got), []int{2, 4, 1}) || q.Len() != 1 {
		t.Errorf("took %v leaving %d, want 2 (8.17), 4 (7.84), then 1 ahead of its twin 3", ids(got), q.Len())
	}
}

func TestReturnPutsAnUnservedCallBackWithItsIDAndScore(t *testing.T) {
	q := triage.NewQueue(triage.DefaultWeights())
	mustAdd(t, q, triage.Call{People: 1, CreatedAt: t0}, t0)
	mustAdd(t, q, triage.Call{People: 2, Medical: true, CreatedAt: t0}, t0)
	batch := q.Take(2)

	err := q.Return(batch[1:])

	if got := q.Take(2); err != nil || len(got) != 1 || got[0] != batch[1] {
		t.Errorf("after return took %+v (err %v), want exactly %+v", got, err, batch[1])
	}
}

func TestReturnRejectsACallStillWaiting(t *testing.T) {
	q := triage.NewQueue(triage.DefaultWeights())
	waiting := mustAdd(t, q, triage.Call{People: 1, CreatedAt: t0}, t0)

	if err := q.Return([]triage.Call{waiting}); err == nil || q.Len() != 1 {
		t.Errorf("return of a waiting call: err %v, len %d; want an error and one call", err, q.Len())
	}
}

func TestAgingLetsAnOldCallOvertakeANewerOne(t *testing.T) {
	q := triage.NewQueue(triage.DefaultWeights())
	mustAdd(t, q, triage.Call{People: 1, CreatedAt: t0}, t0)
	later := t0.Add(50 * time.Minute)
	mustAdd(t, q, triage.Call{People: 1, Medical: true, CreatedAt: later}, later)

	if err := q.Age(later.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if got := q.Take(1); got[0].ID != 1 || math.Abs(got[0].Score-7.1) > 1e-9 {
		t.Errorf("first = %+v, want call 1 aged to score 7.1 ahead of the 7-point medical call", got[0])
	}
}

func TestBothAgingPathsMatchBruteForceRanking(t *testing.T) {
	tests := []struct {
		name  string
		calls int
	}{
		{"two calls use IncreaseKey", 2},
		{"three hundred calls rebuild", 300},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, added := randomQueue(t, tt.calls)
			now := t0.Add(3 * time.Hour)

			if err := q.Age(now); err != nil {
				t.Fatal(err)
			}

			got := ids(q.Take(tt.calls))
			if want := bruteRanking(added, now); !slices.Equal(got, want) {
				t.Errorf("order = %v, want %v", got, want)
			}
		})
	}
}

func randomQueue(t *testing.T, n int) (*triage.Queue, []triage.Call) {
	t.Helper()
	rng := rand.New(rand.NewPCG(7, uint64(n)))
	q := triage.NewQueue(triage.DefaultWeights())
	var added []triage.Call
	for i := range n {
		at := t0.Add(time.Duration(i) * time.Minute)
		c := triage.Call{People: 1 + rng.IntN(10), Medical: rng.IntN(4) == 0, DepthCM: float64(rng.IntN(80)), CreatedAt: at}
		added = append(added, mustAdd(t, q, c, at))
	}
	return q, added
}

func bruteRanking(calls []triage.Call, now time.Time) []int {
	w := triage.DefaultWeights()
	ranked := slices.Clone(calls)
	slices.SortStableFunc(ranked, func(a, b triage.Call) int { return cmp.Compare(w.Score(b, now), w.Score(a, now)) })
	return ids(ranked)
}

func TestAddRejectsInvalidCalls(t *testing.T) {
	tests := []struct {
		name string
		call triage.Call
	}{
		{"nobody to rescue", triage.Call{People: 0}},
		{"implausible crowd", triage.Call{People: 100000}},
		{"negative depth", triage.Call{People: 1, DepthCM: -3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := triage.NewQueue(triage.DefaultWeights()).Add(tt.call, t0); err == nil {
				t.Error("Add accepted the call")
			}
		})
	}
}

func TestQueueIsSafeForConcurrentUse(t *testing.T) {
	q := triage.NewQueue(triage.DefaultWeights())
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100 {
				if _, err := q.Add(triage.Call{People: 2, CreatedAt: t0}, t0); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Go(func() {
		for range 50 {
			if err := q.Age(t0.Add(time.Minute)); err != nil {
				t.Error(err)
			}
		}
	})
	wg.Wait()

	if got := len(q.Take(1000)); got != 400 {
		t.Errorf("took %d calls, want all 400", got)
	}
}
