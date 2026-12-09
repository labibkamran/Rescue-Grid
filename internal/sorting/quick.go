// Quick is randomized quicksort: a uniformly random pivot gives expected O(n log n) comparisons on every input,
// including already sorted call lists, which are common because calls arrive roughly in order (Week 4). It is used
// where stability does not matter, such as ranking facilities by distance. QuickFixedPivot always takes the first
// element as pivot; it exists only so the benchmark can show the Θ(n²) worst case on sorted input.
//
// Both use Hoare's partition, which splits runs of equal keys evenly (Lomuto's goes quadratic on them), and recurse
// into the smaller side while looping on the larger, so the stack depth stays O(log n) even in the worst case.

package sorting

import "math/rand/v2"

func Quick[T any](s []T, cmp func(a, b T) int) {
	quickSort(s, cmp, rand.IntN)
}

func QuickFixedPivot[T any](s []T, cmp func(a, b T) int) {
	quickSort(s, cmp, func(int) int { return 0 })
}

func quickSort[T any](s []T, cmp func(a, b T) int, choosePivot func(n int) int) {
	for len(s) > 1 {
		p := choosePivot(len(s))
		s[0], s[p] = s[p], s[0]
		mid := hoarePartition(s, cmp)
		left, right := s[:mid+1], s[mid+1:]
		if len(left) < len(right) {
			quickSort(left, cmp, choosePivot)
			s = right
		} else {
			quickSort(right, cmp, choosePivot)
			s = left
		}
	}
}

func hoarePartition[T any](s []T, cmp func(a, b T) int) int {
	pivot := s[0]
	i, j := -1, len(s)
	for {
		i++
		for cmp(s[i], pivot) < 0 {
			i++
		}
		j--
		for cmp(s[j], pivot) > 0 {
			j--
		}
		if i >= j {
			return j
		}
		s[i], s[j] = s[j], s[i]
	}
}
