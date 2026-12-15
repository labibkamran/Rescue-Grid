// SolveTraced records the tableau pivot by pivot, for the visualizer (project document, Frontend and visualizer). A
// step is the tableau before a pivot, with the column about to enter and the row about to leave, so a player can
// highlight the pivot and then show its result in the next step. Each phase ends with a step whose Enter is -1 (the
// phase reached its optimum) or whose Leave alone is -1 (no row limits the entering column: unbounded); pivots that
// move a zero artificial out of the basis after phase 1 follow its last step, still marked phase 1. Columns are
// ordered as in the tableau: Vars original variables, then Slacks slack and surplus columns, then Artificials; the
// last entry of every row is the right-hand side, and of the objective row the current value.

package lp

import "slices"

type Trace struct {
	Vars        int           `json:"vars"`
	Slacks      int           `json:"slacks"`
	Artificials int           `json:"artificials"`
	Steps       []TableauStep `json:"steps"`
}

type TableauStep struct {
	Phase     int         `json:"phase"`
	Enter     int         `json:"enter"`
	Leave     int         `json:"leave"`
	Basis     []int       `json:"basis"`
	Rows      [][]float64 `json:"rows"`
	Objective []float64   `json:"objective"`
}

func (t *tableau) attach(trace *Trace) {
	if trace == nil {
		return
	}
	trace.Vars, trace.Slacks, trace.Artificials = t.n, t.firstArt-t.n, t.numArtificial
	t.trace = trace
}

func (t *tableau) record(enter, leave int) {
	if t.trace == nil {
		return
	}
	phase := 1
	if t.phaseTwo {
		phase = 2
	}
	rows := make([][]float64, len(t.rows))
	for i, row := range t.rows {
		rows[i] = slices.Clone(row)
	}
	t.trace.Steps = append(t.trace.Steps, TableauStep{
		Phase: phase, Enter: enter, Leave: leave, Basis: slices.Clone(t.basis), Rows: rows, Objective: slices.Clone(t.obj),
	})
}
