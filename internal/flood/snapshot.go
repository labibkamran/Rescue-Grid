// Package flood turns rain into per-edge travel-time multipliers. A Snapshot is one immutable flood state:
// multiplier 1 for a dry edge, (1, 10] for a wet or slow one and +Inf for a closed one, so every weight stays
// non-negative as Dijkstra requires (project document, section 2). Each update builds a whole new Snapshot and
// publishes it through Store with an atomic pointer swap: readers never lock, a route computation always sees one
// consistent version, and searches already running finish on the version they started with. Publish numbers
// versions with a compare-and-swap loop, so concurrent publishers never hand out the same version twice.
package flood

import (
	"math"
	"sync/atomic"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/graph"
	"github.com/labibkamran/Rescue-Grid/internal/route"
)

const (
	Dry     = 1
	MaxSlow = 10
)

func Closed() float32 { return float32(math.Inf(1)) }

type Snapshot struct {
	Version    uint64
	Multiplier []float32
	DepthCM    []float32
	At         time.Time
}

func DrySnapshot(numEdges int, at time.Time) *Snapshot {
	m := make([]float32, numEdges)
	for i := range m {
		m[i] = Dry
	}
	return &Snapshot{Multiplier: m, DepthCM: make([]float32, numEdges), At: at}
}

func (s *Snapshot) IsClosed(e int32) bool { return math.IsInf(float64(s.Multiplier[e]), 1) }

func (s *Snapshot) Weight(g *graph.Graph) route.Weight {
	return func(e int32) float64 { return float64(g.BaseTime[e]) * float64(s.Multiplier[e]) }
}

type Store struct {
	current atomic.Pointer[Snapshot]
}

func NewStore(initial *Snapshot) *Store {
	s := &Store{}
	s.current.Store(initial)
	return s
}

func (s *Store) Load() *Snapshot { return s.current.Load() }

func (s *Store) Publish(next *Snapshot) *Snapshot {
	for {
		cur := s.Load()
		next.Version = cur.Version + 1
		if s.current.CompareAndSwap(cur, next) {
			return next
		}
	}
}
