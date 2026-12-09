// Encode and Decode store a Graph as graph.bin, a little-endian dump of the CSR arrays behind an 8-byte magic and
// the vertex and edge counts. Rebuilding from the PBF takes seconds; decoding takes a fraction of that (risk table:
// "cache the result in graph.bin so parsing happens once"). Decode treats the file as untrusted: it caps the counts
// before allocating and checks the CSR invariants, so a truncated or corrupted file fails loudly instead of sending
// Dijkstra out of bounds.

package graph

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	magic       = "RGRAPH1\n"
	maxElements = 50_000_000
)

var ErrCorrupt = errors.New("corrupt graph file")

func (g *Graph) Encode(w io.Writer) error {
	bw := bufio.NewWriter(w)
	header := []any{[]byte(magic), uint32(g.NumVertices()), uint32(g.NumEdges())}
	arrays := []any{g.Lat, g.Lon, g.OSMID, g.Offset, g.Target, g.BaseTime, g.LengthM, g.RoadClass}
	for _, part := range append(header, arrays...) {
		if err := binary.Write(bw, binary.LittleEndian, part); err != nil {
			return fmt.Errorf("encode graph: %w", err)
		}
	}
	return bw.Flush()
}

func Decode(r io.Reader) (*Graph, error) {
	br := bufio.NewReader(r)
	numVertices, numEdges, err := readHeader(br)
	if err != nil {
		return nil, err
	}
	g := &Graph{
		Lat: make([]float64, numVertices), Lon: make([]float64, numVertices), OSMID: make([]int64, numVertices),
		Offset: make([]int32, numVertices+1), Target: make([]int32, numEdges), BaseTime: make([]float32, numEdges),
		LengthM: make([]float32, numEdges), RoadClass: make([]RoadClass, numEdges),
	}
	for _, array := range []any{g.Lat, g.Lon, g.OSMID, g.Offset, g.Target, g.BaseTime, g.LengthM, g.RoadClass} {
		if err := binary.Read(br, binary.LittleEndian, array); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrCorrupt, err)
		}
	}
	if err := g.validateCSR(); err != nil {
		return nil, err
	}
	return g, nil
}

func readHeader(r io.Reader) (numVertices, numEdges uint32, err error) {
	got := make([]byte, len(magic))
	if _, err := io.ReadFull(r, got); err != nil || string(got) != magic {
		return 0, 0, fmt.Errorf("%w: missing %q header", ErrCorrupt, magic[:7])
	}
	counts := make([]uint32, 2)
	if err := binary.Read(r, binary.LittleEndian, counts); err != nil {
		return 0, 0, fmt.Errorf("%w: %w", ErrCorrupt, err)
	}
	if counts[0] > maxElements || counts[1] > maxElements {
		return 0, 0, fmt.Errorf("%w: %d vertices, %d edges exceed the %d limit", ErrCorrupt, counts[0], counts[1], maxElements)
	}
	return counts[0], counts[1], nil
}

func (g *Graph) validateCSR() error {
	n, m := int32(g.NumVertices()), int32(g.NumEdges())
	if g.Offset[0] != 0 || g.Offset[n] != m {
		return fmt.Errorf("%w: offsets must run from 0 to %d", ErrCorrupt, m)
	}
	for v := range n {
		if g.Offset[v] > g.Offset[v+1] {
			return fmt.Errorf("%w: offsets decrease at vertex %d", ErrCorrupt, v)
		}
	}
	for e, t := range g.Target {
		if t < 0 || t >= n || !(g.BaseTime[e] >= 0) || !(g.LengthM[e] >= 0) {
			return fmt.Errorf("%w: edge %d has target %d or a negative weight", ErrCorrupt, e, t)
		}
	}
	return nil
}
