// Tests for the Open-Meteo client against a local httptest server; no test touches the real network.

package flood_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

func fakeOpenMeteo(t *testing.T, status int, body string, seen *url.Values) *flood.OpenMeteo {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = r.URL.Query()
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return &flood.OpenMeteo{HTTP: srv.Client(), ForecastURL: srv.URL, ArchiveURL: srv.URL}
}

func TestFetchArchiveSendsGridAndDates(t *testing.T) {
	var q url.Values
	c := fakeOpenMeteo(t, http.StatusOK, `[]`, &q)
	grid := []geo.Point{{Lat: 24.85, Lon: 66.95}, {Lat: 25.05, Lon: 67.25}}

	body, err := c.FetchArchive(context.Background(), grid,
		time.Date(2020, 8, 20, 0, 0, 0, 0, time.UTC), time.Date(2020, 8, 31, 0, 0, 0, 0, time.UTC))

	if err != nil || string(body) != `[]` {
		t.Fatalf("FetchArchive = %q, %v", body, err)
	}
	want := map[string]string{
		"latitude": "24.8500,25.0500", "longitude": "66.9500,67.2500", "hourly": "precipitation",
		"start_date": "2020-08-20", "end_date": "2020-08-31", "timezone": "Asia/Karachi",
	}
	for key, value := range want {
		if q.Get(key) != value {
			t.Errorf("query %s = %q, want %q", key, q.Get(key), value)
		}
	}
}

func TestFetchRecentAsksForPastHours(t *testing.T) {
	var q url.Values
	c := fakeOpenMeteo(t, http.StatusOK, `{}`, &q)

	if _, err := c.FetchRecent(context.Background(), flood.KarachiGrid(), 3); err != nil {
		t.Fatal(err)
	}

	if q.Get("past_hours") != "3" || strings.Count(q.Get("latitude"), ",") != 8 {
		t.Errorf("query = %v, want past_hours=3 and 9 grid points", q)
	}
}

func TestFetchReportsHTTPErrors(t *testing.T) {
	var q url.Values
	c := fakeOpenMeteo(t, http.StatusTooManyRequests, `{"reason":"rate limited"}`, &q)

	_, err := c.FetchRecent(context.Background(), flood.KarachiGrid(), 3)

	if err == nil || !strings.Contains(err.Error(), "429") || !strings.Contains(err.Error(), "rate limited") {
		t.Errorf("err = %v, want HTTP 429 with the server's reason", err)
	}
}

func TestFetchRejectsOversizedResponse(t *testing.T) {
	var q url.Values
	c := fakeOpenMeteo(t, http.StatusOK, strings.Repeat("x", 4<<20+1), &q)

	if _, err := c.FetchRecent(context.Background(), flood.KarachiGrid(), 3); err == nil {
		t.Error("accepted a response over the size cap")
	}
}
