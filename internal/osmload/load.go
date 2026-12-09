// LoadFile reads an OSM PBF extract in two passes: the first keeps drivable ways and records which nodes they use,
// the second keeps coordinates only for those nodes. The extract holds about 1.2 million nodes but roads use about
// 400,000, so the second pass filters at decode time instead of holding every node. Decoding runs on all CPUs
// (osmpbf decodes blocks in parallel); filter functions only read shared maps, which is safe without locks.

package osmload

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/paulmach/osm"
	"github.com/paulmach/osm/osmpbf"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
)

func LoadFile(ctx context.Context, path string) (BuildResult, error) {
	roads, err := readRoads(ctx, path)
	if err != nil {
		return BuildResult{}, err
	}
	coords, err := readCoords(ctx, path, usedNodes(roads))
	if err != nil {
		return BuildResult{}, err
	}
	return BuildGraph(roads, coords)
}

func readRoads(ctx context.Context, path string) ([]Road, error) {
	var roads []Road
	err := scanFile(ctx, path, func(s *osmpbf.Scanner) {
		s.SkipNodes, s.SkipRelations = true, true
		s.FilterWay = func(w *osm.Way) bool { _, ok := RoadFromWay(w); return ok }
	}, func(obj osm.Object) {
		if r, ok := RoadFromWay(obj.(*osm.Way)); ok {
			roads = append(roads, r)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("read ways: %w", err)
	}
	return roads, nil
}

func readCoords(ctx context.Context, path string, needed map[osm.NodeID]bool) (map[osm.NodeID]geo.Point, error) {
	coords := make(map[osm.NodeID]geo.Point, len(needed))
	err := scanFile(ctx, path, func(s *osmpbf.Scanner) {
		s.SkipWays, s.SkipRelations = true, true
		s.FilterNode = func(n *osm.Node) bool { return needed[n.ID] }
	}, func(obj osm.Object) {
		n := obj.(*osm.Node)
		coords[n.ID] = geo.Point{Lat: n.Lat, Lon: n.Lon}
	})
	if err != nil {
		return nil, fmt.Errorf("read nodes: %w", err)
	}
	return coords, nil
}

func usedNodes(roads []Road) map[osm.NodeID]bool {
	needed := make(map[osm.NodeID]bool)
	for _, r := range roads {
		for _, id := range r.Nodes {
			needed[id] = true
		}
	}
	return needed
}

func scanFile(ctx context.Context, path string, configure func(*osmpbf.Scanner), visit func(osm.Object)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := osmpbf.New(ctx, f, runtime.GOMAXPROCS(0))
	defer scanner.Close()
	configure(scanner)
	for scanner.Scan() {
		visit(scanner.Object())
	}
	return scanner.Err()
}
