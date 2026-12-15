// The tableau: one dense row per constraint, each with every column plus the right-hand side last, and an objective
// row holding z - c.x, so a negative entry marks a column that would raise the objective and the last entry is the
// current value. Column order is original variables, then slacks and surpluses, then artificials; Bland's rule uses
// this order. After phase 1, an artificial still in the basis sits at zero; expelArtificials pivots it out on any
// non-artificial column, or drops its row when there is none, because then the row was a linear combination of the
// others.

package lp

import (
	"fmt"
	"math"
	"slices"
)

type tableau struct {
	rows          [][]float64
	obj           []float64
	basis         []int
	n, cols       int
	firstArt      int
	numArtificial int
	pivots        int
	scale         float64
	phaseTwo      bool
	trace         *Trace
}

func newTableau(p Problem) *tableau {
	n, m := len(p.Objective), len(p.Constraints)
	slacks, artificials := 0, 0
	for _, c := range p.Constraints {
		kind := normalizedKind(c)
		if kind != Equal {
			slacks++
		}
		if kind != LessEq {
			artificials++
		}
	}
	t := &tableau{n: n, cols: n + slacks + artificials, firstArt: n + slacks, numArtificial: artificials, scale: 1}
	t.basis = make([]int, m)
	slack, art := n, n+slacks
	for i, c := range p.Constraints {
		row := make([]float64, t.cols+1)
		sign := 1.0
		if c.RHS < 0 {
			sign = -1
		}
		for j, a := range c.Coef {
			row[j] = sign * a
		}
		row[t.cols] = sign * c.RHS
		t.scale = max(t.scale, math.Abs(c.RHS))
		switch normalizedKind(c) {
		case LessEq:
			row[slack], t.basis[i] = 1, slack
			slack++
		case GreaterEq:
			row[slack], row[art], t.basis[i] = -1, 1, art
			slack, art = slack+1, art+1
		case Equal:
			row[art], t.basis[i] = 1, art
			art++
		}
		t.rows = append(t.rows, row)
	}
	return t
}

func normalizedKind(c Constraint) Kind {
	if c.RHS >= 0 || c.Kind == Equal {
		return c.Kind
	}
	if c.Kind == LessEq {
		return GreaterEq
	}
	return LessEq
}

func (t *tableau) phaseOneCosts() []float64 {
	costs := make([]float64, t.cols)
	for j := t.firstArt; j < t.cols; j++ {
		costs[j] = -1
	}
	return costs
}

func (t *tableau) setObjective(costs []float64) {
	t.obj = make([]float64, t.cols+1)
	for j, c := range costs {
		t.obj[j] = -c
	}
	for i, b := range t.basis {
		if f := t.obj[b]; f != 0 {
			axpy(t.obj, -f, t.rows[i])
		}
	}
}

func (t *tableau) optimize() (bounded bool, err error) {
	limit := maxPivotsPerCell * (len(t.rows) + t.cols)
	for {
		enter := t.entering()
		if enter < 0 {
			t.record(-1, -1)
			return true, nil
		}
		leave := t.leaving(enter)
		if leave < 0 {
			t.record(enter, -1)
			return false, nil
		}
		if t.pivots >= limit {
			return false, fmt.Errorf("simplex stopped after %d pivots without converging", t.pivots)
		}
		t.record(enter, leave)
		t.pivot(leave, enter)
	}
}

func (t *tableau) entering() int {
	for j := range t.cols {
		if t.obj[j] < -eps && !t.barred(j) {
			return j
		}
	}
	return -1
}

func (t *tableau) barred(j int) bool {
	return t.phaseTwo && j >= t.firstArt
}

func (t *tableau) expelArtificials() {
	for r := 0; r < len(t.rows); {
		if t.basis[r] < t.firstArt {
			r++
			continue
		}
		if j := t.nonArtificialColumn(r); j >= 0 {
			t.record(j, r)
			t.pivot(r, j)
			r++
			continue
		}
		t.rows = slices.Delete(t.rows, r, r+1)
		t.basis = slices.Delete(t.basis, r, r+1)
	}
}

func (t *tableau) nonArtificialColumn(r int) int {
	for j := range t.firstArt {
		if math.Abs(t.rows[r][j]) > eps {
			return j
		}
	}
	return -1
}

func (t *tableau) leaving(enter int) int {
	best, bestRatio := -1, math.Inf(1)
	for i, row := range t.rows {
		if row[enter] <= eps {
			continue
		}
		ratio := row[t.cols] / row[enter]
		if ratio < bestRatio-eps || (ratio <= bestRatio+eps && t.basis[i] < t.basis[best]) {
			best, bestRatio = i, ratio
		}
	}
	return best
}

func (t *tableau) pivot(r, c int) {
	pivotRow := t.rows[r]
	scaleRow(pivotRow, 1/pivotRow[c])
	for i, row := range t.rows {
		if f := row[c]; i != r && f != 0 {
			axpy(row, -f, pivotRow)
		}
	}
	if f := t.obj[c]; f != 0 {
		axpy(t.obj, -f, pivotRow)
	}
	t.basis[r] = c
	t.pivots++
}

func (t *tableau) solution() []float64 {
	x := make([]float64, t.n)
	for i, b := range t.basis {
		if b < t.n {
			x[b] = t.rows[i][t.cols]
		}
	}
	return x
}

func axpy(dst []float64, a float64, src []float64) {
	for j, v := range src {
		dst[j] += a * v
	}
}

func scaleRow(row []float64, a float64) {
	for j := range row {
		row[j] *= a
	}
}
