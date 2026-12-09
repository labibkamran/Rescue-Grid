// RainSeries is hourly precipitation at a few grid points over the city, as returned by the Open-Meteo forecast and
// historical weather APIs (one JSON object for one location, an array for several). Every point must share the same
// hourly time axis, and a location without hourly data (such as an error body) is rejected; times are read in the
// response's own UTC offset. A null value is a missing hour and counts as
// 0 mm, the conservative choice for a flood model; negative or non-finite values are rejected. Trailing sums the
// last few hours per point, the quantity hotspot thresholds are written in.

package flood

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

const openMeteoTimeLayout = "2006-01-02T15:04"

var ErrInvalidRain = errors.New("invalid rain data")

type RainSeries struct {
	Points []geo.Point
	Times  []time.Time
	MM     [][]float64
}

type openMeteoLocation struct {
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	UTCOffsetSeconds int     `json:"utc_offset_seconds"`
	Hourly           struct {
		Time          []string   `json:"time"`
		Precipitation []*float64 `json:"precipitation"`
	} `json:"hourly"`
}

func ReadOpenMeteo(r io.Reader) (*RainSeries, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read rain: %w", err)
	}
	var locations []openMeteoLocation
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && trimmed[0] == '{' {
		raw = append(append([]byte{'['}, trimmed...), ']')
	}
	if err := json.Unmarshal(raw, &locations); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRain, err)
	}
	if len(locations) == 0 {
		return nil, fmt.Errorf("%w: no locations", ErrInvalidRain)
	}
	series := &RainSeries{}
	for i, loc := range locations {
		if err := series.add(loc); err != nil {
			return nil, fmt.Errorf("location %d: %w", i, err)
		}
	}
	return series, nil
}

func (s *RainSeries) add(loc openMeteoLocation) error {
	if len(loc.Hourly.Time) == 0 {
		return fmt.Errorf("%w: no hourly data", ErrInvalidRain)
	}
	times, err := parseTimes(loc.Hourly.Time, time.FixedZone("", loc.UTCOffsetSeconds))
	if err != nil {
		return err
	}
	if s.Times == nil {
		s.Times = times
	}
	if !slices.EqualFunc(times, s.Times, time.Time.Equal) || len(loc.Hourly.Precipitation) != len(times) {
		return fmt.Errorf("%w: time axis differs from the first location", ErrInvalidRain)
	}
	mm := make([]float64, len(times))
	for h, v := range loc.Hourly.Precipitation {
		if v != nil && (*v < 0 || math.IsInf(*v, 0) || math.IsNaN(*v)) {
			return fmt.Errorf("%w: precipitation %v at hour %d", ErrInvalidRain, *v, h)
		}
		if v != nil {
			mm[h] = *v
		}
	}
	s.Points = append(s.Points, geo.Point{Lat: loc.Latitude, Lon: loc.Longitude})
	s.MM = append(s.MM, mm)
	return nil
}

func parseTimes(raw []string, zone *time.Location) ([]time.Time, error) {
	times := make([]time.Time, len(raw))
	for i, text := range raw {
		t, err := time.ParseInLocation(openMeteoTimeLayout, text, zone)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidRain, err)
		}
		times[i] = t
	}
	return times, nil
}

func (s *RainSeries) Trailing(hour, hours int) []float64 {
	sums := make([]float64, len(s.Points))
	for p, mm := range s.MM {
		for h := max(0, hour-hours+1); h <= hour && h < len(mm); h++ {
			sums[p] += mm[h]
		}
	}
	return sums
}
