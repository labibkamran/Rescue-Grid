// Objective O2 on real data: the Karachi graph, the committed hotspots and the 2022 replay. The dry first hour must
// close nothing and the 24 July peak must close hotspot roads. Skipped with -short because it parses the extract.

package flood_test

import (
	"context"
	"io"
	"os"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

func TestReplay2022ClosesHotspotRoadsAtPeak(t *testing.T) {
	if testing.Short() {
		t.Skip("parses the full Karachi extract")
	}
	res, err := osmload.LoadFile(context.Background(), "../../karachi-map/planet_66.757,24.774_67.443,25.126.osm.pbf")
	if err != nil {
		t.Fatal(err)
	}
	g, _ := res.Graph.LargestComponent()
	hotspots := mustRead(t, "../../data/hotspots.geojson", flood.ReadHotspots)
	rain := mustRead(t, "../../data/replay/2022.json", flood.ReadOpenMeteo)
	model := flood.NewModel(g, rain.Points, hotspots)
	peak := hourOfPeak(rain)

	dry, err := model.Snapshot(rain.Trailing(0, 3), rain.Times[0])
	if err != nil {
		t.Fatal(err)
	}
	wet, err := model.Snapshot(rain.Trailing(peak, 3), rain.Times[peak])
	if err != nil {
		t.Fatal(err)
	}

	closedDry, closedWet, slowWet := count(dry), count(wet), slowCount(wet)
	t.Logf("hotspot edges %d; first hour closed %d; peak %v closed %d, slowed above 2x %d",
		model.HotspotEdges(), closedDry, rain.Times[peak], closedWet, slowWet)
	if closedDry != 0 || closedWet == 0 {
		t.Errorf("closed edges: %d in the dry first hour, %d at the peak; want 0 and some", closedDry, closedWet)
	}
}

func mustRead[T any](t *testing.T, path string, read func(io.Reader) (T, error)) T {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	v, err := read(f)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return v
}

func hourOfPeak(rain *flood.RainSeries) int {
	best, bestMM := 0, 0.0
	for h := range rain.Times {
		for _, mm := range rain.Trailing(h, 3) {
			if mm > bestMM {
				best, bestMM = h, mm
			}
		}
	}
	return best
}

func count(s *flood.Snapshot) int {
	n := 0
	for e := range s.Multiplier {
		if s.IsClosed(int32(e)) {
			n++
		}
	}
	return n
}

func slowCount(s *flood.Snapshot) int {
	n := 0
	for e, m := range s.Multiplier {
		if m > 2 && !s.IsClosed(int32(e)) {
			n++
		}
	}
	return n
}
