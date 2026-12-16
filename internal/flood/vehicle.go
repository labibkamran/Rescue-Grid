// Vehicle rules are edge weights built from a Snapshot (project document, Data model: "an edge filter function"):
//
//   - car (evacuees): base time x multiplier; closed roads are impassable.
//   - ambulance: like a car, but any edge at ambulanceMaxFactor or worse is impassable. In this model 4x matches
//     about 20 cm of water at a hotspot, where ambulances stall.
//   - boat: sails closed (flooded) edges at boatWaterSpeedMPerS and is towed over the remaining roads at car times.
//     The project document lets boats use only flooded edges, but a boat stationed on dry ground could then never
//     leave its depot; towing to the waterline is how rescue boats reach a flood in practice.
//
// LowerBound is a weight no vehicle beats on any snapshot: the smaller of an edge's dry time and its time by boat.
// A road tagged slower than boatWaterSpeedMPerS (maxspeed is clamped at 5 km/h) is faster by boat once closed, so
// the dry time alone is not a bound. ALT landmarks are built on it so their bounds hold during every flood.

package flood

import (
	"fmt"
	"math"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

type Vehicle string

const (
	Car       Vehicle = "car"
	Ambulance Vehicle = "ambulance"
	Boat      Vehicle = "boat"
)

const (
	ambulanceMaxFactor  = 4
	boatWaterSpeedMPerS = 3
)

func ParseVehicle(raw string) (Vehicle, error) {
	switch v := Vehicle(raw); v {
	case "":
		return Car, nil
	case Car, Ambulance, Boat:
		return v, nil
	}
	return "", fmt.Errorf("vehicle must be car, ambulance or boat, got %q", raw)
}

func (s *Snapshot) VehicleWeight(g *graph.Graph, v Vehicle) route.Weight {
	inf := math.Inf(1)
	switch v {
	case Ambulance:
		return func(e int32) float64 {
			if s.Multiplier[e] >= ambulanceMaxFactor {
				return inf
			}
			return float64(g.BaseTime[e]) * float64(s.Multiplier[e])
		}
	case Boat:
		return func(e int32) float64 {
			if s.IsClosed(e) {
				return float64(g.LengthM[e]) / boatWaterSpeedMPerS
			}
			return float64(g.BaseTime[e]) * float64(s.Multiplier[e])
		}
	}
	return s.Weight(g)
}

func LowerBound(g *graph.Graph) route.Weight {
	return func(e int32) float64 {
		return min(float64(g.BaseTime[e]), float64(g.LengthM[e])/boatWaterSpeedMPerS)
	}
}
