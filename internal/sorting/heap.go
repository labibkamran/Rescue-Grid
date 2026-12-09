// Heap is in-place heap sort: build a max-heap bottom-up in O(n), then repeatedly move the maximum to the end and
// sift the new root down, for O(n log n) in the worst case and O(1) extra space (Week 5). It applies the same
// sift-down as the triage queue in package pq, but on the slice itself; sharing code would force pq's id-keyed,
// position-tracked heap and this in-place one behind a common abstraction that fits neither (AGENTS.md section 5).
// Heap sort is not stable.

package sorting

func Heap[T any](s []T, cmp func(a, b T) int) {
	for i := len(s)/2 - 1; i >= 0; i-- {
		siftDown(s, i, cmp)
	}
	for end := len(s) - 1; end > 0; end-- {
		s[0], s[end] = s[end], s[0]
		siftDown(s[:end], 0, cmp)
	}
}

func siftDown[T any](s []T, i int, cmp func(a, b T) int) {
	for {
		largest, left, right := i, 2*i+1, 2*i+2
		if left < len(s) && cmp(s[left], s[largest]) > 0 {
			largest = left
		}
		if right < len(s) && cmp(s[right], s[largest]) > 0 {
			largest = right
		}
		if largest == i {
			return
		}
		s[i], s[largest] = s[largest], s[i]
		i = largest
	}
}
