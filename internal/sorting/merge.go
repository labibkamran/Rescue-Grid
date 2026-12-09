// Merge is top-down merge sort: T(n) = 2T(n/2) + Θ(n) = Θ(n log n) in every case (Week 2 recurrence, solved in the
// report). It is stable because the merge takes from the left half on ties, which is why it ranks the operator's
// call list: two calls with the same score keep arrival order. One scratch buffer of n elements is allocated up
// front and reused by every merge.

package sorting

func Merge[T any](s []T, cmp func(a, b T) int) {
	if len(s) < 2 {
		return
	}
	scratch := make([]T, len(s))
	mergeSort(s, scratch, cmp)
}

func mergeSort[T any](s, scratch []T, cmp func(a, b T) int) {
	if len(s) < 2 {
		return
	}
	mid := len(s) / 2
	mergeSort(s[:mid], scratch[:mid], cmp)
	mergeSort(s[mid:], scratch[mid:], cmp)
	copy(scratch, s)
	left, right := scratch[:mid], scratch[mid:len(s)]
	i, j := 0, 0
	for k := range s {
		if j >= len(right) || (i < len(left) && cmp(right[j], left[i]) >= 0) {
			s[k] = left[i]
			i++
		} else {
			s[k] = right[j]
			j++
		}
	}
}
