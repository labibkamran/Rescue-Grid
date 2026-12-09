// Tests for the greedy baselines, including the case the project document warns about: the most urgent call takes
// the only unit a later call could use.

package dispatch_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

var inf = math.Inf(1)

type pair struct{ unit, call, facility int }

func pairs(as []dispatch.Assignment) []pair {
	out := []pair{}
	for _, a := range as {
		out = append(out, pair{a.UnitID, a.CallID, a.FacilityID})
	}
	return out
}

func twoUnitsTwoCalls() dispatch.Input {
	return dispatch.Input{
		Units:          []dispatch.Unit{{ID: 10, Kind: "boat"}, {ID: 11, Kind: "ambulance"}},
		Calls:          []triage.Call{{ID: 1, Score: 9, People: 2}, {ID: 2, Score: 5, People: 2}},
		Facilities:     []dispatch.Facility{{ID: 100, Capacity: 50}},
		UnitToCall:     [][]float64{{60, 300}, {120, inf}},
		CallToFacility: [][]float64{{200}, {400}},
	}
}

func TestGreedyNearestTakesTheOnlyBoatForTheFirstCall(t *testing.T) {
	got := dispatch.GreedyNearest(twoUnitsTwoCalls(), dispatch.DefaultWeights())

	if want := []pair{{10, 1, 100}}; !reflect.DeepEqual(pairs(got), want) {
		t.Errorf("greedy = %v, want only call 1 served, by the boat, leaving call 2 without a unit", pairs(got))
	}
}

func TestGreedyNearestRespectsFacilityRoom(t *testing.T) {
	in := dispatch.Input{
		Units:          []dispatch.Unit{{ID: 10}, {ID: 11}},
		Calls:          []triage.Call{{ID: 1, Score: 9, People: 30}, {ID: 2, Score: 5, People: 30}},
		Facilities:     []dispatch.Facility{{ID: 100, Capacity: 40}, {ID: 101, Capacity: 40}},
		UnitToCall:     [][]float64{{60, 60}, {90, 90}},
		CallToFacility: [][]float64{{100, 500}, {100, 500}},
	}

	got := dispatch.GreedyNearest(in, dispatch.DefaultWeights())

	if want := []pair{{10, 1, 100}, {11, 2, 101}}; !reflect.DeepEqual(pairs(got), want) {
		t.Errorf("greedy = %v, want call 2 sent to the farther facility once the nearer is full", pairs(got))
	}
}

func TestObjectiveScoresAssignments(t *testing.T) {
	in := twoUnitsTwoCalls()

	got := dispatch.Objective(in, dispatch.DefaultWeights(), dispatch.GreedyNearest(in, dispatch.DefaultWeights()))

	if want := 600*9 - 60 - 200.0; got != want {
		t.Errorf("objective = %v, want %v", got, want)
	}
}

func TestFirstFitDecreasing(t *testing.T) {
	got := dispatch.FirstFitDecreasing([]int{5, 7, 3, 8, 2, 12}, 10)

	if want := [][]int{{3, 4}, {1, 2}, {0}}; !reflect.DeepEqual(got, want) {
		t.Errorf("boats = %v, want 8+2, 7+3, 5 (group 12 too large for any boat)", got)
	}
}
