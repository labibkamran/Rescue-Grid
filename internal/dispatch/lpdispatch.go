// LP dispatch (project document, section 10). Variables are x_uc, the share of unit u sent to call c (only where u
// can reach c), and y_cf, the share of call c's people sent to facility f, for the facilitiesPerCall nearest
// facilities of each call with room left; considering every facility would put about 20,000 y variables in front of
// a dense tableau for 60 calls and 333 facilities. The model:
//
//	maximize   sum (Alpha p_c - t_uc) x_uc - Beta sum t_cf y_cf
//	subject to sum_c x_uc <= 1 for every unit, sum_u x_uc <= 1 for every call,
//	           sum_f y_cf = sum_u x_uc for every call, sum_c n_c y_cf <= room_f for every facility
//
// Without the capacity rows the unit-call part is an assignment problem whose LP optimum is 0/1. Capacity rows can
// make it fractional; then the largest x_uc is fixed as an assignment and the rest is solved again, until the
// solution is integral (a stated limitation: rounding can lose optimality). A served call goes to the facility with
// the largest y_cf that still has room for all its people. Facilities are ranked per call with the package's
// randomized quicksort, ties broken by index so the result does not depend on the pivots drawn. Program returns the
// model of the first solve with a name per variable, "x u1 c2" (unit 1 to call 2) or "y c2 f7" (call 2's people to
// facility 7), for the visualizer's tableau.

package dispatch

import (
	"cmp"
	"fmt"
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/lp"
	"github.com/labibkamran/Rescue-Grid/internal/sorting"
)

const (
	facilitiesPerCall = 5
	integralTolerance = 1e-6
)

type Result struct {
	Assignments []Assignment `json:"assignments"`
	Objective   float64      `json:"objective"`
	Pivots      int          `json:"pivots"`
	Solves      int          `json:"solves"`
}

type variable struct{ unit, call, facility int }

type model struct {
	problem lp.Problem
	x, y    []variable
}

func LP(in Input, w Weights) (Result, error) {
	var res Result
	units, calls, room := indices(len(in.Units)), indices(len(in.Calls)), facilityRoom(in)
	for len(units) > 0 && len(calls) > 0 {
		m := buildModel(in, w, units, calls, room)
		if len(m.x) == 0 {
			break
		}
		sol, err := lp.Solve(m.problem)
		res.Pivots, res.Solves = res.Pivots+sol.Pivots, res.Solves+1
		if err != nil {
			return Result{}, err
		}
		if sol.Status != lp.Optimal {
			return Result{}, fmt.Errorf("dispatch model is %v", sol.Status)
		}
		fixed, done := m.decode(in, sol.X, room)
		res.Assignments = append(res.Assignments, fixed...)
		if done {
			break
		}
		units, calls = withoutAssigned(units, calls, fixed)
	}
	res.Objective = Objective(in, w, res.Assignments)
	return res, nil
}

func Program(in Input, w Weights) (lp.Problem, []string) {
	m := buildModel(in, w, indices(len(in.Units)), indices(len(in.Calls)), facilityRoom(in))
	names := make([]string, 0, len(m.x)+len(m.y))
	for _, v := range m.x {
		names = append(names, fmt.Sprintf("x u%d c%d", in.Units[v.unit].ID, in.Calls[v.call].ID))
	}
	for _, v := range m.y {
		names = append(names, fmt.Sprintf("y c%d f%d", in.Calls[v.call].ID, in.Facilities[v.facility].ID))
	}
	return m.problem, names
}

