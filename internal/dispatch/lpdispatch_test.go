// Tests for LP dispatch: it beats greedy where greedy is myopic, respects capacity, and on tiny random scenarios
// (3 units, 4 calls, 2 facilities) reaches the best objective found by enumerating every assignment (project
// document, Testing: "Simplex vs brute force"). The benchmark times LP and greedy at the document's size: 30 units,
// 60 calls and 20 facilities. Program is checked to be the model the first solve uses.

package dispatch_test

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/lp"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

func TestLPServesBothCallsWhereGreedyServesOne(t *testing.T) {
	in, w := twoUnitsTwoCalls(), dispatch.DefaultWeights()

	res, err := dispatch.LP(in, w)

	if err != nil {
		t.Fatal(err)
	}
	if want := []pair{{11, 1, 100}, {10, 2, 100}}; !reflect.DeepEqual(pairs(res.Assignments), want) {
		t.Errorf("lp = %v, want the ambulance on call 1 and the boat on call 2", pairs(res.Assignments))
	}
	if greedy := dispatch.Objective(in, w, dispatch.GreedyNearest(in, w)); res.Objective != 7380 || greedy >= res.Objective {
		t.Errorf("lp objective %v, greedy %v; want 7380 and greedy below it", res.Objective, greedy)
	}
}

func TestProgramIsTheModelOfTheFirstSolveWithNamedVariables(t *testing.T) {
	in, w := twoUnitsTwoCalls(), dispatch.DefaultWeights()

	problem, names := dispatch.Program(in, w)
	sol, err := lp.Solve(problem)

	wantNames := []string{"x u10 c1", "x u11 c1", "x u10 c2", "y c1 f100", "y c2 f100"}
	if !reflect.DeepEqual(names, wantNames) || len(problem.Objective) != len(names) {
		t.Errorf("names = %v for %d variables, want %v", names, len(problem.Objective), wantNames)
	}
	if err != nil || sol.Status != lp.Optimal || math.Abs(sol.Value-7380) > 1e-6 {
		t.Errorf("solve = %v %v value %v, want LP's optimum 7380", err, sol.Status, sol.Value)
	}
}

func TestLPSkipsCallsWithNoReachableUnitOrRoom(t *testing.T) {
	in := dispatch.Input{
		Units:          []dispatch.Unit{{ID: 10}},
		Calls:          []triage.Call{{ID: 1, Score: 9, People: 80}, {ID: 2, Score: 5, People: 2}},
		Facilities:     []dispatch.Facility{{ID: 100, Capacity: 50}},
		UnitToCall:     [][]float64{{60, 60}},
		CallToFacility: [][]float64{{100}, {100}},
	}

	res, err := dispatch.LP(in, dispatch.DefaultWeights())

	if err != nil || !reflect.DeepEqual(pairs(res.Assignments), []pair{{10, 2, 100}}) {
		t.Errorf("= %v %v, want only call 2: call 1's 80 people fit no facility", err, pairs(res.Assignments))
	}
}

func TestLPRoundsAFractionalOptimumAndSolvesAgain(t *testing.T) {
	in := dispatch.Input{
		Units:          []dispatch.Unit{{ID: 10}, {ID: 11}, {ID: 12}},
		Calls:          []triage.Call{{ID: 1, Score: 9, People: 6}, {ID: 2, Score: 8, People: 6}, {ID: 3, Score: 2, People: 4}},
		Facilities:     []dispatch.Facility{{ID: 100, Capacity: 10}},
		UnitToCall:     [][]float64{{60, inf, inf}, {inf, 60, inf}, {inf, inf, 60}},
		CallToFacility: [][]float64{{100}, {100}, {100}},
	}

	res, err := dispatch.LP(in, dispatch.DefaultWeights())

	if err != nil || !reflect.DeepEqual(pairs(res.Assignments), []pair{{10, 1, 100}, {12, 3, 100}}) {
		t.Errorf("= %v %v, want calls 1 and 3: the LP sends 4/6 of call 2, rounding drops it", err, pairs(res.Assignments))
	}
	if res.Solves != 2 {
		t.Errorf("solves = %d, want 2: one fractional solve, one after fixing call 1", res.Solves)
	}
}

