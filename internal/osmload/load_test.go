// Integration test: load the committed Karachi extract. Skipped with -short because it parses a 13 MB file.
// The expected vertex count, 205,120, comes from an independent pyosmium pass with the same tag and access rules.

package osmload_test

import (
	"context"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/osmload"
)

const karachiPBF = "../../karachi-map/planet_66.757,24.774_67.443,25.126.osm.pbf"

func TestLoadFileBuildsKarachiGraph(t *testing.T) {
	if testing.Short() {
		t.Skip("parses the full Karachi extract")
	}

	res, err := osmload.LoadFile(context.Background(), karachiPBF)

	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	g := res.Graph
	t.Logf("V=%d E=%d skipped=%d", g.NumVertices(), g.NumEdges(), res.SkippedRoads)
	if g.NumVertices() != 205_120 {
		t.Errorf("V = %d, want 205,120", g.NumVertices())
	}
	if g.NumEdges() < 2*g.NumVertices() || g.NumEdges() > 3*g.NumVertices() {
		t.Errorf("E = %d is outside 2V..3V for a road network", g.NumEdges())
	}
	if res.SkippedRoads != 0 {
		t.Errorf("skipped %d roads, want 0 (every road node is in the extract)", res.SkippedRoads)
	}
}

func TestLoadFileReportsMissingFile(t *testing.T) {
	_, err := osmload.LoadFile(context.Background(), "testdata/does-not-exist.pbf")

	if err == nil {
		t.Error("LoadFile succeeded on a missing file")
	}
}
