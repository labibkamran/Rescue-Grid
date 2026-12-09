// MaxQueue is the triage queue: calls keyed by urgency score, most urgent first (project document, section 7).
// Call ids grow without bound, so positions live in a map instead of a dense array. Insert, ExtractMax and
// IncreaseKey are O(log n). Rebuild replaces every key at once with the Week 5 bottom-up BuildHeap in O(n), which
// beats n IncreaseKey calls when aging raises all scores on a tick. Equal keys pop in ascending id order, i.e.
// earlier calls first, so the order is deterministic.

package pq

import "fmt"

type MaxQueue struct {
	ids  []int
	keys map[int]float64
	pos  map[int]int
}

func NewMaxQueue() *MaxQueue {
	return &MaxQueue{keys: make(map[int]float64), pos: make(map[int]int)}
}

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
		i = first
	}
}

func (q *MaxQueue) swap(i, j int) {
	q.ids[i], q.ids[j] = q.ids[j], q.ids[i]
	q.pos[q.ids[i]] = i
	q.pos[q.ids[j]] = j
}
