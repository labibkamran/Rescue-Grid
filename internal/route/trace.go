// Step tracing for the visualizer (project document, Algorithm visualizer; objective O8). A traced search records, in
// order, each vertex extracted from the heap and each relaxation that improved a distance, with the heap key and the
// heap size right after, so the browser can replay the search and show the live heap size and minimum key as
// numbers. Recording stops after maxSteps events, because a search across Karachi makes hundreds of thousands, but
// the search runs to the end, so the path and counters in Tree stay exact. Untraced searches pay one nil check per
// event.

package route

import "github.com/labibkamran/Rescue-Grid/internal/graph"

type StepKind string

const (
	StepExtract StepKind = "extract"
	StepImprove StepKind = "improve"
)

type Step struct {
	Kind     StepKind
	Vertex   int32
	From     int32
	Key      float64
	HeapSize int
}

type Trace struct {
	Steps     []Step
	Truncated bool
	Tree      *Tree
	maxSteps  int
}

func TraceDijkstra(g *graph.Graph, source, target int32, w Weight, maxSteps int) *Trace {
	return newSearcher(g, w, nil).traced(source, target, maxSteps)
}

func (a *AStar) Trace(source, target int32, w Weight, maxSteps int) *Trace {
	return a.searcher(target, w).traced(source, target, maxSteps)
}

func (l *Landmarks) Trace(source, target int32, w Weight, maxSteps int) *Trace {
	return l.searcher(target, w).traced(source, target, maxSteps)
}

func (s *searcher) traced(source, target int32, maxSteps int) *Trace {
	s.trace = &Trace{maxSteps: maxSteps}
	s.trace.Tree = s.run(source, func(v int32) bool { return v == target })
	return s.trace
}

func (t *Trace) record(step Step) {
	if len(t.Steps) >= t.maxSteps {
		t.Truncated = true
		return
	}
	t.Steps = append(t.Steps, step)
}
