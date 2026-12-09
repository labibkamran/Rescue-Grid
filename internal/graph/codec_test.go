// Tests for the graph.bin round trip and rejection of corrupted files.

package graph_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

func encoded(t *testing.T) (*graph.Graph, []byte) {
	t.Helper()
	edges := []graph.Edge{
		{From: 0, To: 1, LengthM: 120, BaseTimeS: 7.2, Class: graph.Primary},
		{From: 1, To: 2, LengthM: 80, BaseTimeS: 9.6, Class: graph.Residential},
		{From: 2, To: 0, LengthM: 50, BaseTimeS: 3, Class: graph.Service},
	}
	g, err := graph.Build(vertices(3), edges)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	var buf bytes.Buffer
	if err := g.Encode(&buf); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return g, buf.Bytes()
}

func TestDecodeRestoresEncodedGraph(t *testing.T) {
	want, data := encoded(t)

	got, err := graph.Decode(bytes.NewReader(data))

	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip changed the graph:\n got %+v\nwant %+v", got, want)
	}
}

func TestDecodeRejectsCorruptFiles(t *testing.T) {
	_, valid := encoded(t)
	tests := []struct {
		name string
		data []byte
	}{
		{"empty file", nil},
		{"wrong magic", append([]byte("NOTGRAPH"), valid[8:]...)},
		{"truncated arrays", valid[:len(valid)-5]},
		{"huge vertex count", withUint32(valid, 8, 1<<30)},
		{"target out of range", withTarget(valid, 3, 9)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := graph.Decode(bytes.NewReader(tt.data))

			if !errors.Is(err, graph.ErrCorrupt) {
				t.Errorf("err = %v, want ErrCorrupt", err)
			}
		})
	}
}

func withUint32(data []byte, at int, value uint32) []byte {
	out := bytes.Clone(data)
	binary.LittleEndian.PutUint32(out[at:], value)
	return out
}

func withTarget(data []byte, numVertices int, value uint32) []byte {
	const headerBytes = 16
	targetsAt := headerBytes + numVertices*(8+8+8) + (numVertices+1)*4
	return withUint32(data, targetsAt, value)
}
