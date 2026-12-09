// The corridor graph is the small graph the APSP matrix is computed on (project document, section 6): facilities,
// depots and arterial junctions, joined by edges weighted with current road travel times.
//
// Junctions are vertices where at least arterialDegree distinct neighbours are reached by motorway, trunk or primary
// roads. Karachi has 1,677 of them, which with 333 facilities would make Floyd-Warshall's V'^3 about 8e9 steps, so
// CorridorVertices keeps one junction per grid cell of cellDeg degrees (298 at 0.01, about 1.1 km), bringing V' near
// the document's target of about 1,000 or below. Required vertices (facilities, depots) are always kept.
//
// BuildCorridor links each corridor vertex to its nearest `neighbours` other corridor vertices by travel time, using
// route.Nearest with a goal test that counts corridor vertices as they settle, and does the same on the reversed road
// graph for the nearest vertices leading to it. Without the reverse pass an outlying cluster (Keamari and Manora
// across the harbour) links out but nobody links in, and 8 facilities could never be reached. Each edge weight is an
// exact road travel time, so corridor distances are never shorter than road distances, and equal them whenever a
// shortest road path passes through corridor vertices that are near neighbours of each other. The searches are
// independent, so they run on one goroutine per CPU and merge in vertex order, which keeps the edge list (and so
// every result) the same from run to run (A4). Measured on Karachi's 298 junctions with 16 neighbours: corridor/road
// time has median 1.004 and 95th percentile 1.11, and building the corridor takes about 0.46 s on 8 cores (two
// bounded Dijkstra searches per vertex).

package apsp

import (
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const arterialDegree = 3

type Corridor struct {
	Vertices []int32
	Graph    *Digraph
}

func CorridorVertices(g *graph.Graph, required []int32, cellDeg float64) []int32 {
	keep := make([]bool, g.NumVertices())
	for _, v := range required {
		keep[v] = true
	}
	taken := make(map[[2]int32]bool)
	neighbours := arterialNeighbours(g)
	for v := range neighbours {
		if len(neighbours[v]) < arterialDegree {
			continue
		}
		cell := [2]int32{int32(math.Floor(g.Lat[v] / cellDeg)), int32(math.Floor(g.Lon[v] / cellDeg))}
		if !taken[cell] {
			taken[cell], keep[v] = true, true
		}
	}
	var vertices []int32
	for v, kept := range keep {
		if kept {
			vertices = append(vertices, int32(v))
		}
	}
	return vertices
}

func arterialNeighbours(g *graph.Graph) [][]int32 {
	neighbours := make([][]int32, g.NumVertices())
	link := func(a, b int32) {
		for _, n := range neighbours[a] {
			if n == b {
				return
			}
		}
		neighbours[a] = append(neighbours[a], b)
	}
	for u := range int32(g.NumVertices()) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			if g.RoadClass[e] <= graph.Primary && g.Target[e] != u {
				link(u, g.Target[e])
				link(g.Target[e], u)
			}
		}
	}
	return neighbours
}

func BuildCorridor(g *graph.Graph, vertices []int32, w route.Weight, neighbours int) (*Corridor, error) {
	index := make(map[int32]int32, len(vertices))
	for i, v := range vertices {
		if _, dup := index[v]; dup {
			return nil, fmt.Errorf("corridor vertex %d listed twice", v)
		}
		index[v] = int32(i)
	}
	reversed, original, err := reverseWithOrigin(g)
	if err != nil {
		return nil, err
	}
	reversedWeight := func(e int32) float64 { return w(original[e]) }
	out, in := make([][]Edge, len(vertices)), make([][]Edge, len(vertices))
	parallel(len(vertices), func(i int) {
		out[i] = nearestCorridor(g, vertices[i], index, w, neighbours)
		in[i] = nearestCorridor(reversed, vertices[i], index, reversedWeight, neighbours)
	})
	var edges []Edge
	linked := make(map[[2]int32]bool)
	add := func(e Edge) {
		if pair := [2]int32{e.From, e.To}; !linked[pair] {
			linked[pair] = true
			edges = append(edges, e)
		}
	}
	for i := range vertices {
		for _, link := range out[i] {
			add(Edge{From: int32(i), To: link.To, Weight: link.Weight})
		}
		for _, link := range in[i] {
			add(Edge{From: link.To, To: int32(i), Weight: link.Weight})
		}
	}
	d, err := NewDigraph(len(vertices), edges)
	if err != nil {
		return nil, err
	}
	return &Corridor{Vertices: vertices, Graph: d}, nil
}

func parallel(n int, job func(i int)) {
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range next {
				job(i)
			}
		})
	}
	for i := range n {
		next <- i
	}
	close(next)
	wg.Wait()
}

func nearestCorridor(g *graph.Graph, source int32, index map[int32]int32, w route.Weight, k int) []Edge {
	var settled []int32
	tree := route.Nearest(g, source, func(v int32) bool {
		if _, ok := index[v]; ok && v != source {
			settled = append(settled, v)
		}
		return len(settled) >= k
	}, w)
	links := make([]Edge, len(settled))
	for i, v := range settled {
		links[i] = Edge{To: index[v], Weight: tree.Dist[v]}
	}
	return links
}

func reverseWithOrigin(g *graph.Graph) (*graph.Graph, []int32, error) {
	n := g.NumVertices()
	edges := make([]graph.Edge, 0, g.NumEdges())
	for u := range int32(n) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			edges = append(edges, graph.Edge{From: g.Target[e], To: u})
		}
	}
	reversed, err := graph.Build(make([]graph.Vertex, n), edges)
	if err != nil {
		return nil, nil, err
	}
	original := make([]int32, len(edges))
	next := append([]int32(nil), reversed.Offset[:n]...)
	for u := range int32(n) {
		for e := g.Offset[u]; e < g.Offset[u+1]; e++ {
			original[next[g.Target[e]]] = e
			next[g.Target[e]]++
		}
	}
	return reversed, original, nil
}
