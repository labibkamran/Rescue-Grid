// Tests for GET /api/flood on the hand-made test graph: the two-way road 0 <-> 1 under 30 cm of water, the one-way
// road 1 -> 2 closed.

package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/api"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
)

type floodBody struct {
	Version     uint64          `json:"version"`
	SlowRoads   int             `json:"slowRoads"`
	ClosedRoads int             `json:"closedRoads"`
	Roads       json.RawMessage `json:"roads"`
}

func TestFloodLayerListsSlowAndClosedRoadsOnce(t *testing.T) {
	deps := testDeps(t)
	snap := flood.DrySnapshot(deps.Graph.NumEdges(), time.Time{})
	snap.Multiplier = []float32{5, 5, flood.Closed()}
	snap.DepthCM = []float32{30, 30, 60}
	deps.Flood.Publish(snap)
	var body floodBody

	code := get(t, api.New(deps), "/api/flood", &body)

	if code != http.StatusOK || body.Version != 1 || body.SlowRoads != 1 || body.ClosedRoads != 1 {
		t.Errorf("= %d %+v, want version 1 with one slow and one closed road", code, body)
	}
}

func TestFloodLayerOfDryCityHasEmptyLines(t *testing.T) {
	var body floodBody

	get(t, api.New(testDeps(t)), "/api/flood", &body)

	want := `{"type":"FeatureCollection","features":[` +
		`{"type":"Feature","properties":{"state":"slow"},"geometry":{"type":"MultiLineString","coordinates":[]}},` +
		`{"type":"Feature","properties":{"state":"closed"},"geometry":{"type":"MultiLineString","coordinates":[]}}]}`
	if string(body.Roads) != want {
		t.Errorf("roads = %s, want %s", body.Roads, want)
	}
}
