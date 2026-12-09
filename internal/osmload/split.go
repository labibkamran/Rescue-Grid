// BuildGraph splits roads into graph edges at intersections. A node becomes a vertex when it is a road endpoint or
// is used more than once across all roads; the nodes between two vertices only shape the edge, and their haversine
// segments sum to its length. Base travel time is length / speed (A2). Two-way roads produce one edge per direction.
// Self-loops are dropped because they never shorten a path. Roads with a node missing from the extract are skipped
// and counted, so a clipped extract degrades visibly instead of producing edges with invented geometry.
// Vertex ids follow first appearance, so the same input always yields the same graph.

package osmload

import (
	"github.com/paulmach/osm"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

const metresPerSecondPerKmh = 1 / 3.6

type BuildResult struct {
	Graph        *graph.Graph
	SkippedRoads int
}

type splitter struct {
	coords   map[osm.NodeID]geo.Point
	vertexID map[osm.NodeID]int32
	vertices []graph.Vertex
	edges    []graph.Edge
}

func BuildGraph(roads []Road, coords map[osm.NodeID]geo.Point) (BuildResult, error) {
	complete := make([]Road, 0, len(roads))
	for _, r := range roads {
		if hasAllCoords(r, coords) {
			complete = append(complete, r)
		}
	}
	s := &splitter{coords: coords, vertexID: make(map[osm.NodeID]int32)}
	isVertex := vertexNodes(complete)
	for _, r := range complete {
		s.splitRoad(r, isVertex)
	}
	g, err := graph.Build(s.vertices, s.edges)
	if err != nil {
		return BuildResult{}, err
	}
	return BuildResult{Graph: g, SkippedRoads: len(roads) - len(complete)}, nil
}

func hasAllCoords(r Road, coords map[osm.NodeID]geo.Point) bool {
	for _, id := range r.Nodes {
		if _, ok := coords[id]; !ok {
			return false
		}
	}
	return true
}

func vertexNodes(roads []Road) map[osm.NodeID]bool {
	uses := make(map[osm.NodeID]int)
	for _, r := range roads {
		for _, id := range r.Nodes {
			uses[id]++
		}
		uses[r.Nodes[0]] += 2
		uses[r.Nodes[len(r.Nodes)-1]] += 2
	}
	isVertex := make(map[osm.NodeID]bool)
	for id, n := range uses {
		if n > 1 {
			isVertex[id] = true
		}
	}
	return isVertex
}

func (s *splitter) splitRoad(r Road, isVertex map[osm.NodeID]bool) {
	from := s.vertex(r.Nodes[0])
	lengthM := 0.0
	for i := 1; i < len(r.Nodes); i++ {
		lengthM += geo.HaversineM(s.coords[r.Nodes[i-1]], s.coords[r.Nodes[i]])
		if !isVertex[r.Nodes[i]] {
			continue
		}
		to := s.vertex(r.Nodes[i])
		s.addSegment(r, from, to, lengthM)
		from, lengthM = to, 0
	}
}

func (s *splitter) addSegment(r Road, from, to int32, lengthM float64) {
	if from == to {
		return
	}
	edge := graph.Edge{
		LengthM:   float32(lengthM),
		BaseTimeS: float32(lengthM / (r.SpeedKmh * metresPerSecondPerKmh)),
		Class:     r.Class,
	}
	if r.Direction != Backward {
		edge.From, edge.To = from, to
		s.edges = append(s.edges, edge)
	}
	if r.Direction != Forward {
		edge.From, edge.To = to, from
		s.edges = append(s.edges, edge)
	}
}

func (s *splitter) vertex(id osm.NodeID) int32 {
	if v, ok := s.vertexID[id]; ok {
		return v
	}
	v := int32(len(s.vertices))
	p := s.coords[id]
	s.vertexID[id] = v
	s.vertices = append(s.vertices, graph.Vertex{Lat: p.Lat, Lon: p.Lon, OSMID: int64(id)})
	return v
}
