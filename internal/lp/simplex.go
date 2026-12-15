// Package lp solves linear programs with a dense tableau simplex method written from scratch (project document,
// section 10; CLRS chapter 29). Problems maximize c.x subject to rows of the form a.x <= b, a.x >= b or a.x = b, with
// x >= 0. Solve converts them to standard form (a row with b < 0 is negated first), adds a slack for each <= row, a
// surplus and an artificial for each >= row and an artificial for each = row, and finds a starting basis with the
// two-phase method: phase 1 maximizes minus the sum of the artificials, and a positive remainder means the problem is
// infeasible. Phase 2 then optimizes c.x over the feasible basis, with artificial columns barred from entering.
//
// Pivots follow Bland's rule (the lowest-index improving column enters; ties in the ratio test go to the
// lowest-index basic variable), which guarantees termination even on degenerate problems that cycle under the
// largest-coefficient rule. Each pivot costs O(mn); the number of pivots is exponential in the worst case
// (Klee-Minty) but small in practice, so Solution reports it for the benchmarks. maxPivotsPerCell bounds the loop
// anyway, as a guard against rounding error, not against cycling. Imports only the standard library.
package lp

import (
	"errors"
	"fmt"
	"math"
)

const (
	eps              = 1e-9
	maxPivotsPerCell = 50
)

var ErrInvalid = errors.New("invalid linear program")

type Kind int

const (
	LessEq Kind = iota
	GreaterEq
	Equal
)

type Constraint struct {
	Coef []float64
	Kind Kind
	RHS  float64
}

type Problem struct {
	Objective   []float64
	Constraints []Constraint
}

type Status int

const (
	Optimal Status = iota
	Infeasible
	Unbounded
)

func (s Status) String() string {
	return [...]string{"optimal", "infeasible", "unbounded"}[s]
}

type Solution struct {
	Status Status
	X      []float64
	Value  float64
	Pivots int
}

func Solve(p Problem) (Solution, error) { return solve(p, nil) }

func SolveTraced(p Problem) (Solution, *Trace, error) {
	trace := &Trace{}
	sol, err := solve(p, trace)
	return sol, trace, err
}

func solve(p Problem, trace *Trace) (Solution, error) {
	if err := validate(p); err != nil {
		return Solution{}, err
	}
	t := newTableau(p)
	t.attach(trace)
	if t.numArtificial > 0 {
		t.setObjective(t.phaseOneCosts())
		if _, err := t.optimize(); err != nil {
			return Solution{}, err
		}
		if t.obj[t.cols] < -eps*t.scale {
			return Solution{Status: Infeasible, Pivots: t.pivots}, nil
		}
		t.expelArtificials()
	}
	t.phaseTwo = true
	t.setObjective(p.Objective)
	bounded, err := t.optimize()
	if err != nil {
		return Solution{}, err
	}
	if !bounded {
		return Solution{Status: Unbounded, Pivots: t.pivots}, nil
	}
	return Solution{Status: Optimal, X: t.solution(), Value: t.obj[t.cols], Pivots: t.pivots}, nil
}

func validate(p Problem) error {
	n := len(p.Objective)
	if n == 0 {
		return fmt.Errorf("%w: no variables", ErrInvalid)
	}
	if !allFinite(p.Objective) {
		return fmt.Errorf("%w: objective has a non-finite coefficient", ErrInvalid)
	}
	for i, c := range p.Constraints {
		if len(c.Coef) != n || !allFinite(c.Coef) || !allFinite([]float64{c.RHS}) || c.Kind < LessEq || c.Kind > Equal {
			return fmt.Errorf("%w: constraint %d needs %d finite coefficients, a finite bound and a known kind", ErrInvalid, i, n)
		}
	}
	return nil
}

func allFinite(xs []float64) bool {
	for _, x := range xs {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}
