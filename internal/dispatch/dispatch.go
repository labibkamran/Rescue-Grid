// Package dispatch decides which unit takes which call and where its people go (project document, sections 9 and
// 10; objective O6). It works on an Input of units, calls, facilities and two travel-time tables the caller fills
// from the corridor matrix and routing: UnitToCall[u][c] and CallToFacility[c][f] in seconds, +Inf where the unit
// cannot reach the call or does not fit it (an ambulance facing deep water). Methods: LP, the optimal method on the
// package's own simplex solver, and the greedy baselines GreedyNearest and FirstFitDecreasing. Objective scores any
// set of assignments the same way, so the methods can be compared on one scale:
//
//	value = sum over assignments of (Alpha * score(c) - t_uc) - Beta * t_cf
//
// Alpha converts one point of urgency into seconds of travel worth spending on it; Beta weighs the trip to the
// facility. Both are assumptions of this project, set in DefaultWeights.
package dispatch

import (
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

type Unit struct {
	ID       int    `json:"id"`
	Kind     string `json:"kind"`
	Capacity int    `json:"capacity"`
	Vertex   int32  `json:"-"`
}

type Facility struct {
	ID       int
	Capacity int
}

type Input struct {
	Units          []Unit
	Calls          []triage.Call
	Facilities     []Facility
	UnitToCall     [][]float64
	CallToFacility [][]float64
}

type Weights struct {
	Alpha float64
	Beta  float64
}

func DefaultWeights() Weights { return Weights{Alpha: 600, Beta: 1} }

type Assignment struct {
	UnitID     int     `json:"unitId"`
	CallID     int     `json:"callId"`
	FacilityID int     `json:"facilityId"`
	ETASeconds float64 `json:"etaSeconds"`
	Method     string  `json:"method"`
	unit, call int
	facility   int
}

func (in Input) value(w Weights, u, c, f int) float64 {
	return w.Alpha*in.Calls[c].Score - in.UnitToCall[u][c] - w.Beta*in.CallToFacility[c][f]
}

func Objective(in Input, w Weights, assignments []Assignment) float64 {
	total := 0.0
	for _, a := range assignments {
		total += in.value(w, a.unit, a.call, a.facility)
	}
	return total
}

func (in Input) assignment(method string, u, c, f int) Assignment {
	return Assignment{
		UnitID: in.Units[u].ID, CallID: in.Calls[c].ID, FacilityID: in.Facilities[f].ID,
		ETASeconds: in.UnitToCall[u][c] + in.CallToFacility[c][f], Method: method, unit: u, call: c, facility: f,
	}
}

func reachable(t float64) bool { return !math.IsInf(t, 1) }
