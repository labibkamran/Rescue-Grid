// Tests for parsing Open-Meteo precipitation. The fixture is real archive data for two grid cells on 27 August 2020,
// 06:00 to 17:00 Karachi time, covering the city's record-rain peak.

package flood_test

import (
	"errors"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

func readFixture(t *testing.T) *flood.RainSeries {
	t.Helper()
	f, err := os.Open("testdata/openmeteo_2020-08-27.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	series, err := flood.ReadOpenMeteo(f)
	if err != nil {
		t.Fatalf("ReadOpenMeteo: %v", err)
	}
	return series
}

func TestReadOpenMeteoParsesLocationsAndLocalTimes(t *testing.T) {
	series := readFixture(t)

	if len(series.Points) != 2 || len(series.Times) != 12 || len(series.MM[1]) != 12 {
		t.Fatalf("got %d points, %d hours", len(series.Points), len(series.Times))
	}
	if series.Points[1] != (geo.Point{Lat: 25.06151, Lon: 67.11207}) {
		t.Errorf("point 1 = %v, want 25.06151,67.11207", series.Points[1])
	}
	if want := time.Date(2020, 8, 27, 1, 0, 0, 0, time.UTC); !series.Times[0].Equal(want) {
		t.Errorf("first hour = %v, want 06:00 Karachi = %v", series.Times[0], want)
	}
}

func TestTrailingSumsTheLastHours(t *testing.T) {
	series := readFixture(t)

	got := series.Trailing(7, 3)

	if math.Abs(got[1]-35.4) > 1e-9 || math.Abs(got[0]-1.3) > 1e-9 {
		t.Errorf("3-hour rain at 13:00 = %v, want [1.3 35.4]", got)
	}
}

func TestTrailingClipsAtSeriesStart(t *testing.T) {
	series := readFixture(t)

	if got := series.Trailing(0, 3); got[0] != 0 || got[1] != 0 {
		t.Errorf("Trailing(0, 3) = %v, want only hour 0 summed", got)
	}
}

func TestReadOpenMeteoAcceptsSingleLocationObjectAndNulls(t *testing.T) {
	in := `{"latitude":24.9,"longitude":67.1,"utc_offset_seconds":18000,
	        "hourly":{"time":["2022-07-24T14:00","2022-07-24T15:00"],"precipitation":[null,12.5]}}`

	series, err := flood.ReadOpenMeteo(strings.NewReader(in))

	if err != nil || len(series.Points) != 1 || series.MM[0][0] != 0 || series.MM[0][1] != 12.5 {
		t.Errorf("ReadOpenMeteo = %+v, %v; want one point with [0 12.5]", series, err)
	}
}

func TestReadOpenMeteoRejectsBadData(t *testing.T) {
	loc := func(times, rain string) string {
		return `{"latitude":24.9,"longitude":67.1,"utc_offset_seconds":0,"hourly":{"time":` + times + `,"precipitation":` + rain + `}}`
	}
	tests := []struct {
		name, json string
	}{
		{"empty array", `[]`},
		{"error body without hourly data", `{"error":true,"reason":"Parameter mismatch"}`},
		{"negative rain", loc(`["2022-07-24T14:00"]`, `[-1]`)},
		{"bad time", loc(`["24 July"]`, `[1]`)},
		{"length mismatch", loc(`["2022-07-24T14:00","2022-07-24T15:00"]`, `[1]`)},
		{"time axes differ", `[` + loc(`["2022-07-24T14:00"]`, `[1]`) + `,` + loc(`["2022-07-24T15:00"]`, `[1]`) + `]`},
		{"not json", `rain`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := flood.ReadOpenMeteo(strings.NewReader(tt.json))

			if !errors.Is(err, flood.ErrInvalidRain) {
				t.Errorf("err = %v, want ErrInvalidRain", err)
			}
		})
	}
}
