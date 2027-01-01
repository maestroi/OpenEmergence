package sim

import (
	"fmt"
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
