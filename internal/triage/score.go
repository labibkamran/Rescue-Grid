// Package triage orders emergency calls by urgency (project document, section 7; objective O5):
//
//	score(c) = 5 medical(c) + 3 depth(c) + 2 log2(1 + people(c)) + 0.1 wait_minutes(c)
//
// medical is 1 or 0, depth is the water depth at the caller in metres and people the number to rescue. The weights
// are an assumption of the project document, not a clinical rule, so they live in data/triage.json and can be
// tuned without code changes; DefaultWeights holds the document's values. The waiting term makes every score rise
// over time (aging), so no call starves.
package triage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"time"
)

var ErrInvalid = errors.New("invalid triage input")

type Weights struct {
	Medical       float64 `json:"medical"`
	DepthPerM     float64 `json:"depthPerM"`
	People        float64 `json:"people"`
	WaitPerMinute float64 `json:"waitPerMinute"`
}

func DefaultWeights() Weights {
	return Weights{Medical: 5, DepthPerM: 3, People: 2, WaitPerMinute: 0.1}
}

func ReadWeights(r io.Reader) (Weights, error) {
	var w Weights
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return Weights{}, fmt.Errorf("read triage weights: %w", err)
	}
	for _, v := range []float64{w.Medical, w.DepthPerM, w.People, w.WaitPerMinute} {
		if !(v >= 0) || math.IsInf(v, 1) {
			return Weights{}, fmt.Errorf("%w: weights must be finite and non-negative, got %+v", ErrInvalid, w)
		}
	}
	return w, nil
}

type Call struct {
	ID        int       `json:"id"`
	Vertex    int32     `json:"-"`
	Lat       float64   `json:"lat"`
	Lon       float64   `json:"lon"`
	People    int       `json:"people"`
	Medical   bool      `json:"medical"`
	DepthCM   float64   `json:"depthCM"`
	CreatedAt time.Time `json:"createdAt"`
	Score     float64   `json:"score"`
}

func (w Weights) Score(c Call, now time.Time) float64 {
	medical := 0.0
	if c.Medical {
		medical = 1
	}
	waitMinutes := max(0, now.Sub(c.CreatedAt).Minutes())
	return w.Medical*medical + w.DepthPerM*c.DepthCM/100 + w.People*math.Log2(1+float64(c.People)) +
		w.WaitPerMinute*waitMinutes
}