func indices(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func buildModel(in Input, w Weights, units, calls []int, room []int) model {
	var m model
	for _, c := range calls {
		for _, u := range units {
			if reachable(in.UnitToCall[u][c]) {
				m.x = append(m.x, variable{unit: u, call: c})
			}
		}
		for _, f := range nearestFacilities(in, room, c) {
			m.y = append(m.y, variable{call: c, facility: f})
		}
	}
	n := len(m.x) + len(m.y)
	m.problem.Objective = make([]float64, n)
	for i, v := range m.x {
		m.problem.Objective[i] = w.Alpha*in.Calls[v.call].Score - in.UnitToCall[v.unit][v.call]
	}
	for i, v := range m.y {
		m.problem.Objective[len(m.x)+i] = -w.Beta * in.CallToFacility[v.call][v.facility]
	}
	m.problem.Constraints = m.constraints(in, units, calls, room, n)
	return m
}

func (m model) constraints(in Input, units, calls []int, room []int, n int) []lp.Constraint {
	var rows []lp.Constraint
	newRow := func(kind lp.Kind, rhs float64) int {
		rows = append(rows, lp.Constraint{Coef: make([]float64, n), Kind: kind, RHS: rhs})
		return len(rows) - 1
	}
	unitRow, callRow, flowRow, facilityRow := map[int]int{}, map[int]int{}, map[int]int{}, map[int]int{}
	for _, u := range units {
		unitRow[u] = newRow(lp.LessEq, 1)
	}
	for _, c := range calls {
		callRow[c], flowRow[c] = newRow(lp.LessEq, 1), newRow(lp.Equal, 0)
	}
	for i, v := range m.x {
		rows[unitRow[v.unit]].Coef[i], rows[callRow[v.call]].Coef[i], rows[flowRow[v.call]].Coef[i] = 1, 1, -1
	}
	for i, v := range m.y {
		if _, ok := facilityRow[v.facility]; !ok {
			facilityRow[v.facility] = newRow(lp.LessEq, float64(room[v.facility]))
		}
		j := len(m.x) + i
		rows[flowRow[v.call]].Coef[j], rows[facilityRow[v.facility]].Coef[j] = 1, float64(in.Calls[v.call].People)
	}
	return rows
}

func nearestFacilities(in Input, room []int, c int) []int {
	var open []int
	for f := range in.Facilities {
		if room[f] >= in.Calls[c].People && reachable(in.CallToFacility[c][f]) {
			open = append(open, f)
		}
	}
	sorting.Quick(open, func(a, b int) int {
		if d := cmp.Compare(in.CallToFacility[c][a], in.CallToFacility[c][b]); d != 0 {
			return d
		}
		return cmp.Compare(a, b)
	})
	return open[:min(len(open), facilitiesPerCall)]
}

func (m model) decode(in Input, x []float64, room []int) (fixed []Assignment, done bool) {
	largest, integral := -1, true
	for i, v := range x[:len(m.x)] {
		if v > integralTolerance && v < 1-integralTolerance {
			integral = false
		}
		if v > integralTolerance && (largest < 0 || v > x[largest]) {
			largest = i
		}
	}
	if largest < 0 {
		return nil, true
	}
	chosen := []int{largest}
	if integral {
		chosen = chosen[:0]
		for i, v := range x[:len(m.x)] {
			if v > 1-integralTolerance {
				chosen = append(chosen, i)
			}
		}
	}
	for _, i := range chosen {
		v := m.x[i]
		if f := m.bestFacility(in, x, room, v.call); f >= 0 {
			room[f] -= in.Calls[v.call].People
			fixed = append(fixed, in.assignment("lp", v.unit, v.call, f))
		}
	}
	return fixed, integral
}

func (m model) bestFacility(in Input, x []float64, room []int, c int) int {
	best, bestShare := -1, math.Inf(-1)
	for i, v := range m.y {
		share := x[len(m.x)+i]
		if v.call == c && room[v.facility] >= in.Calls[c].People && share > bestShare {
			best, bestShare = v.facility, share
		}
	}
	return best
}

func withoutAssigned(units, calls []int, fixed []Assignment) ([]int, []int) {
	usedUnit, usedCall := map[int]bool{}, map[int]bool{}
	for _, a := range fixed {
		usedUnit[a.unit], usedCall[a.call] = true, true
	}
	keep := func(ids []int, used map[int]bool) []int {
		var out []int
		for _, id := range ids {
			if !used[id] {
				out = append(out, id)
			}
		}
		return out
	}
	return keep(units, usedUnit), keep(calls, usedCall)
}
