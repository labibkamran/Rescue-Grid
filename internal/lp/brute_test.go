// Simplex against brute-force vertex enumeration on random small problems (project document, Testing). Every
// variable is boxed to [0, 10], so a feasible region is a polytope and its optimum sits at a vertex: some choice of n
// constraints (or bounds x_j >= 0) holding with equality. The enumeration solves every such n by n system with
// Gaussian elimination and keeps the best feasible point; no feasible vertex means infeasible.

package lp_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/lp"
)

const box = 10

func randomProblem(rng *rand.Rand, n, m int) lp.Problem {
	p := lp.Problem{Objective: randomRow(rng, n)}
	for range m {
		kind := lp.Kind(rng.IntN(3))
		p.Constraints = append(p.Constraints, lp.Constraint{Coef: randomRow(rng, n), Kind: kind, RHS: float64(rng.IntN(21) - 5)})
	}
	for j := range n {
		row := make([]float64, n)
		row[j] = 1
		p.Constraints = append(p.Constraints, le(box, row...))
	}
	return p
}

func randomRow(rng *rand.Rand, n int) []float64 {
	row := make([]float64, n)
	for j := range row {
		row[j] = float64(rng.IntN(9) - 3)
	}
	return row
}

func bruteForce(p lp.Problem) (best float64, feasible bool) {
	n := len(p.Objective)
	planes := append([]lp.Constraint(nil), p.Constraints...)
	for j := range n {
		row := make([]float64, n)
		row[j] = 1
		planes = append(planes, eq(0, row...))
	}
	best = math.Inf(-1)
	forEachSubset(len(planes), n, func(chosen []int) {
		x, ok := solveSquare(planes, chosen, n)
		if ok && satisfies(p, x) {
			best, feasible = max(best, dot(p.Objective, x)), true
		}
	})
	return best, feasible
}

func forEachSubset(total, size int, visit func([]int)) {
	chosen := make([]int, 0, size)
	var walk func(start int)
	walk = func(start int) {
		if len(chosen) == size {
			visit(chosen)
			return
		}
		for i := start; i < total; i++ {
			chosen = append(chosen, i)
			walk(i + 1)
			chosen = chosen[:len(chosen)-1]
		}
	}
	walk(0)
}

func solveSquare(planes []lp.Constraint, chosen []int, n int) ([]float64, bool) {
	a := make([][]float64, n)
	for i, c := range chosen {
		a[i] = append(append([]float64(nil), planes[c].Coef...), planes[c].RHS)
	}
	for col := range n {
		pivot := col
		for r := col + 1; r < n; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(a[pivot][col]) < 1e-12 {
			return nil, false
		}
		a[col], a[pivot] = a[pivot], a[col]
		for r := range n {
			if f := a[r][col] / a[col][col]; r != col {
				for k := col; k <= n; k++ {
					a[r][k] -= f * a[col][k]
				}
			}
		}
	}
	x := make([]float64, n)
	for i := range n {
		x[i] = a[i][n] / a[i][i]
	}
	return x, true
}

func satisfies(p lp.Problem, x []float64) bool {
	for _, v := range x {
		if v < -1e-9 {
			return false
		}
	}
	for _, c := range p.Constraints {
		lhs := dot(c.Coef, x)
		if (c.Kind == lp.LessEq && lhs > c.RHS+1e-9) || (c.Kind == lp.GreaterEq && lhs < c.RHS-1e-9) ||
			(c.Kind == lp.Equal && math.Abs(lhs-c.RHS) > 1e-9) {
			return false
		}
	}
	return true
}

func dot(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func TestSimplexMatchesVertexEnumeration(t *testing.T) {
	tests := []struct {
		name string
		n, m int
	}{
		{"two variables, two rows", 2, 2},
		{"two variables, four rows", 2, 4},
		{"three variables, three rows", 3, 3},
		{"four variables, three rows", 4, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := rand.New(rand.NewPCG(uint64(tt.n), uint64(tt.m)))
			checkAgainstBruteForce(t, rng, tt.n, tt.m, 300)
		})
	}
}

func checkAgainstBruteForce(t *testing.T, rng *rand.Rand, n, m, trials int) {
	t.Helper()
	for trial := range trials {
		p := randomProblem(rng, n, m)
		want, feasible := bruteForce(p)

		sol, err := lp.Solve(p)

		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if feasible != (sol.Status == lp.Optimal) || (feasible && math.Abs(sol.Value-want) > 1e-7) {
			t.Fatalf("trial %d: simplex %v value %v, brute force feasible=%v value %v\n%+v", trial, sol.Status, sol.Value, feasible, want, p)
		}
	}
}
