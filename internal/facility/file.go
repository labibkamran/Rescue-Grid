// Write and Read store facilities as a JSON array (data/facilities.json, written by cmd/ingest). Road vertices are
// not stored: the server snaps facilities to the graph it loaded, so the file stays valid when the graph is rebuilt.
// Read rejects unknown kinds, out-of-range coordinates, non-positive capacity and duplicate IDs, because the file is
// external input and dispatch would otherwise trust a broken capacity constraint.

package facility

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

var ErrInvalid = errors.New("invalid facility")

func Write(w io.Writer, fs []Facility) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(fs); err != nil {
		return fmt.Errorf("write facilities: %w", err)
	}
	return nil
}

func Read(r io.Reader) ([]Facility, error) {
	var fs []Facility
	if err := json.NewDecoder(r).Decode(&fs); err != nil {
		return nil, fmt.Errorf("read facilities: %w", err)
	}
	seen := make(map[int]bool, len(fs))
	for i, f := range fs {
		if err := validate(f); err != nil {
			return nil, fmt.Errorf("facility %d: %w", i, err)
		}
		if seen[f.ID] {
			return nil, fmt.Errorf("facility %d: %w: duplicate id %d", i, ErrInvalid, f.ID)
		}
		seen[f.ID] = true
		fs[i].Vertex = -1
	}
	return fs, nil
}

func validate(f Facility) error {
	switch {
	case f.Kind != Hospital && f.Kind != Camp:
		return fmt.Errorf("%w: unknown kind %q", ErrInvalid, f.Kind)
	case f.Lat < -90 || f.Lat > 90 || f.Lon < -180 || f.Lon > 180:
		return fmt.Errorf("%w: coordinates (%v, %v) out of range", ErrInvalid, f.Lat, f.Lon)
	case f.Capacity <= 0:
		return fmt.Errorf("%w: capacity %d must be positive", ErrInvalid, f.Capacity)
	}
	return nil
}
