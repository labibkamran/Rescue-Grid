// GET /api/viz/heap and GET /api/viz/simplex feed the visualizer's data-structure player (project document, Frontend
// and visualizer: the heap in triage and the simplex tableau pivot by pivot on a small dispatch example).
//
// The heap demo draws calls (default heapDemoCalls, at most maxHeapDemoCalls so the tree stays readable) from a
// seeded generator, scores them with the document's triage weights, inserts them into the triage's own MaxQueue and
// then serves half of them, returning every step the queue reports. The simplex demo builds the dispatch LP for a
// fixed example of two units, two calls and two facilities, chosen so a reader can check the result by hand, and
// returns the tableau before every pivot.

package api

import (
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"strconv"

	"github.com/labibkamran/Rescue-Grid/internal/dispatch"
	"github.com/labibkamran/Rescue-Grid/internal/lp"
	"github.com/labibkamran/Rescue-Grid/internal/pq"
	"github.com/labibkamran/Rescue-Grid/internal/triage"
)

const (
	heapDemoCalls    = 10
	maxHeapDemoCalls = 31
	demoMaxDepthCM   = 150
)

type HeapDemoResponse struct {
	Calls []triage.Call `json:"calls"`
	Steps []pq.HeapStep `json:"steps"`
}

type SimplexDemoResponse struct {
	Example []string         `json:"example"`
	Columns []string         `json:"columns"`
	Steps   []lp.TableauStep `json:"steps"`
	Status  string           `json:"status"`
	Value   float64          `json:"value"`
	Pivots  int              `json:"pivots"`
}

func (s *Server) handleHeapDemo(w http.ResponseWriter, r *http.Request) {
	n, seed, err := heapDemoParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	resp, err := heapDemo(n, seed)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func heapDemoParams(r *http.Request) (n int, seed uint64, err error) {
	n, seed = heapDemoCalls, 1
	if raw := r.URL.Query().Get("calls"); raw != "" {
		if n, err = strconv.Atoi(raw); err != nil || n < 1 || n > maxHeapDemoCalls {
			return 0, 0, fmt.Errorf("calls must be 1 to %d, got %q", maxHeapDemoCalls, raw)
		}
	}
	if raw := r.URL.Query().Get("seed"); raw != "" {
		if seed, err = strconv.ParseUint(raw, 10, 64); err != nil {
			return 0, 0, fmt.Errorf("seed must be a non-negative integer, got %q", raw)
		}
	}
	return n, seed, nil
}

func heapDemo(n int, seed uint64) (HeapDemoResponse, error) {
	rng := rand.New(rand.NewPCG(seed, seed^0x2545f4914f6cdd1d))
	weights, q := triage.DefaultWeights(), pq.NewMaxQueue()
	resp := HeapDemoResponse{Calls: make([]triage.Call, n)}
	q.SetTrace(func(step pq.HeapStep) { resp.Steps = append(resp.Steps, step) })
	for i := range resp.Calls {
		c := triage.Call{ID: i + 1, People: 1 + rng.IntN(10), Medical: rng.IntN(5) == 0, DepthCM: float64(rng.IntN(demoMaxDepthCM))}
		c.Score = math.Round(weights.Score(c, c.CreatedAt)*100) / 100
		resp.Calls[i] = c
		if err := q.Insert(c.ID, c.Score); err != nil {
			return HeapDemoResponse{}, err
		}
	}
	for range n / 2 {
		q.ExtractMax()
	}
	return resp, nil
}

func (s *Server) handleSimplexDemo(w http.ResponseWriter, _ *http.Request) {
	in := simplexExample()
	problem, names := dispatch.Program(in, dispatch.DefaultWeights())
	sol, trace, err := lp.SolveTraced(problem)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, SimplexDemoResponse{
		Example: []string{
			"Unit 1: boat, 10 seats · unit 2: ambulance, 6 seats",
			"Call 1: medical, 3 people, score 9.2 · call 2: 5 people, score 5.1",
			"Facility 10: hospital, room 10 · facility 20: camp, room 50",
			"Travel (s): unit 1 to calls 300 and 400, unit 2 to calls 200 and 600; call 1 to hospital 500, call 2 to camp 700",
		},
		Columns: tableauColumns(names, trace),
		Steps:   trace.Steps, Status: sol.Status.String(), Value: sol.Value, Pivots: sol.Pivots,
	})
}

func simplexExample() dispatch.Input {
	inf := math.Inf(1)
	return dispatch.Input{
		Units: []dispatch.Unit{{ID: 1, Kind: "boat", Capacity: 10}, {ID: 2, Kind: "ambulance", Capacity: 6}},
		Calls: []triage.Call{
			{ID: 1, People: 3, Medical: true, Score: 9.2}, {ID: 2, People: 5, Score: 5.1},
		},
		Facilities:     []dispatch.Facility{{ID: 10, Capacity: 10}, {ID: 20, Capacity: 50}},
		UnitToCall:     [][]float64{{300, 400}, {200, 600}},
		CallToFacility: [][]float64{{500, inf}, {inf, 700}},
	}
}

func tableauColumns(names []string, trace *lp.Trace) []string {
	columns := append([]string{}, names...)
	for i := range trace.Slacks {
		columns = append(columns, fmt.Sprintf("s%d", i+1))
	}
	for i := range trace.Artificials {
		columns = append(columns, fmt.Sprintf("a%d", i+1))
	}
	return columns
}