func TestLPMatchesBruteForceOnTinyScenarios(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 9))
	w := dispatch.DefaultWeights()
	for trial := range 150 {
		in := randomScenario(rng)

		res, err := dispatch.LP(in, w)

		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if best := bestByEnumeration(in, w); math.Abs(res.Objective-best) > 1e-6 {
			t.Fatalf("trial %d: lp objective %v, enumeration %v\n%+v", trial, res.Objective, best, in)
		}
	}
}

func randomScenario(rng *rand.Rand) dispatch.Input {
	in := dispatch.Input{Facilities: []dispatch.Facility{{ID: 100, Capacity: 30}, {ID: 101, Capacity: 30}}}
	for u := range 3 {
		in.Units = append(in.Units, dispatch.Unit{ID: 10 + u})
	}
	for c := range 4 {
		in.Calls = append(in.Calls, triage.Call{ID: c + 1, Score: float64(2 + rng.IntN(10)), People: 1 + rng.IntN(8)})
		in.CallToFacility = append(in.CallToFacility, []float64{float64(rng.IntN(900)), float64(rng.IntN(900))})
	}
	for range 3 {
		row := make([]float64, 4)
		for c := range row {
			row[c] = float64(rng.IntN(1800))
			if rng.IntN(4) == 0 {
				row[c] = math.Inf(1)
			}
		}
		in.UnitToCall = append(in.UnitToCall, row)
	}
	return in
}

func bestByEnumeration(in dispatch.Input, w dispatch.Weights) float64 {
	best := 0.0
	usedUnit := make([]bool, len(in.Units))
	room := []int{in.Facilities[0].Capacity, in.Facilities[1].Capacity}
	var walk func(c int, total float64)
	walk = func(c int, total float64) {
		if c == len(in.Calls) {
			best = max(best, total)
			return
		}
		walk(c+1, total)
		for u := range in.Units {
			for f := range in.Facilities {
				if usedUnit[u] || math.IsInf(in.UnitToCall[u][c], 1) || room[f] < in.Calls[c].People {
					continue
				}
				usedUnit[u], room[f] = true, room[f]-in.Calls[c].People
				walk(c+1, total+w.Alpha*in.Calls[c].Score-in.UnitToCall[u][c]-w.Beta*in.CallToFacility[c][f])
				usedUnit[u], room[f] = false, room[f]+in.Calls[c].People
			}
		}
	}
	walk(0, 0)
	return best
}

func sizedScenario(rng *rand.Rand, units, calls, facilities int) dispatch.Input {
	in := dispatch.Input{}
	for f := range facilities {
		in.Facilities = append(in.Facilities, dispatch.Facility{ID: 100 + f, Capacity: 20 + rng.IntN(60)})
	}
	for u := range units {
		in.Units = append(in.Units, dispatch.Unit{ID: 10 + u})
		in.UnitToCall = append(in.UnitToCall, randomTimes(rng, calls, 1800))
	}
	for c := range calls {
		in.Calls = append(in.Calls, triage.Call{ID: c + 1, Score: float64(2 + rng.IntN(15)), People: 1 + rng.IntN(10)})
		in.CallToFacility = append(in.CallToFacility, randomTimes(rng, facilities, 1200))
	}
	return in
}

func randomTimes(rng *rand.Rand, n int, maxSec int) []float64 {
	row := make([]float64, n)
	for i := range row {
		row[i] = float64(60 + rng.IntN(maxSec))
	}
	return row
}

func BenchmarkDispatchAtDocumentSize(b *testing.B) {
	in, w := sizedScenario(rand.New(rand.NewPCG(11, 12)), 30, 60, 20), dispatch.DefaultWeights()
	b.Run("lp", func(b *testing.B) {
		for b.Loop() {
			if _, err := dispatch.LP(in, w); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("greedy", func(b *testing.B) {
		for b.Loop() {
			dispatch.GreedyNearest(in, w)
		}
	})
}
