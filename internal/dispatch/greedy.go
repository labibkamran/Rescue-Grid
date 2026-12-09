// Greedy baselines (project document, section 9). GreedyNearest takes calls most urgent first (ties by arrival) and
// gives each the nearest free unit that can reach it, then sends its people to the nearest facility with room: fast,
// O(c (u + f)) after sorting, but an early choice can take the only boat a later call needed. FirstFitDecreasing
// loads groups of evacuees onto boats of fixed capacity, largest group first, each into the first boat with room;
// it is near optimal for bin packing but not exact. A group larger than a boat is left out: it needs several trips.
// The call order uses the package's own merge sort, stable so
// equal scores keep arrival order.

package dispatch

import (
	"cmp"

	"github.com/labibkamran/Rescue-Grid/internal/sorting"
)

func GreedyNearest(in Input, w Weights) []Assignment {
	order := make([]int, len(in.Calls))
	for i := range order {
		order[i] = i
	}
	sorting.Merge(order, func(a, b int) int {
		if c := cmp.Compare(in.Calls[b].Score, in.Calls[a].Score); c != 0 {
			return c
		}
		return cmp.Compare(in.Calls[a].ID, in.Calls[b].ID)
	})
	busy := make([]bool, len(in.Units))
	room := facilityRoom(in)
	var out []Assignment
	for _, c := range order {
		u, f := nearestFreeUnit(in, busy, c), nearestFacilityWithRoom(in, room, c)
		if u < 0 || f < 0 {
			continue
		}
		busy[u] = true
		room[f] -= in.Calls[c].People
		out = append(out, in.assignment("greedy", u, c, f))
	}
	return out
}

func facilityRoom(in Input) []int {
	room := make([]int, len(in.Facilities))
	for f, fac := range in.Facilities {
		room[f] = fac.Capacity
	}
	return room
}

func nearestFreeUnit(in Input, busy []bool, c int) int {
	best := -1
	for u := range in.Units {
		if !busy[u] && reachable(in.UnitToCall[u][c]) && (best < 0 || in.UnitToCall[u][c] < in.UnitToCall[best][c]) {
			best = u
		}
	}
	return best
}

func nearestFacilityWithRoom(in Input, room []int, c int) int {
	best := -1
	for f := range in.Facilities {
		t := in.CallToFacility[c][f]
		if room[f] >= in.Calls[c].People && reachable(t) && (best < 0 || t < in.CallToFacility[c][best]) {
			best = f
		}
	}
	return best
}

func FirstFitDecreasing(groups []int, capacity int) [][]int {
	order := make([]int, len(groups))
	for i := range order {
		order[i] = i
	}
	sorting.Merge(order, func(a, b int) int { return cmp.Compare(groups[b], groups[a]) })
	var boats [][]int
	var load []int
	for _, g := range order {
		if groups[g] > capacity {
			continue
		}
		placed := false
		for b := range boats {
			if load[b]+groups[g] <= capacity {
				boats[b], load[b], placed = append(boats[b], g), load[b]+groups[g], true
				break
			}
		}
		if !placed {
			boats, load = append(boats, []int{g}), append(load, groups[g])
		}
	}
	return boats
}
