// Queue holds waiting calls in pq.MaxQueue keyed by score, so Add and Take are O(log n) (project document, section
// 7). Age rescores every waiting call for the current time. When few scores changed it raises each with IncreaseKey,
// O(k log n); when many did, as the waiting term makes them all rise together, it rebuilds the heap bottom-up in
// O(n). The switch is at k log2 n > n, where k IncreaseKey calls stop being cheaper than one rebuild. Equal scores
// leave in arrival order because ids grow with arrival. Dispatch takes the top k calls as its batch (section 7) and
// hands back the ones it could not serve with Return, which keeps their ids and scores. The queue assigns call ids
// and is safe for concurrent use: the API adds calls while the scenario loop ages and dispatches them.

package triage

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/pq"
)

const maxPeople = 500

type Queue struct {
	weights Weights

	mu     sync.Mutex
	heap   *pq.MaxQueue
	calls  map[int]Call
	nextID int
}

func NewQueue(w Weights) *Queue {
	return &Queue{weights: w, heap: pq.NewMaxQueue(), calls: make(map[int]Call)}
}

func (q *Queue) Add(c Call, now time.Time) (Call, error) {
	if c.People < 1 || c.People > maxPeople || !(c.DepthCM >= 0) || math.IsInf(c.DepthCM, 1) {
		return Call{}, fmt.Errorf("%w: need 1 to %d people and a finite depth >= 0, got %d people at %v cm",
			ErrInvalid, maxPeople, c.People, c.DepthCM)
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.nextID++
	c.ID, c.Score = q.nextID, q.weights.Score(c, now)
	if err := q.heap.Insert(c.ID, c.Score); err != nil {
		return Call{}, err
	}
	q.calls[c.ID] = c
	return c, nil
}

func (q *Queue) Age(now time.Time) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	raised := make(map[int]float64)
	for id, c := range q.calls {
		if score := q.weights.Score(c, now); score > c.Score {
			c.Score = score
			q.calls[id], raised[id] = c, score
		}
	}
	if n := len(q.calls); float64(len(raised))*math.Log2(float64(n)) > float64(n) {
		all := make(map[int]float64, n)
		for id, c := range q.calls {
			all[id] = c.Score
		}
		q.heap.Rebuild(all)
		return nil
	}
	for id, score := range raised {
		if err := q.heap.IncreaseKey(id, score); err != nil {
			return err
		}
	}
	return nil
}

func (q *Queue) Take(k int) []Call {
	q.mu.Lock()
	defer q.mu.Unlock()
	var taken []Call
	for len(taken) < k && q.heap.Len() > 0 {
		id, _ := q.heap.ExtractMax()
		taken = append(taken, q.calls[id])
		delete(q.calls, id)
	}
	return taken
}

func (q *Queue) Return(calls []Call) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, c := range calls {
		if err := q.heap.Insert(c.ID, c.Score); err != nil {
			return fmt.Errorf("return call %d: %w", c.ID, err)
		}
		q.calls[c.ID] = c
	}
	return nil
}

func (q *Queue) Waiting() []Call {
	q.mu.Lock()
	defer q.mu.Unlock()
	calls := make([]Call, 0, len(q.calls))
	for _, c := range q.calls {
		calls = append(calls, c)
	}
	return calls
}

func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.heap.Len()
}
