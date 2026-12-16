// Route endpoints. Query parameters are untrusted: coordinates must be finite and in range, algorithm and vehicle
// names come from allowlists, and a point farther than maxSnapM from every road is rejected instead of being routed
// from a distant vertex. Each search reads the flood store once and routes on that one snapshot with the vehicle's
// edge rule, so a flood update mid-search cannot mix versions; the response names the version it used. Path
// geometry follows the graph's vertices, one straight segment per edge.

package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const maxSnapM = 1000

type RouteResponse struct {
	Algo             string        `json:"algo"`
	Vehicle          flood.Vehicle `json:"vehicle"`
	FloodVersion     uint64        `json:"floodVersion"`
	TravelTimeSec    float64       `json:"travelTimeSec"`
	LengthM          float64       `json:"lengthM"`
	VerticesExpanded int           `json:"verticesExpanded"`
	RuntimeMs        float64       `json:"runtimeMs"`
	Path             Geometry      `json:"path"`
}

type errorBody struct {
	Error string `json:"error"`
}

type search struct {
	algo    string
	vehicle flood.Vehicle
	flood   *flood.Snapshot
	start   time.Time
	tree    *route.Tree
}

func (s *Server) newSearch(r *http.Request, algo string) (search, route.Weight, error) {
	vehicle, err := flood.ParseVehicle(r.URL.Query().Get("vehicle"))
	if err != nil {
		return search{}, nil, err
	}
	snap := s.deps.Flood.Load()
	q := search{algo: algo, vehicle: vehicle, flood: snap, start: time.Now()}
	return q, snap.VehicleWeight(s.deps.Graph, vehicle), nil
}

func (s *Server) handleRoute(w http.ResponseWriter, r *http.Request) {
	from, to, err := s.snapPair(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	q, weight, err := s.newSearch(r, r.URL.Query().Get("algo"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	switch q.algo {
	case "", "astar":
		q.algo, q.tree = "astar", s.astar.Search(from, to, weight)
	case "dijkstra":
		q.tree = route.Dijkstra(s.deps.Graph, from, to, weight)
	case "alt":
		q.tree = s.alt().Search(from, to, weight)
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("algo must be dijkstra, astar or alt, got %q", q.algo))
		return
	}
	s.writeRoute(w, q, to)
}

func (s *Server) writeRoute(w http.ResponseWriter, q search, to int32) {
	vertices, edges, ok := q.tree.PathTo(to)
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("no open road connects these points"))
		return
	}
	writeJSON(w, http.StatusOK, s.routeResponse(q, vertices, edges))
}

func (s *Server) routeResponse(q search, vertices, edges []int32) RouteResponse {
	runtime := time.Since(q.start)
	return RouteResponse{
		Algo:             q.algo,
		Vehicle:          q.vehicle,
		FloodVersion:     q.flood.Version,
		TravelTimeSec:    q.tree.Dist[vertices[len(vertices)-1]],
		LengthM:          pathLengthM(s.deps.Graph, edges),
		VerticesExpanded: q.tree.Settled,
		RuntimeMs:        float64(runtime.Microseconds()) / 1000,
		Path:             pathLine(s.deps.Graph, vertices),
	}
}

func pathLengthM(g *graph.Graph, edges []int32) float64 {
	lengthM := 0.0
	for _, e := range edges {
		lengthM += float64(g.LengthM[e])
	}
	return lengthM
}

func pathLine(g *graph.Graph, vertices []int32) Geometry {
	line := make([][2]float64, len(vertices))
	for i, v := range vertices {
		line[i] = [2]float64{g.Lon[v], g.Lat[v]}
	}
	return Geometry{Type: "LineString", Coordinates: line}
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
	v, err := s.snapPoint(p)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return v, nil
}

func (s *Server) snapPoint(p geo.Point) (int32, error) {
	if !isFinite(p.Lat) || !isFinite(p.Lon) || math.Abs(p.Lat) > 90 || math.Abs(p.Lon) > 180 {
		return 0, fmt.Errorf("want lat,lon in degrees, got %v,%v", p.Lat, p.Lon)
	}
	v, distM, found := s.index.Nearest(p)
	if !found || distM > maxSnapM {
		return 0, fmt.Errorf("no road within %d m of %v,%v", maxSnapM, p.Lat, p.Lon)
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
