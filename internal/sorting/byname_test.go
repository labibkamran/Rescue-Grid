// Tests for choosing a sort by name: every listed name sorts, and an unknown name is an error.

package sorting_test

import (
	"cmp"
	"slices"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/sorting"
)

func TestByNameReturnsAWorkingSortForEveryName(t *testing.T) {
	for _, name := range sorting.Names() {
		t.Run(name, func(t *testing.T) {
			sort, err := sorting.ByName[int](name)
			if err != nil {
				t.Fatal(err)
			}
			s := []int{5, 3, 9, 1, 3, 7}

			sort(s, cmp.Compare[int])

			if !slices.Equal(s, []int{1, 3, 3, 5, 7, 9}) {
				t.Errorf("%s sorted to %v", name, s)
			}
		})
	}
}

func TestByNameRejectsUnknownName(t *testing.T) {
	if _, err := sorting.ByName[int]("bogo"); err == nil {
		t.Error("ByName accepted bogo")
	}
}
