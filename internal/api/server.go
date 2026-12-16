// Package api exposes the engine over HTTP with JSON bodies, using net/http's Go 1.22+ method and wildcard patterns
// so no web framework is needed (project document, API). Handlers only translate between HTTP and the engine
// packages; graph statistics that never change after load are computed once in New. ALT landmarks take about 3 s
// to build on Karachi, so they are built on the first ALT query instead of delaying every start.
package api

import (
	"encoding/json"
	"log/slog"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/depot"
	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/geo"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
	"github.com/labibkamran/Rescue-Grid/internal/sim"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

type Deps struct {
	Graph      *graph.Graph
	Facilities []facility.Facility
	Depots     []depot.Depot
	LoadTime   time.Duration
	Flood      *flood.Store
	Driver     *sim.FloodDriver
	Engine     *sim.Engine
	Corridor   *sim.CorridorKeeper
	Triage     *triage.Queue
	Fleet      *sim.Fleet
	BenchFile  string
	ReportDir  string
}

type Server struct {
	deps   Deps
	stats  GraphStats
	roads  FeatureCollection
	index  *geo.Index
	astar  *route.AStar
	alt    func() *route.Landmarks
	mux    *http.ServeMux
	events *hub

	timeline timeline

	facilityAt map[facility.Kind]map[int32]int
	hospitals  []int32
}

type GraphStats struct {
	Vertices   int        `json:"vertices"`
	Edges      int        `json:"edges"`
	Components int        `json:"components"`
	Facilities int        `json:"facilities"`
	LoadMs     float64    `json:"loadMs"`
	BBox       [4]float64 `json:"bbox"`
}

func New(deps Deps) *Server {
	s := &Server{
		deps:  deps,
		stats: computeStats(deps),
		roads: arterialRoads(deps.Graph),
		index: geo.NewIndex(deps.Graph.Lat, deps.Graph.Lon),
		astar: route.NewAStar(deps.Graph),
		alt: sync.OnceValue(func() *route.Landmarks {
			return route.NewLandmarks(deps.Graph, route.DefaultLandmarks, flood.LowerBound)
		}),
		mux:    http.NewServeMux(),
		events: newHub(),

		facilityAt: facilitiesByVertex(deps.Facilities),
		hospitals:  hospitalVertices(deps.Facilities),
	}
	s.mux.HandleFunc("GET /api/graph/stats", s.handleGraphStats)
	s.mux.HandleFunc("GET /api/facilities", s.handleFacilities)
	s.mux.HandleFunc("GET /api/depots", s.handleDepots)
	s.mux.HandleFunc("GET /api/graph/roads", s.handleRoads)
	s.mux.HandleFunc("GET /api/route", s.handleRoute)
	s.mux.HandleFunc("GET /api/route/nearest", s.handleNearest)
	s.mux.HandleFunc("GET /api/route/trace", s.handleTrace)
	s.mux.HandleFunc("GET /api/viz/heap", s.handleHeapDemo)
	s.mux.HandleFunc("GET /api/viz/simplex", s.handleSimplexDemo)
	s.mux.HandleFunc("GET /api/flood", s.handleFlood)
	s.mux.HandleFunc("GET /api/flood/mode", s.handleFloodMode)
	s.mux.HandleFunc("POST /api/flood/mode", s.handleSetFloodMode)
	s.mux.HandleFunc("GET /api/sim", s.handleSimStatus)
	s.mux.HandleFunc("POST /api/sim/start", s.handleSimStart)
	s.mux.HandleFunc("POST /api/sim/stop", s.handleSimStop)
	s.mux.HandleFunc("GET /api/zones/stranded", s.handleStranded)
	s.mux.HandleFunc("GET /api/reach", s.handleReach)
	s.mux.HandleFunc("GET /api/apsp", s.handleAPSP)
	s.mux.HandleFunc("GET /api/supply", s.handleSupply)
	s.mux.HandleFunc("GET /api/calls", s.handleCalls)
	s.mux.HandleFunc("POST /api/calls", s.handleAddCall)
	s.mux.HandleFunc("POST /api/dispatch", s.handleDispatch)
	s.mux.HandleFunc("GET /api/units", s.handleUnits)
	s.mux.HandleFunc("GET /api/bench/latest", s.handleBench)
	s.mux.HandleFunc("GET /api/reports/{name}", s.handleReport)
	s.mux.HandleFunc("GET /api/routes", s.handleTrackedRoutes)
	s.mux.HandleFunc("POST /api/routes", s.handleTrack)
	s.mux.HandleFunc("DELETE /api/routes/{id}", s.handleUntrack)
	s.mux.HandleFunc("GET /api/timeline", s.handleTimeline)
	s.mux.HandleFunc("GET /api/timeline/{step}/roads", s.handleTimelineRoads)
	s.mux.HandleFunc("GET /api/events", s.handleEvents)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleGraphStats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.stats)
}

type FacilityResponse struct {
	facility.Facility
	Occupied int `json:"occupied"`
}

func (s *Server) handleFacilities(w http.ResponseWriter, _ *http.Request) {
	occupied := s.deps.Fleet.Occupancy()
	out := make([]FacilityResponse, len(s.deps.Facilities))
	for i, f := range s.deps.Facilities {
		out[i] = FacilityResponse{Facility: f, Occupied: occupied[f.ID]}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDepots(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, append([]depot.Depot{}, s.deps.Depots...))
}

func computeStats(d Deps) GraphStats {
	g := d.Graph
	return GraphStats{
		Vertices:   g.NumVertices(),
		Edges:      g.NumEdges(),
		Components: len(g.Components().Size),
		Facilities: len(d.Facilities),
		LoadMs:     float64(d.LoadTime.Microseconds()) / 1000,
		BBox:       boundingBox(g),
	}
}

func boundingBox(g *graph.Graph) [4]float64 {
	if g.NumVertices() == 0 {
		return [4]float64{}
	}
	box := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for v := range g.Lat {
		box[0], box[1] = min(box[0], g.Lon[v]), min(box[1], g.Lat[v])
		box[2], box[3] = max(box[2], g.Lon[v]), max(box[3], g.Lat[v])
	}
	return box
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("write json response", "err", err)
	}
}
