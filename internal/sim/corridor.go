// CorridorKeeper keeps the corridor graph and its all-pairs matrix current (project document, section 6: "rebuilt in
// a background goroutine after each flood update and swapped in when ready"). Update hands it the newest flood
// snapshot without blocking; a snapshot not yet started is replaced by a newer one, so a slow rebuild never queues
// stale work. Run owns the rebuild loop, and readers get the last finished state from Current through an atomic
// pointer; like Engine.Run it checks the context before each wait, because select picks at random when a snapshot
// and the cancellation are both ready. Johnson is the default solver because the corridor graph is sparse (E' about
// 16 V'), which is also the project document's fallback when Floyd-Warshall is too slow. Corridor weights follow car
// rules on the snapshot.

package sim

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/apsp"
	"github.com/labibkamran/Rescue-Grid/internal/flood"
	"github.com/labibkamran/Rescue-Grid/internal/graph"
)

type CorridorState struct {
	FloodVersion uint64
	Corridor     *apsp.Corridor
	Matrix       *apsp.Matrix
	BuildTime    time.Duration
}

type CorridorKeeper struct {
	g          *graph.Graph
	vertices   []int32
	neighbours int
	pending    chan *flood.Snapshot
	current    atomic.Pointer[CorridorState]
}

func NewCorridorKeeper(g *graph.Graph, vertices []int32, neighbours int) *CorridorKeeper {
	return &CorridorKeeper{g: g, vertices: vertices, neighbours: neighbours, pending: make(chan *flood.Snapshot, 1)}
}

func (k *CorridorKeeper) Current() *CorridorState { return k.current.Load() }

func (k *CorridorKeeper) Update(snap *flood.Snapshot) {
	for {
		select {
		case k.pending <- snap:
			return
		default:
		}
		select {
		case <-k.pending:
		default:
		}
	}
}

func (k *CorridorKeeper) Rebuild(snap *flood.Snapshot) (*CorridorState, error) {
	start := time.Now()
	c, err := apsp.BuildCorridor(k.g, k.vertices, snap.Weight(k.g), k.neighbours)
	if err != nil {
		return nil, err
	}
	m, err := apsp.Johnson(c.Graph)
	if err != nil {
		return nil, err
	}
	state := &CorridorState{FloodVersion: snap.Version, Corridor: c, Matrix: m, BuildTime: time.Since(start)}
	k.current.Store(state)
	return state, nil
}

func (k *CorridorKeeper) Run(ctx context.Context, onError func(error)) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case snap := <-k.pending:
			if _, err := k.Rebuild(snap); err != nil {
				onError(err)
			}
		}
	}
}
