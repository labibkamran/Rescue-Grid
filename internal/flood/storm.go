// Storm scripts a rain event for demos that need no network: a rain cell crosses the city from west to east while
// its strength rises and falls. Rain at grid point p in hour h is peak * sin(pi * (h + 0.5) / hours) *
// exp(-((lon_p - centre_h) / 0.12)^2), with the centre moving linearly from 66.90 to 67.30 E. It is deterministic,
// so a storm scenario replays identically (A4). Peak is the heaviest hourly rain at the cell centre, in mm.

package flood

import (
	"fmt"
	"math"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

const (
	stormWestLon   = 66.90
	stormEastLon   = 67.30
	stormWidthDeg  = 0.12
	MaxStormPeakMM = 150
)

func Storm(grid []geo.Point, start time.Time, peakMMPerHour float64, hours int) (*RainSeries, error) {
	if !(peakMMPerHour >= 0 && peakMMPerHour <= MaxStormPeakMM) || hours < 1 || len(grid) == 0 {
		return nil, fmt.Errorf("%w: storm needs 0..%d mm/h, at least one hour and a grid", ErrInvalidRain, MaxStormPeakMM)
	}
	s := &RainSeries{Points: grid, MM: make([][]float64, len(grid))}
	for h := range hours {
		s.Times = append(s.Times, start.Add(time.Duration(h)*time.Hour))
	}
	for p, point := range grid {
		s.MM[p] = make([]float64, hours)
		for h := range hours {
			envelope := math.Sin(math.Pi * (float64(h) + 0.5) / float64(hours))
			centre := stormWestLon + (stormEastLon-stormWestLon)*float64(h)/float64(max(hours-1, 1))
			offset := (point.Lon - centre) / stormWidthDeg
			s.MM[p][h] = peakMMPerHour * envelope * math.Exp(-offset*offset)
		}
	}
	return s, nil
}
