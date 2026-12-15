// Tests for the triage MaxQueue, including a model-based random test, the O(n) Rebuild and the step trace.

package pq_test

import (
	"cmp"
	"math/rand/v2"
	"reflect"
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

func TestTraceReportsInsertsExtractsAndEverySwap(t *testing.T) {
	q := pq.NewMaxQueue()
	var steps []pq.HeapStep
	q.SetTrace(func(s pq.HeapStep) { steps = append(steps, s) })

	mustInsert(t, q, 1, 3)
	mustInsert(t, q, 2, 1)
	mustInsert(t, q, 3, 4)
	q.ExtractMax()

	want := []pq.HeapStep{
		{Op: pq.OpInsert, I: 0, J: 0, ID: 1, Slots: []pq.HeapSlot{{1, 3}}},
		{Op: pq.OpInsert, I: 1, J: 1, ID: 2, Slots: []pq.HeapSlot{{1, 3}, {2, 1}}},
		{Op: pq.OpInsert, I: 2, J: 2, ID: 3, Slots: []pq.HeapSlot{{1, 3}, {2, 1}, {3, 4}}},
		{Op: pq.OpSiftUp, I: 2, J: 0, ID: 3, Slots: []pq.HeapSlot{{3, 4}, {2, 1}, {1, 3}}},
		{Op: pq.OpExtract, I: 0, J: 2, ID: 3, Slots: []pq.HeapSlot{{1, 3}, {2, 1}}},
	}
	if !reflect.DeepEqual(steps, want) {
		t.Errorf("steps =\n%+v\nwant\n%+v", steps, want)
	}
}

func TestTraceReportsSiftDownAfterAnExtract(t *testing.T) {
	q := pq.NewMaxQueue()
	mustInsert(t, q, 1, 9)
	mustInsert(t, q, 2, 7)
	mustInsert(t, q, 3, 5)
	mustInsert(t, q, 4, 1)
	var steps []pq.HeapStep
	q.SetTrace(func(s pq.HeapStep) { steps = append(steps, s) })

	q.ExtractMax()

	want := []pq.HeapStep{
		{Op: pq.OpExtract, I: 0, J: 3, ID: 1, Slots: []pq.HeapSlot{{4, 1}, {2, 7}, {3, 5}}},
		{Op: pq.OpSiftDown, I: 0, J: 1, ID: 4, Slots: []pq.HeapSlot{{2, 7}, {4, 1}, {3, 5}}},
	}
	if !reflect.DeepEqual(steps, want) {
		t.Errorf("steps =\n%+v\nwant\n%+v", steps, want)
	}
}

func mustInsert(t *testing.T, q *pq.MaxQueue, id int, key float64) {
	t.Helper()
	if err := q.Insert(id, key); err != nil {
		t.Fatal(err)
	}
}
