// Package graph stores the road network in compressed sparse row (CSR) form: one offset array per vertex and flat
// per-edge arrays, so a city of 200,000+ intersections fits in tens of megabytes, edge scans are cache friendly and
// the garbage collector sees a handful of slices instead of millions of objects (project document, Data model).
// Edges of vertex v are Offset[v] to Offset[v+1]-1, in the order they were given to Build (a stable counting sort),
// so a caller can attach its own per-edge data by position. A Graph is never mutated after Build; flood state lives
// in a separate overlay, so the graph is safe to share between goroutines.
// The package imports only the standard library.
package graph

import (
	"errors"
	"fmt"
	"math"
)

type RoadClass uint8

const (
	Motorway RoadClass = iota
	Trunk
	Primary
	Secondary
	Tertiary
	Unclassified
	Residential
	LivingStreet
	Service
)

type Vertex struct {
	Lat, Lon float64
	OSMID    int64
}

type Edge struct {
	From, To  int32
	LengthM   float32
	BaseTimeS float32
	Class     RoadClass
}

type Graph struct {
	Lat, Lon  []float64
	OSMID     []int64
	Offset    []int32
	Target    []int32
	BaseTime  []float32
	LengthM   []float32
	RoadClass []RoadClass
}

var ErrInvalidEdge = errors.New("invalid edge")

func Build(vertices []Vertex, edges []Edge) (*Graph, error) {
	if len(vertices) > math.MaxInt32 || len(edges) > math.MaxInt32 {
		return nil, fmt.Errorf("graph too large: %d vertices, %d edges", len(vertices), len(edges))
	}
	if err := validateEdges(len(vertices), edges); err != nil {
		return nil, err
	}
	return assemble(vertices, edges), nil
}

func (g *Graph) NumVertices() int { return len(g.Lat) }

func (g *Graph) NumEdges() int { return len(g.Target) }

func assemble(vertices []Vertex, edges []Edge) *Graph {
	g := newGraph(vertices, len(edges))
	g.Offset = countingOffsets(len(vertices), edges)
	next := append([]int32(nil), g.Offset[:len(vertices)]...)
	for _, e := range edges {
		slot := next[e.From]
		next[e.From]++
		g.Target[slot] = e.To
		g.LengthM[slot] = e.LengthM
		g.BaseTime[slot] = e.BaseTimeS
		g.RoadClass[slot] = e.Class
	}
	return g
}

func validateEdges(numVertices int, edges []Edge) error {
	n := int32(numVertices)
	for i, e := range edges {
		if e.From < 0 || e.From >= n || e.To < 0 || e.To >= n {
			return fmt.Errorf("%w %d: endpoint out of range %d->%d", ErrInvalidEdge, i, e.From, e.To)
		}
		if !(e.BaseTimeS >= 0) || !(e.LengthM >= 0) {
			return fmt.Errorf("%w %d: negative or NaN length or time", ErrInvalidEdge, i)
		}
	}
	return nil
}

func newGraph(vertices []Vertex, numEdges int) *Graph {
	g := &Graph{
		Lat:       make([]float64, len(vertices)),
		Lon:       make([]float64, len(vertices)),
		OSMID:     make([]int64, len(vertices)),
		Target:    make([]int32, numEdges),
		BaseTime:  make([]float32, numEdges),
		LengthM:   make([]float32, numEdges),
		RoadClass: make([]RoadClass, numEdges),
	}
	for i, v := range vertices {
		g.Lat[i], g.Lon[i], g.OSMID[i] = v.Lat, v.Lon, v.OSMID
	}
	return g
}

func countingOffsets(numVertices int, edges []Edge) []int32 {
	offset := make([]int32, numVertices+1)
	for _, e := range edges {
		offset[e.From+1]++
	}
	for v := 1; v <= numVertices; v++ {
		offset[v] += offset[v-1]
	}
	return offset
}
