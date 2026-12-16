// Write and Read store depots as a JSON array (data/depots.json, written by cmd/ingest). As with facilities, road
// vertices are not stored, and Read rejects unknown kinds, out-of-range coordinates and duplicate IDs because the
// file is external input.

package depot

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

var ErrInvalid = errors.New("invalid depot")

func Write(w io.Writer, ds []Depot) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(ds); err != nil {
		return fmt.Errorf("write depots: %w", err)
	}
	return nil
}

func Read(r io.Reader) ([]Depot, error) {
	var ds []Depot
	if err := json.NewDecoder(r).Decode(&ds); err != nil {
		return nil, fmt.Errorf("read depots: %w", err)
	}
	seen := make(map[int]bool, len(ds))
	for i, d := range ds {
		if err := validate(d); err != nil {
			return nil, fmt.Errorf("depot %d: %w", i, err)
		}
		if seen[d.ID] {
			return nil, fmt.Errorf("depot %d: %w: duplicate id %d", i, ErrInvalid, d.ID)
		}
		seen[d.ID] = true
		ds[i].Vertex = -1
	}
	return ds, nil
}

func validate(d Depot) error {
	switch {
	case d.Kind != Ambulance && d.Kind != Boat:
		return fmt.Errorf("%w: unknown kind %q", ErrInvalid, d.Kind)
	case d.Lat < -90 || d.Lat > 90 || d.Lon < -180 || d.Lon > 180:
		return fmt.Errorf("%w: coordinates (%v, %v) out of range", ErrInvalid, d.Lat, d.Lon)
	}
	return nil
}
