// Hotspots are places that flood first: underpasses, and road bridges over nullahs and rivers (assumption A3). Each
// one has a rain threshold at which it turns slow and a higher one at which it closes, measured as rain over the
// last three hours at the nearest rain grid point. They are read from a GeoJSON FeatureCollection of Points
// (data/hotspots.geojson) whose properties carry name, kind, slowAtMM, closeAtMM and radiusM. The file is external
// input, so ReadHotspots rejects unknown kinds, coordinates out of range and thresholds that are not
// 0 < slowAtMM < closeAtMM with a positive radius.

package flood

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

type HotspotKind string

const (
	Underpass      HotspotKind = "underpass"
	NullahCrossing HotspotKind = "nullah_crossing"
	RiverCrossing  HotspotKind = "river_crossing"
)

type Hotspot struct {
	Name      string
	Kind      HotspotKind
	Point     geo.Point
	SlowAtMM  float64
	CloseAtMM float64
	RadiusM   float64
}

var ErrInvalidHotspot = errors.New("invalid hotspot")

type hotspotFile struct {
	Features []struct {
		Geometry struct {
			Type        string     `json:"type"`
			Coordinates [2]float64 `json:"coordinates"`
		} `json:"geometry"`
		Properties struct {
			Name      string      `json:"name"`
			Kind      HotspotKind `json:"kind"`
			SlowAtMM  float64     `json:"slowAtMM"`
			CloseAtMM float64     `json:"closeAtMM"`
			RadiusM   float64     `json:"radiusM"`
		} `json:"properties"`
	} `json:"features"`
}

func ReadHotspots(r io.Reader) ([]Hotspot, error) {
	var file hotspotFile
	if err := json.NewDecoder(r).Decode(&file); err != nil {
		return nil, fmt.Errorf("read hotspots: %w", err)
	}
	hotspots := make([]Hotspot, 0, len(file.Features))
	for i, f := range file.Features {
		p := f.Properties
		h := Hotspot{
			Name: p.Name, Kind: p.Kind, SlowAtMM: p.SlowAtMM, CloseAtMM: p.CloseAtMM, RadiusM: p.RadiusM,
			Point: geo.Point{Lat: f.Geometry.Coordinates[1], Lon: f.Geometry.Coordinates[0]},
		}
		if err := validateHotspot(f.Geometry.Type, h); err != nil {
			return nil, fmt.Errorf("hotspot %d (%s): %w", i, p.Name, err)
		}
		hotspots = append(hotspots, h)
	}
	return hotspots, nil
}

func validateHotspot(geometryType string, h Hotspot) error {
	switch {
	case geometryType != "Point":
		return fmt.Errorf("%w: geometry %q, want Point", ErrInvalidHotspot, geometryType)
	case h.Kind != Underpass && h.Kind != NullahCrossing && h.Kind != RiverCrossing:
		return fmt.Errorf("%w: unknown kind %q", ErrInvalidHotspot, h.Kind)
	case h.Point.Lat < -90 || h.Point.Lat > 90 || h.Point.Lon < -180 || h.Point.Lon > 180:
		return fmt.Errorf("%w: coordinates out of range", ErrInvalidHotspot)
	case !(h.SlowAtMM > 0 && h.SlowAtMM < h.CloseAtMM) || !(h.RadiusM > 0):
		return fmt.Errorf("%w: need 0 < slowAtMM < closeAtMM and radiusM > 0", ErrInvalidHotspot)
	}
	return nil
}
