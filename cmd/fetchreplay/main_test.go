// Tests for fetchreplay against a fake Open-Meteo server. Internal test (package main) because a command exposes no
// importable API.

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
)

const oneHour = `{"latitude":24.9,"longitude":67.1,"utc_offset_seconds":18000,
  "hourly":{"time":["2020-08-27T13:00"],"precipitation":[16.8]}}`

func fakeClient(t *testing.T, body string) *flood.OpenMeteo {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return &flood.OpenMeteo{HTTP: srv.Client(), ArchiveURL: srv.URL, ForecastURL: srv.URL}
}

func TestRunWritesEveryReplayWindow(t *testing.T) {
	out := t.TempDir()

	if err := run(context.Background(), fakeClient(t, oneHour), out); err != nil {
		t.Fatalf("run: %v", err)
	}

	for _, name := range []string{"2020.json", "2022.json"} {
		got, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || string(got) != oneHour {
			t.Errorf("%s = %q, %v; want the server's response saved verbatim", name, got, err)
		}
	}
}

func TestRunRefusesToSaveInvalidRain(t *testing.T) {
	out := t.TempDir()

	err := run(context.Background(), fakeClient(t, `{"error":true}`), out)

	if entries, _ := os.ReadDir(out); err == nil || len(entries) != 0 {
		t.Errorf("run = %v with %d files written, want an error and nothing saved", err, len(entries))
	}
}
