// Package pq implements the binary heaps the engine runs on, written from scratch (Week 5): an indexed min-heap for
// Dijkstra, A* and Prim, and an indexed max-priority queue for call triage. Imports only the standard library.
//
// MinHeap holds items identified by dense ids 0..n-1 (road vertices). A position array maps each id to its heap
// slot, which makes DecreaseKey O(log n) instead of a linear search; this is exactly the structure the Week 7
// running-time analysis of Dijkstra assumes: one MakeHeap, V ExtractMin and up to E DecreaseKey, so
// O((V + E) log V). Push, PopMin and DecreaseKey are O(log n); Build is the O(n) bottom-up construction.
package pq

const absent = -1

type MinHeap struct {
	items []int32
	keys  []float64
	pos   []int32
}

func NewMinHeap(capacity int) *MinHeap {
	pos := make([]int32, capacity)
	for i := range pos {
		pos[i] = absent
	}
	return &MinHeap{items: make([]int32, 0, 64), keys: make([]float64, capacity), pos: pos}
}

func (h *MinHeap) Len() int { return len(h.items) }

func (h *MinHeap) Contains(id int32) bool { return h.pos[id] != absent }

func (h *MinHeap) Key(id int32) float64 { return h.keys[id] }

func (h *MinHeap) Push(id int32, key float64) {
	h.keys[id] = key
	h.pos[id] = int32(len(h.items))
	h.items = append(h.items, id)
	h.siftUp(len(h.items) - 1)
}

func (h *MinHeap) DecreaseKey(id int32, key float64) {
	h.keys[id] = key
	h.siftUp(int(h.pos[id]))
}

func (h *MinHeap) PeekMin() (id int32, key float64) {
	return h.items[0], h.keys[h.items[0]]
}

func (h *MinHeap) PopMin() (id int32, key float64) {
	id = h.items[0]
	last := len(h.items) - 1
	h.swap(0, last)
	h.items = h.items[:last]
	h.pos[id] = absent
	if last > 0 {
		h.siftDown(0)
	}
	return id, h.keys[id]
}

func (h *MinHeap) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.keys[h.items[parent]] <= h.keys[h.items[i]] {
			return
		}
		h.swap(i, parent)
		i = parent
	}
}

func (h *MinHeap) siftDown(i int) {
	n := len(h.items)
	for {
		smallest, left, right := i, 2*i+1, 2*i+2
		if left < n && h.keys[h.items[left]] < h.keys[h.items[smallest]] {
			smallest = left
		}
		if right < n && h.keys[h.items[right]] < h.keys[h.items[smallest]] {
			smallest = right
		}
		if smallest == i {
			return
		}
		h.swap(i, smallest)
		i = smallest
	}
}

func (h *MinHeap) swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
	h.pos[h.items[i]] = int32(i)
	h.pos[h.items[j]] = int32(j)
}
