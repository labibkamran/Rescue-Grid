// Package sorting implements the six comparison sorts of Weeks 3 to 5 from scratch, all with the signature
// func(s []T, cmp func(a, b T) int) so they can be swapped and benchmarked on the same data (project document,
// section 8). cmp returns a negative number when a sorts before b, as in slices.SortFunc. Imports only the
// standard library.
//
// Bubble, selection and insertion sort are Θ(n²) baselines for the benchmarks. Insertion sort is stable and runs in
// close to O(n) on nearly sorted input, such as calls that arrive roughly in order. Bubble sort stops after a pass
// without swaps, so it is also O(n) on sorted input; selection sort always does n²/2 comparisons and is not stable.
package sorting

func Bubble[T any](s []T, cmp func(a, b T) int) {
	for end := len(s) - 1; end > 0; end-- {
		swapped := false
		for i := 0; i < end; i++ {
			if cmp(s[i+1], s[i]) < 0 {
				s[i], s[i+1] = s[i+1], s[i]
				swapped = true
			}
		}
		if !swapped {
			return
		}
	}
}

func Selection[T any](s []T, cmp func(a, b T) int) {
	for i := range s {
		smallest := i
		for j := i + 1; j < len(s); j++ {
			if cmp(s[j], s[smallest]) < 0 {
				smallest = j
			}
		}
		s[i], s[smallest] = s[smallest], s[i]
	}
}

func Insertion[T any](s []T, cmp func(a, b T) int) {
	for i := 1; i < len(s); i++ {
		item := s[i]
		j := i
		for j > 0 && cmp(item, s[j-1]) < 0 {
			s[j] = s[j-1]
			j--
		}
		s[j] = item
	}
}
