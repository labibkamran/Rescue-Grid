// Every sort is checked against slices.SortFunc on random, sorted, reversed, all-equal and empty inputs. Quadratic
// sorts get inputs up to 2,000 elements; O(n log n) sorts also get 100,000, the size the project document names.
// Stable sorts are additionally checked to keep equal keys in input order.

package sorting_test

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/sorting"
)

type algorithm struct {
	name string
	sort func([]int, func(a, b int) int)
	maxN int
}

var algorithms = []algorithm{
	{"bubble", sorting.Bubble[int], 2000},
	{"selection", sorting.Selection[int], 2000},
	{"insertion", sorting.Insertion[int], 2000},
	{"merge", sorting.Merge[int], 100_000},
	{"randomized quick", sorting.Quick[int], 100_000},
	{"fixed-pivot quick", sorting.QuickFixedPivot[int], 2000},
	{"heap", sorting.Heap[int], 100_000},
}

func inputs(n int) map[string][]int {
	rng := rand.New(rand.NewPCG(uint64(n), 99))
	random, sorted, reversed, equal := make([]int, n), make([]int, n), make([]int, n), make([]int, n)
	for i := range n {
		random[i], sorted[i], reversed[i], equal[i] = rng.IntN(n/2+1), i, n-i, 7
	}
	return map[string][]int{"random": random, "sorted": sorted, "reversed": reversed, "all equal": equal}
}

func TestSortsMatchStandardLibrary(t *testing.T) {
	for _, alg := range algorithms {
		for _, n := range []int{0, 1, 2, 17, alg.maxN} {
			for shape, in := range inputs(n) {
				got, want := slices.Clone(in), slices.Clone(in)
				slices.SortFunc(want, cmp.Compare[int])

				alg.sort(got, cmp.Compare[int])

				if !slices.Equal(got, want) {
					t.Errorf("%s on %s n=%d: output is not sorted like slices.SortFunc", alg.name, shape, n)
				}
			}
		}
	}
}

type record struct{ key, arrival int }

func TestStableSortsKeepArrivalOrderOfEqualKeys(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1))
	in := make([]record, 1000)
	for i := range in {
		in[i] = record{key: rng.IntN(10), arrival: i}
	}
	byKey := func(a, b record) int { return cmp.Compare(a.key, b.key) }
	want := slices.Clone(in)
	slices.SortStableFunc(want, byKey)
	stable := map[string]func([]record, func(a, b record) int){
		"bubble": sorting.Bubble[record], "insertion": sorting.Insertion[record], "merge": sorting.Merge[record],
	}

	for name, sort := range stable {
		got := slices.Clone(in)
		sort(got, byKey)
		if !slices.Equal(got, want) {
			t.Errorf("%s reordered equal keys", name)
		}
	}
}
