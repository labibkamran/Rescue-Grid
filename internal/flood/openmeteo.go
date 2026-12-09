// OpenMeteo fetches hourly precipitation for the rain grid from the Open-Meteo forecast API (live mode) and its
// historical weather API (replay files, fetched once into data/replay/ so demos run offline). Both need no key for
// non-commercial use. Responses are returned raw so they can be cached byte for byte and parsed with ReadOpenMeteo.
// Every request has a timeout, a non-200 status is an error, and bodies over maxResponseBytes are rejected.
//
// KarachiGrid is a 3 x 3 grid at 0.1 to 0.15 degree spacing over the city core, matching the resolution the archive
// serves; roads outside it take the nearest grid point.

package flood

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

const (
	forecastURL      = "https://api.open-meteo.com/v1/forecast"
	archiveURL       = "https://archive-api.open-meteo.com/v1/archive"
	requestTimeout   = 20 * time.Second
	maxResponseBytes = 4 << 20
	karachiZone      = "Asia/Karachi"
)

func KarachiGrid() []geo.Point {
	var grid []geo.Point
	for _, lat := range []float64{24.85, 24.95, 25.05} {
		for _, lon := range []float64{66.95, 67.10, 67.25} {
			grid = append(grid, geo.Point{Lat: lat, Lon: lon})
		}
	}
	return grid
}

type OpenMeteo struct {
	HTTP        *http.Client
	ForecastURL string
	ArchiveURL  string
}

func NewOpenMeteo() *OpenMeteo {
	return &OpenMeteo{HTTP: &http.Client{Timeout: requestTimeout}, ForecastURL: forecastURL, ArchiveURL: archiveURL}
}

func (c *OpenMeteo) FetchArchive(ctx context.Context, grid []geo.Point, first, last time.Time) ([]byte, error) {
	q := gridQuery(grid)
	q.Set("start_date", first.Format(time.DateOnly))
	q.Set("end_date", last.Format(time.DateOnly))
	return c.get(ctx, c.ArchiveURL, q)
}

func (c *OpenMeteo) FetchRecent(ctx context.Context, grid []geo.Point, pastHours int) ([]byte, error) {
	q := gridQuery(grid)
	q.Set("past_hours", strconv.Itoa(pastHours))
	q.Set("forecast_hours", "1")
	return c.get(ctx, c.ForecastURL, q)
}

func gridQuery(grid []geo.Point) url.Values {
	lats, lons := make([]string, len(grid)), make([]string, len(grid))
	for i, p := range grid {
		lats[i] = strconv.FormatFloat(p.Lat, 'f', 4, 64)
		lons[i] = strconv.FormatFloat(p.Lon, 'f', 4, 64)
	}
	q := url.Values{}
	q.Set("latitude", strings.Join(lats, ","))
	q.Set("longitude", strings.Join(lons, ","))
	q.Set("hourly", "precipitation")
	q.Set("timezone", karachiZone)
	return q
}

func (c *OpenMeteo) get(ctx context.Context, base string, q url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("open-meteo: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("open-meteo: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo: HTTP %d: %.200s", resp.StatusCode, body)
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("open-meteo: response exceeds %d bytes", maxResponseBytes)
	}
	return body, nil
}
