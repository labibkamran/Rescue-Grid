// Model-based tests for MinHeap: random Push, DecreaseKey, Update, Remove and PopMin sequences are mirrored on a plain map, and the
// heap must agree with the model after every operation. The benchmark pushes and pops 100,000 keys, O(n log n).

package pq_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/pq"
)

func modelMin(model map[int32]float64) float64 {
	best := 0.0
	first := true
	for _, k := range model {
		if first || k < best {
			best, first = k, false
		}
	}
	return best
}

func TestMinHeapAgreesWithModelUnderRandomOperations(t *testing.T) {
	const n = 300
	rng := rand.New(rand.NewPCG(7, 11))
	h := pq.NewMinHeap(n)
	model := map[int32]float64{}

	for step := range 20_000 {
		id := int32(rng.IntN(n))
		switch op := rng.IntN(5); {
		case op == 0 && !h.Contains(id):
			key := rng.Float64() * 1000
			h.Push(id, key)
			model[id] = key
		case op == 1 && h.Contains(id):
			key := model[id] - rng.Float64()*100
			h.DecreaseKey(id, key)
			model[id] = key
		case op == 2 && h.Len() > 0:
			got, key := h.PopMin()
			if want := modelMin(model); key != want || model[got] != want {
				t.Fatalf("step %d: PopMin = (%d, %v), model minimum %v", step, got, key, want)
			}
			delete(model, got)
		case op == 3 && h.Contains(id):
			key := rng.Float64() * 1000
			h.Update(id, key)
			model[id] = key
		case op == 4 && h.Contains(id):
			h.Remove(id)
			delete(model, id)
		}
		if h.Len() != len(model) {
			t.Fatalf("step %d: Len = %d, model has %d", step, h.Len(), len(model))
		}
	}
}

func TestMinHeapPopsInSortedOrder(t *testing.T) {
	keys := []float64{5, 3, 9, 1, 1, 7, 0.5, 12, 3}
	h := pq.NewMinHeap(len(keys))
	for id, k := range keys {
		h.Push(int32(id), k)
	}

	var got []float64
	for h.Len() > 0 {
		_, k := h.PopMin()
		got = append(got, k)
	}

	want := slices.Clone(keys)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("pop order = %v, want %v", got, want)
	}
}

func TestMinHeapDecreaseKeyMovesItemToFront(t *testing.T) {
	h := pq.NewMinHeap(4)
	h.Push(0, 10)
	h.Push(1, 20)
	h.Push(2, 30)

	h.DecreaseKey(2, 5)
	id, key := h.PeekMin()

	if id != 2 || key != 5 || h.Key(2) != 5 {
		t.Errorf("PeekMin = (%d, %v), want (2, 5)", id, key)
	}
}

func TestMinHeapUpdateCanRaiseTheMinimumBehindOthers(t *testing.T) {
	h := pq.NewMinHeap(3)
	h.Push(0, 1)
	h.Push(1, 2)
	h.Push(2, 3)

	h.Update(0, 10)
	id, key := h.PeekMin()

	if id != 1 || key != 2 || h.Key(0) != 10 {
		t.Errorf("PeekMin = (%d, %v), want (1, 2)", id, key)
	}
}

func TestMinHeapRemoveDropsOnlyThatItem(t *testing.T) {
	h := pq.NewMinHeap(3)
	h.Push(0, 1)
	h.Push(1, 2)
	h.Push(2, 3)

	h.Remove(0)
	id, key := h.PeekMin()

	if h.Contains(0) || h.Len() != 2 || id != 1 || key != 2 {
		t.Errorf("after Remove(0): Contains = %v, Len = %d, PeekMin = (%d, %v)", h.Contains(0), h.Len(), id, key)
	}
}

func TestMinHeapForgetsPoppedItems(t *testing.T) {
	h := pq.NewMinHeap(2)
	h.Push(1, 4)

	h.PopMin()

	if h.Contains(1) || h.Len() != 0 {
		t.Error("popped item still reported as contained")
	}
}

func BenchmarkMinHeapPushThenPopAll(b *testing.B) {
	const n = 100_000
	keys := make([]float64, n)
	rng := rand.New(rand.NewPCG(3, 4))
	for i := range keys {
		keys[i] = rng.Float64()
	}
	for b.Loop() {
		h := pq.NewMinHeap(n)
		for id, k := range keys {
			h.Push(int32(id), k)
		}
		for h.Len() > 0 {
			h.PopMin()
		}
	}
}
