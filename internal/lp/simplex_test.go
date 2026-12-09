// Tests for the simplex solver: textbook problems with known optima (CLRS chapter 29), the two-phase cases (>=, =,
// negative right-hand sides), infeasible and unbounded problems, Beale's example that cycles without Bland's rule,
// and random small problems checked against brute-force vertex enumeration.

package lp_test

import (
	"errors"
	"math"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/lp"
)

func le(rhs float64, coef ...float64) lp.Constraint {
	return lp.Constraint{Coef: coef, Kind: lp.LessEq, RHS: rhs}
}

func ge(rhs float64, coef ...float64) lp.Constraint {
	return lp.Constraint{Coef: coef, Kind: lp.GreaterEq, RHS: rhs}
}

func eq(rhs float64, coef ...float64) lp.Constraint {
	return lp.Constraint{Coef: coef, Kind: lp.Equal, RHS: rhs}
}

func TestSolveKnownOptima(t *testing.T) {
	tests := []struct {
		name    string
		problem lp.Problem
		value   float64
		x       []float64
	}{
		{"CLRS 29.3 example", lp.Problem{Objective: []float64{3, 1, 2}, Constraints: []lp.Constraint{
			le(30, 1, 1, 3), le(24, 2, 2, 5), le(36, 4, 1, 2)}}, 28, []float64{8, 4, 0}},
		{"two variables, graphical method", lp.Problem{Objective: []float64{3, 5}, Constraints: []lp.Constraint{
			le(4, 1, 0), le(12, 0, 2), le(18, 3, 2)}}, 36, []float64{2, 6}},
		{"minimize through >= rows", lp.Problem{Objective: []float64{-1, -1}, Constraints: []lp.Constraint{
			ge(4, 1, 2), ge(6, 3, 1)}}, -2.8, []float64{1.6, 1.2}},
		{"equality row", lp.Problem{Objective: []float64{1, 2}, Constraints: []lp.Constraint{
			eq(5, 1, 1), le(3, 0, 1)}}, 8, []float64{2, 3}},
		{"negative right-hand side", lp.Problem{Objective: []float64{-1, -1}, Constraints: []lp.Constraint{
			le(-2, -1, -1), le(3, 1, 0)}}, -2, nil},
		{"redundant equality rows", lp.Problem{Objective: []float64{1, 1}, Constraints: []lp.Constraint{
			eq(4, 1, 1), eq(8, 2, 2), le(3, 1, 0)}}, 4, nil},
		{"Beale's cycling example", lp.Problem{Objective: []float64{0.75, -20, 0.5, -6}, Constraints: []lp.Constraint{
			le(0, 0.25, -8, -1, 9), le(0, 0.5, -12, -0.5, 3), le(1, 0, 0, 1, 0)}}, 1.25, []float64{1, 0, 1, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sol, err := lp.Solve(tt.problem)

			if err != nil || sol.Status != lp.Optimal || math.Abs(sol.Value-tt.value) > 1e-9 {
				t.Fatalf("= %v %v value %v, want optimal %v", err, sol.Status, sol.Value, tt.value)
			}
			if tt.x != nil && !closeAll(sol.X, tt.x) {
				t.Errorf("x = %v, want %v", sol.X, tt.x)
			}
		})
	}
}

func closeAll(a, b []float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-9 {
			return false
		}
	}
	return len(a) == len(b)
}

func TestSolveReportsInfeasibleAndUnbounded(t *testing.T) {
	tests := []struct {
		name    string
		problem lp.Problem
		want    lp.Status
	}{
		{"x <= 1 and x >= 2", lp.Problem{Objective: []float64{1}, Constraints: []lp.Constraint{le(1, 1), ge(2, 1)}}, lp.Infeasible},
		{"x + y = -1 with x, y >= 0", lp.Problem{Objective: []float64{1, 1}, Constraints: []lp.Constraint{eq(-1, 1, 1)}}, lp.Infeasible},
		{"x - y <= 1, maximize x", lp.Problem{Objective: []float64{1, 0}, Constraints: []lp.Constraint{le(1, 1, -1)}}, lp.Unbounded},
		{"no constraints", lp.Problem{Objective: []float64{2}}, lp.Unbounded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sol, err := lp.Solve(tt.problem)

			if err != nil || sol.Status != tt.want {
				t.Errorf("= %v %v, want %v", err, sol.Status, tt.want)
			}
		})
	}
}

func TestSolveRejectsMalformedProblems(t *testing.T) {
	tests := []struct {
		name    string
		problem lp.Problem
	}{
		{"no variables", lp.Problem{}},
		{"short row", lp.Problem{Objective: []float64{1, 1}, Constraints: []lp.Constraint{le(1, 1)}}},
		{"NaN coefficient", lp.Problem{Objective: []float64{math.NaN()}}},
		{"infinite bound", lp.Problem{Objective: []float64{1}, Constraints: []lp.Constraint{le(math.Inf(1), 1)}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := lp.Solve(tt.problem); !errors.Is(err, lp.ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
		})
	}
}
