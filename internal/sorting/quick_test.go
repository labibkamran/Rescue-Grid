// Checks the Week 4 claim behind the two pivot rules by counting comparisons on already sorted input: a fixed first
// pivot degrades to about n²/2, a random pivot stays near the expected 1.39 n log₂ n.

package sorting_test

import (
	"cmp"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/sorting"
)

func comparisonsOnSorted(sort func([]int, func(a, b int) int), n int) int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	count := 0
	sort(s, func(a, b int) int { count++; return cmp.Compare(a, b) })
	return count
}

func TestPivotRuleDecidesComplexityOnSortedInput(t *testing.T) {
	const n = 4000

	fixed := comparisonsOnSorted(sorting.QuickFixedPivot[int], n)
	random := comparisonsOnSorted(sorting.Quick[int], n)

	t.Logf("n=%d comparisons: fixed pivot %d, random pivot %d", n, fixed, random)
	if fixed < n*n/4 {
		t.Errorf("fixed pivot used %d comparisons, want Θ(n²) ≥ %d", fixed, n*n/4)
	}
	if random > 4*n*12 {
		t.Errorf("random pivot used %d comparisons, want O(n log n) ≤ %d", random, 4*n*12)
	}
}
