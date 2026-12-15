// MaxQueue is the triage queue: calls keyed by urgency score, most urgent first (project document, section 7).
// Call ids grow without bound, so positions live in a map instead of a dense array. Insert, ExtractMax and
// IncreaseKey are O(log n). Rebuild replaces every key at once with the Week 5 bottom-up BuildHeap in O(n), which
// beats n IncreaseKey calls when aging raises all scores on a tick. Equal keys pop in ascending id order, i.e.
// earlier calls first, so the order is deterministic.
//
// SetTrace makes the queue report every change to its slots, for the visualizer: an insert (the new id appended at
// the last slot), each sift-up and sift-down swap, and an extract (the root swapped with the last slot and cut off).
// Each step carries a copy of the slots after it; with no trace set the queue copies nothing.

package pq

import "fmt"

type MaxQueue struct {
	ids   []int
	keys  map[int]float64
	pos   map[int]int
	trace func(HeapStep)
}

type HeapOp string

const (
	OpInsert   HeapOp = "insert"
	OpSiftUp   HeapOp = "sift_up"
	OpExtract  HeapOp = "extract"
	OpSiftDown HeapOp = "sift_down"
)

type HeapSlot struct {
	ID  int     `json:"id"`
	Key float64 `json:"key"`
}

type HeapStep struct {
	Op    HeapOp     `json:"op"`
	I     int        `json:"i"`
	J     int        `json:"j"`
	ID    int        `json:"id"`
	Slots []HeapSlot `json:"slots"`
}

func NewMaxQueue() *MaxQueue {
	return &MaxQueue{keys: make(map[int]float64), pos: make(map[int]int)}
}

func (q *MaxQueue) SetTrace(record func(HeapStep)) { q.trace = record }

func (q *MaxQueue) Len() int { return len(q.ids) }

func (q *MaxQueue) Contains(id int) bool { _, ok := q.pos[id]; return ok }

func (q *MaxQueue) Key(id int) float64 { return q.keys[id] }

func (q *MaxQueue) Insert(id int, key float64) error {
	if q.Contains(id) {
		return fmt.Errorf("insert id %d: already queued", id)
	}
	q.keys[id] = key
	q.pos[id] = len(q.ids)
	q.ids = append(q.ids, id)
	q.record(OpInsert, len(q.ids)-1, len(q.ids)-1, id)
	q.siftUp(len(q.ids) - 1)
	return nil
}

func (q *MaxQueue) IncreaseKey(id int, key float64) error {
	i, ok := q.pos[id]
	if !ok || key < q.keys[id] {
		return fmt.Errorf("increase key of id %d to %v: not queued or key would decrease", id, key)
	}
	q.keys[id] = key
	q.siftUp(i)
	return nil
}

func (q *MaxQueue) PeekMax() (id int, key float64) {
	return q.ids[0], q.keys[q.ids[0]]
}

func (q *MaxQueue) ExtractMax() (id int, key float64) {
	id, key = q.ids[0], q.keys[q.ids[0]]
	last := len(q.ids) - 1
	q.swap(0, last)
	q.ids = q.ids[:last]
	q.record(OpExtract, 0, last, id)
	delete(q.pos, id)
	delete(q.keys, id)
	if last > 0 {
		q.siftDown(0)
	}
	return id, key
}

func (q *MaxQueue) Rebuild(keys map[int]float64) {
	q.ids = q.ids[:0]
	q.keys = make(map[int]float64, len(keys))
	q.pos = make(map[int]int, len(keys))
	for id, key := range keys {
		q.keys[id] = key
		q.pos[id] = len(q.ids)
		q.ids = append(q.ids, id)
	}
	for i := len(q.ids)/2 - 1; i >= 0; i-- {
		q.siftDown(i)
	}
}

func (q *MaxQueue) before(i, j int) bool {
	a, b := q.ids[i], q.ids[j]
	if q.keys[a] != q.keys[b] {
		return q.keys[a] > q.keys[b]
	}
	return a < b
}

func (q *MaxQueue) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !q.before(i, parent) {
			return
		}
		q.swap(i, parent)
		q.record(OpSiftUp, i, parent, q.ids[parent])
		i = parent
	}
}

func (q *MaxQueue) siftDown(i int) {
	n := len(q.ids)
	for {
		first, left, right := i, 2*i+1, 2*i+2
		if left < n && q.before(left, first) {
			first = left
		}
		if right < n && q.before(right, first) {
			first = right
		}
		if first == i {
			return
		}
		q.swap(i, first)
		q.record(OpSiftDown, i, first, q.ids[first])
		i = first
	}
}

func (q *MaxQueue) swap(i, j int) {
	q.ids[i], q.ids[j] = q.ids[j], q.ids[i]
	q.pos[q.ids[i]] = i
	q.pos[q.ids[j]] = j
}

func (q *MaxQueue) record(op HeapOp, i, j, id int) {
	if q.trace == nil {
		return
	}
	slots := make([]HeapSlot, len(q.ids))
	for k, slotID := range q.ids {
		slots[k] = HeapSlot{ID: slotID, Key: q.keys[slotID]}
	}
	q.trace(HeapStep{Op: op, I: i, J: j, ID: id, Slots: slots})
}
