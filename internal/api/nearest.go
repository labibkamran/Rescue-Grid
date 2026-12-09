// GET /api/route/nearest finds the facility of a kind (hospital or camp) with the shortest travel time from a point,
// using route.Nearest on the current flood snapshot, and returns it with the route. Several facilities can snap to one vertex; the first in
// facility order is reported.

package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

type NearestResponse struct {
	Facility facility.Facility `json:"facility"`
	Route    RouteResponse     `json:"route"`
}

func facilitiesByVertex(fs []facility.Facility) map[facility.Kind]map[int32]int {
	byKind := map[facility.Kind]map[int32]int{facility.Hospital: {}, facility.Camp: {}}
	for i, f := range fs {
		if _, taken := byKind[f.Kind][f.Vertex]; !taken {
			byKind[f.Kind][f.Vertex] = i
		}
	}
	return byKind
}

func (s *Server) handleNearest(w http.ResponseWriter, r *http.Request) {
	from, err := s.snapParam(r, "from")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	kind := facility.Kind(r.URL.Query().Get("kind"))
	atVertex, ok := s.facilityAt[kind]
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Errorf("kind must be hospital or camp, got %q", kind))
		return
	}
	q, weight, err := s.newSearch(r, "dijkstra")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	isFacility := func(v int32) bool { _, ok := atVertex[v]; return ok }
	q.tree = route.Nearest(s.deps.Graph, from, isFacility, weight)
	if q.tree.Reached == -1 {
		writeError(w, http.StatusNotFound, errors.New("no facility of that kind is reachable"))
		return
	}
	vertices, edges, ok := q.tree.PathTo(q.tree.Reached)
	if !ok {
		writeError(w, http.StatusInternalServerError, errors.New("reached facility has no path"))
		return
	}
	writeJSON(w, http.StatusOK, NearestResponse{
		Facility: s.deps.Facilities[atVertex[q.tree.Reached]],
		Route:    s.routeResponse(q, vertices, edges),
	})
}
