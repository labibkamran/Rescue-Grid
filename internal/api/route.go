// Route endpoints. Query parameters are untrusted: coordinates must be finite and in range, algorithm names come
// from an allowlist, and a point farther than maxSnapM from every road is rejected instead of being routed from a
// distant vertex. Path geometry follows the graph's vertices, one straight segment per edge.

package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const maxSnapM = 1000

type RouteResponse struct {
	Algo             string   `json:"algo"`
	TravelTimeSec    float64  `json:"travelTimeSec"`
	LengthM          float64  `json:"lengthM"`
	VerticesExpanded int      `json:"verticesExpanded"`
	RuntimeMs        float64  `json:"runtimeMs"`
	Path             Geometry `json:"path"`
}

type errorBody struct {
	Error string `json:"error"`
}

func (s *Server) handleRoute(w http.ResponseWriter, r *http.Request) {
	from, to, err := s.snapPair(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	algo := r.URL.Query().Get("algo")
	start := time.Now()
	var tree *route.Tree
	switch algo {
	case "", "astar":
		algo, tree = "astar", s.astar.Search(from, to, route.BaseTime(s.deps.Graph))
	case "dijkstra":
		tree = route.Dijkstra(s.deps.Graph, from, to, route.BaseTime(s.deps.Graph))
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("algo must be dijkstra or astar, got %q", algo))
		return
	}
	s.writeRoute(w, algo, tree, to, time.Since(start))
}

func (s *Server) writeRoute(w http.ResponseWriter, algo string, tree *route.Tree, to int32, runtime time.Duration) {
	vertices, edges, ok := tree.PathTo(to)
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("no open road connects these points"))
		return
	}
	writeJSON(w, http.StatusOK, s.routeResponse(algo, tree, vertices, edges, runtime))
}

func (s *Server) routeResponse(algo string, tree *route.Tree, vertices, edges []int32, runtime time.Duration) RouteResponse {
	g := s.deps.Graph
	lengthM := 0.0
	for _, e := range edges {
		lengthM += float64(g.LengthM[e])
	}
	line := make([][2]float64, len(vertices))
	for i, v := range vertices {
		line[i] = [2]float64{g.Lon[v], g.Lat[v]}
	}
	return RouteResponse{
		Algo:             algo,
		TravelTimeSec:    tree.Dist[vertices[len(vertices)-1]],
		LengthM:          lengthM,
		VerticesExpanded: tree.Settled,
		RuntimeMs:        float64(runtime.Microseconds()) / 1000,
		Path:             Geometry{Type: "LineString", Coordinates: line},
	}
}

func (s *Server) snapPair(r *http.Request) (from, to int32, err error) {
	if from, err = s.snapParam(r, "from"); err != nil {
		return 0, 0, err
	}
	if to, err = s.snapParam(r, "to"); err != nil {
		return 0, 0, err
	}
	return from, to, nil
}

func (s *Server) snapParam(r *http.Request, name string) (int32, error) {
	p, err := parseLatLon(r.URL.Query().Get(name))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	v, distM, found := s.index.Nearest(p)
	if !found || distM > maxSnapM {
		return 0, fmt.Errorf("%s: no road within %d m of %v,%v", name, maxSnapM, p.Lat, p.Lon)
	}
	return v, nil
}

func parseLatLon(raw string) (geo.Point, error) {
	latText, lonText, ok := strings.Cut(raw, ",")
	if !ok {
		return geo.Point{}, fmt.Errorf("want lat,lon, got %q", raw)
	}
	lat, errLat := strconv.ParseFloat(strings.TrimSpace(latText), 64)
	lon, errLon := strconv.ParseFloat(strings.TrimSpace(lonText), 64)
	if errLat != nil || errLon != nil || !isFinite(lat) || !isFinite(lon) || math.Abs(lat) > 90 || math.Abs(lon) > 180 {
		return geo.Point{}, fmt.Errorf("want lat,lon in degrees, got %q", raw)
	}
	return geo.Point{Lat: lat, Lon: lon}, nil
}

func isFinite(x float64) bool { return !math.IsInf(x, 0) && !math.IsNaN(x) }

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, errorBody{Error: err.Error()})
}
