// Command fetchreplay downloads hourly precipitation for the monsoon replays from the Open-Meteo historical weather
// API, once, into data/replay/2020.json and data/replay/2022.json, so replay mode runs offline. The windows cover the
// main events in the archive data: 24 to 28 August 2020 (the record rainfall of 27 August) and 23 to 26 July 2022
// (the heaviest days of that season in the archive, about 100 mm in three hours on 24 July). Each response is
// checked with flood.ReadOpenMeteo before it is written, and written to a temporary file then renamed.
//
//	go run ./cmd/fetchreplay [-out data/replay]
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
)

type window struct {
	name        string
	first, last time.Time
}

var windows = []window{
	{"2020", date(2020, time.August, 24), date(2020, time.August, 28)},
	{"2022", date(2022, time.July, 23), date(2022, time.July, 26)},
}

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func main() {
	out := flag.String("out", filepath.Join("data", "replay"), "output directory")
	flag.Parse()
	if err := run(context.Background(), flood.NewOpenMeteo(), *out); err != nil {
		slog.Error("fetch replay failed", "err", err)
		os.Exit(2)
	}
}

func run(ctx context.Context, client *flood.OpenMeteo, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for _, w := range windows {
		body, err := client.FetchArchive(ctx, flood.KarachiGrid(), w.first, w.last)
		if err != nil {
			return fmt.Errorf("replay %s: %w", w.name, err)
		}
		series, err := flood.ReadOpenMeteo(bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("replay %s: %w", w.name, err)
		}
		if err := writeAtomic(filepath.Join(outDir, w.name+".json"), body); err != nil {
			return err
		}
		slog.Info("replay saved", "name", w.name, "points", len(series.Points), "hours", len(series.Times))
	}
	return nil
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
