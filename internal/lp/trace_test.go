// Tests for the pivot-by-pivot trace: it never changes the solution, it holds one step per pivot taken before the
// pivot, each pivot's entering column is basic in its leaving row on the next step, and phases and endings are
// marked.

package lp_test

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/lp"
)

func pivotSteps(trace *lp.Trace) int {
	n := 0
	for _, s := range trace.Steps {
		if s.Enter >= 0 && s.Leave >= 0 {
			n++
		}
	}
	return n
}

func pivotsLandAsRecorded(trace *lp.Trace) bool {
	for k, s := range trace.Steps[:len(trace.Steps)-1] {
		isPivot := s.Enter >= 0 && s.Leave >= 0
		if isPivot && (s.Basis[s.Leave] == s.Enter || trace.Steps[k+1].Basis[s.Leave] != s.Enter) {
			return false
		}
	}
	return true
}

func TestSolveTracedFindsTheSameSolutionAsSolve(t *testing.T) {
	rng := rand.New(rand.NewPCG(21, 4))
	for trial := range 200 {
		p := randomProblem(rng, 2+rng.IntN(3), 1+rng.IntN(4))

		plain, errPlain := lp.Solve(p)
		traced, _, errTraced := lp.SolveTraced(p)

		if !reflect.DeepEqual(plain, traced) || (errPlain == nil) != (errTraced == nil) {
			t.Fatalf("trial %d: Solve = %+v %v, SolveTraced = %+v %v", trial, plain, errPlain, traced, errTraced)
		}
	}
}

func TestTraceRecordsEveryPivotOnTheCLRSExample(t *testing.T) {
	p := lp.Problem{Objective: []float64{3, 1, 2}, Constraints: []lp.Constraint{le(30, 1, 1, 3), le(24, 2, 2, 5), le(36, 4, 1, 2)}}

	sol, trace, err := lp.SolveTraced(p)

	last := trace.Steps[len(trace.Steps)-1]
	if err != nil || pivotSteps(trace) != sol.Pivots || !pivotsLandAsRecorded(trace) {
		t.Fatalf("err %v, %d pivot steps for %d pivots, or a pivot did not land as recorded", err, pivotSteps(trace), sol.Pivots)
	}
	if last.Enter != -1 || last.Phase != 2 || math.Abs(last.Objective[len(last.Objective)-1]-28) > 1e-9 {
		t.Errorf("last step = %+v, want phase 2 at its optimum 28", last)
	}
	if trace.Vars != 3 || trace.Slacks != 3 || trace.Artificials != 0 || len(trace.Steps[0].Rows[0]) != 7 {
		t.Errorf("layout = %d vars, %d slacks, %d artificials; want 3, 3, 0 and rows of 7", trace.Vars, trace.Slacks, trace.Artificials)
	}
}

func TestTraceMarksBothPhases(t *testing.T) {
	p := lp.Problem{Objective: []float64{-1, -1}, Constraints: []lp.Constraint{ge(4, 1, 2), ge(6, 3, 1)}}

	_, trace, err := lp.SolveTraced(p)

	first, last := trace.Steps[0], trace.Steps[len(trace.Steps)-1]
	if err != nil || first.Phase != 1 || last.Phase != 2 || trace.Artificials != 2 || !pivotsLandAsRecorded(trace) {
		t.Errorf("err %v, phases %d..%d, %d artificials; want phase 1 then 2 with 2 artificials", err, first.Phase, last.Phase, trace.Artificials)
	}
}

func TestTraceEndsAnUnboundedProblemWithNoLeavingRow(t *testing.T) {
	p := lp.Problem{Objective: []float64{1, 1}, Constraints: []lp.Constraint{le(4, 1, -1)}}

	sol, trace, err := lp.SolveTraced(p)

	last := trace.Steps[len(trace.Steps)-1]
	if err != nil || sol.Status != lp.Unbounded || last.Enter < 0 || last.Leave != -1 {
		t.Errorf("= %v %v, last step enter %d leave %d; want unbounded with an entering column and no leaving row",
			err, sol.Status, last.Enter, last.Leave)
	}
}
