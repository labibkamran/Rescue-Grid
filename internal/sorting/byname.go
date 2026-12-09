// ByName picks one of the six sorts by name, so the API (GET /api/calls?sort=...) and the benchmark CLI can swap
// algorithms on the same data (project document, section 8). Go has no generic map values, so the lookup is a
// switch inside a generic function; Names lists the accepted names for error messages and the UI.

package sorting

import "fmt"

func Names() []string {
	return []string{"merge", "quick", "heap", "insertion", "selection", "bubble"}
}

func ByName[T any](name string) (func(s []T, cmp func(a, b T) int), error) {
	switch name {
	case "merge":
		return Merge[T], nil
	case "quick":
		return Quick[T], nil
	case "heap":
		return Heap[T], nil
	case "insertion":
		return Insertion[T], nil
	case "selection":
		return Selection[T], nil
	case "bubble":
		return Bubble[T], nil
	}
	return nil, fmt.Errorf("sort must be one of %v, got %q", Names(), name)
}
