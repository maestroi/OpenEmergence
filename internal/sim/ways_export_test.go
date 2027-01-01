package sim

import (
	"fmt"
	"maps"
	"slices"
)

// What ways_test.go (outside the package, because the stub brain imports it)
// needs from the inside.

// StaleWays compares what is kept about the ground with the map read afresh, as
// the next search of this tick would find it. It returns "" when they agree.
func (w *World) StaleWays() string {
	w.ticking = true // as if the tick went on: only then is anything kept
	defer func() { w.ticking = false }()
	f := w.footing()
	fresh := &World{size: w.size, tiles: w.tiles, buildings: w.buildings, rules: w.rules, stage: w.stage, wear: w.wear, stonePaths: w.stonePaths, bridgeTiles: w.bridgeTiles, field: w.field}
	now := fresh.footing()
	if f.costs != now.costs || f.queue != now.queue || f.cost != now.cost {
		return fmt.Sprintf("tick %d: a step costs %+v, kept is %+v", w.tick, now.costs, f.costs)
	}
	for t := range now.on {
		if f.on[t] != now.on[t] {
			return fmt.Sprintf("tick %d: square %d,%d is %d, kept is %d", w.tick, t%w.size, t/w.size, now.on[t], f.on[t])
		}
	}
	if !slices.Equal(f.walls, fresh.blocked()) {
		return fmt.Sprintf("tick %d: a wall is missing", w.tick)
	}
	return ""
}

func (b *wayBack) keptSteps() map[int]int {
	if b == nil {
		return nil
	}
	return maps.Clone(b.steps)
}

// StaleWaysBack compares, for one villager a tick and every destination that is
// kept, the way the kept search back leads to with the way a search over the
// whole map takes: square for square, or equally quick ways would do.
func (w *World) StaleWaysBack() string {
	w.ticking = true
	defer func(was bool) { w.ticking, w.fieldDest = false, was }(w.fieldDest)
	v := &w.villagers[w.tick%len(w.villagers)]
	from, near := v.Y*w.size+v.X, w.buildNearStore()
	w.footing()
	w.stepsToStore(from)
	for dear := range 2 {
		b, left := w.backs[wayBackKey{storeDoors, dear}], 3
		for at := range b.keptSteps() {
			if left--; left < 0 { // three a tick, each tick others
				break
			}
			kept, backs, doors := w.stepsToStore(at), w.backs, w.backsNear
			w.backs = nil
			fresh := w.stepsToStore(at)
			if w.backs, w.backsNear = backs, doors; kept != fresh {
				return fmt.Sprintf("tick %d: from %d a store is %d steps, kept is %d", w.tick, at, fresh, kept)
			}
		}
	}
	for key := range maps.Clone(w.backs) {
		to, fits := key.to, func(t int) bool { return t == key.to }
		if to == storeDoors {
			fits = func(t int) bool { return near[t] }
		}
		if fits(from) {
			continue
		}
		w.fieldDest = key.dear == 0
		way := func(end int, _, prev []int32) (out []int) {
			for t := end; t >= 0 && t != from; t = int(prev[t]) {
				out = append(out, t)
			}
			return out
		}
		kept, want := way(w.searchTo(from, to)), way(w.search([]int{from}, fits))
		if !slices.Equal(kept, want) {
			return fmt.Sprintf("tick %d: from %d to %d (crops dearer: %d) the kept way is %v, want %v", w.tick, from, to, key.dear, kept, want)
		}
	}
	return ""
}

// StaleHash compares the state hash with the one a hasher that kept nothing gives.
func (w *World) StaleHash() string {
	kept, was := w.StateHash(), w.hasher
	w.hasher = quickHash{}
	fresh := w.StateHash()
	if w.hasher = was; kept != fresh {
		return fmt.Sprintf("tick %d: the state hash is %x, want %x", w.tick, kept, fresh)
	}
	return ""
}
