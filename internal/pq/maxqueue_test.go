// Tests for the triage MaxQueue, including a model-based random test and the O(n) Rebuild.

package pq_test

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/pq"
)

type entry struct {
	id  int
	key float64
}

func modelOrder(model map[int]float64) []entry {
	var es []entry
	for id, k := range model {
		es = append(es, entry{id, k})
	}
	slices.SortFunc(es, func(a, b entry) int {
		if c := cmp.Compare(b.key, a.key); c != 0 {
			return c
		}
		return cmp.Compare(a.id, b.id)
	})
	return es
}

func drain(q *pq.MaxQueue) []entry {
	var out []entry
	for q.Len() > 0 {
		id, k := q.ExtractMax()
		out = append(out, entry{id, k})
	}
	return out
}

func TestMaxQueueAgreesWithModelUnderRandomOperations(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 5))
	q := pq.NewMaxQueue()
	model := map[int]float64{}

	for step := range 20_000 {
		id := rng.IntN(200)
		switch op := rng.IntN(3); {
		case op == 0 && !q.Contains(id):
			key := float64(rng.IntN(50))
			if err := q.Insert(id, key); err != nil {
				t.Fatal(err)
			}
			model[id] = key
		case op == 1 && q.Contains(id):
			key := model[id] + float64(rng.IntN(10))
			if err := q.IncreaseKey(id, key); err != nil {
				t.Fatal(err)
			}
			model[id] = key
		case op == 2 && q.Len() > 0:
			gotID, gotKey := q.ExtractMax()
			if want := modelOrder(model)[0]; gotID != want.id || gotKey != want.key {
				t.Fatalf("step %d: ExtractMax = (%d, %v), want %+v", step, gotID, gotKey, want)
			}
			delete(model, gotID)
		}
	}
}

func TestMaxQueueBreaksTiesByEarlierID(t *testing.T) {
	q := pq.NewMaxQueue()
	for _, id := range []int{9, 4, 7, 1} {
		if err := q.Insert(id, 10); err != nil {
			t.Fatal(err)
		}
	}

	got := drain(q)

	want := []entry{{1, 10}, {4, 10}, {7, 10}, {9, 10}}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestMaxQueueRebuildReplacesAllKeys(t *testing.T) {
	q := pq.NewMaxQueue()
	for id := range 5 {
		if err := q.Insert(id, float64(id)); err != nil {
			t.Fatal(err)
		}
	}
	keys := map[int]float64{0: 50, 1: 10, 2: 30, 3: 40, 4: 20, 5: 60}

	q.Rebuild(keys)

	if got, want := drain(q), modelOrder(keys); !slices.Equal(got, want) {
		t.Errorf("after Rebuild order = %v, want %v", got, want)
	}
}

func TestMaxQueueRejectsInvalidUpdates(t *testing.T) {
	q := pq.NewMaxQueue()
	if err := q.Insert(1, 5); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		err  error
	}{
		{"duplicate insert", q.Insert(1, 9)},
		{"decrease through IncreaseKey", q.IncreaseKey(1, 2)},
		{"increase unknown id", q.IncreaseKey(42, 9)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err == nil {
				t.Error("expected an error")
			}
		})
	}
}
