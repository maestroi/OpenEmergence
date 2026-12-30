package sim

import "slices"

// The rule `stone_paths`: from the stone village stage on, the busiest worn
// paths are paved with stone, square by square. A square costs 1 stone from
// the store and `stone_work` ticks of work, who takes the stone the way
// building work does. It is the last thing a village spends work and stone
// on: only with no open site, nothing wanted, food not short and the store's
// stone above `stone_reserve`, and at most `stone_workers` people at a time.
// Any adult may start it once their own work is done (shiftStep calls it
// after workAs); a builder or hauler shift is not required, or paving would
// only happen while building work exists — exactly when it is gated off.
// A stone path never fades and walks faster than a worn path; a building
// placed on one takes the stone with it. With the rule 0 nothing here runs
// and the game is the one before this change.

func (w *World) stonePathsOn() bool {
	return w.Rule("stone_paths") > 0 && w.layoutOn() && w.evolveOn() && w.stage >= 1
}

// StonePaths lists the squares paved with stone, in order; none without the rule.
func (w *World) StonePaths() (out []int) {
	if !w.stonePathsOn() {
		return nil
	}
	for t := range w.stonePaths {
		out = append(out, t)
	}
	slices.Sort(out)
	return out
}

func (w *World) isStone(t int) bool { return w.stonePathsOn() && w.stonePaths[t] }

// stoneWanted reports whether a builder or hauler may start stone work now.
func (w *World) stoneWanted() bool {
	if !w.stonePathsOn() {
		return false
	}
	if w.short() {
		return false
	}
	for _, b := range w.buildings { // never while one of these is being built (an upgrade is work on what stands)
		if !b.Done && slices.Contains([]string{"house", "storehouse", "well", "archive", "school"}, b.Kind) {
			return false
		}
	}
	switch l := w.lacks(); l {
	case "house", "storehouse", "well", "archive", "school":
		return false
	}
	if w.village.Stone <= w.Rule("stone_reserve") {
		return false
	}
	return true
}

// stoneWorkersNow counts people mid-work on a stone square.
func (w *World) stoneWorkersNow() int {
	n := 0
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && v.workKind == "stone" {
			n++
		}
	}
	return n
}

// stoneTarget picks the next square to pave: a worn path, busiest first,
// next to stone already laid first, so streets form and not dots. -1 when
// there is no candidate or another villager is already working on it.
func (w *World) stoneTarget(i int) int {
	v := &w.villagers[i]
	walls := w.blocked()
	tiles := make([]int, 0, len(w.wear))
	for t := range w.wear {
		tiles = append(tiles, t)
	}
	slices.Sort(tiles) // map order is random: ties must go to the lowest tile
	best, bestScore := -1, -1
	for _, t := range tiles {
		steps := w.wear[t]
		if steps < w.Rule("path_steps") || w.stonePaths[t] || w.tiles[t] != Grass || walls[t] {
			continue
		}
		claimed := false
		for j := range w.villagers {
			if j != i && !w.villagers[j].Dead && w.villagers[j].workKind == "stone" && w.villagers[j].stoneTile == t {
				claimed = true
				break
			}
		}
		if claimed {
			continue
		}
		// Busiest first, but a square across the map costs a day of walking:
		// the distance takes a little off the busyness.
		score := steps*10 - abs(t%w.size-v.X) - abs(t/w.size-v.Y)
		x, y := t%w.size, t/w.size
		for _, d := range dirs {
			if nx, ny := x+d[0], y+d[1]; nx >= 0 && ny >= 0 && nx < w.size && ny < w.size && w.stonePaths[ny*w.size+nx] {
				score += 1000
				break
			}
		}
		if score > bestScore {
			best, bestScore = t, score
		}
	}
	return best
}

// stoneWork is one tick of paving for a builder or hauler. It reports the
// action done, or "" with a path when a walk has begun, like buildWork.
func (w *World) stoneWork(i int) (act string) {
	v := &w.villagers[i]
	if v.IsChild || v.shift.Do == "teacher" || v.Job == "teacher" {
		if v.workKind == "stone" { // free the worker slot, banked work stays
			v.workKind, v.stoneTile = "", -1
		}
		return ""
	}
	if v.workKind == "stone" && v.stoneTile >= 0 && !w.stonePaths[v.stoneTile] && w.tiles[v.stoneTile] == Grass {
		t := v.stoneTile
		if v.CarryStone <= 0 {
			return w.stoneTake(i) // from wherever it stands: walk to the store, take, walk back
		}
		if v.Y*w.size+v.X == t {
			v.CarryStone--
			if w.stoneBank == nil {
				w.stoneBank = map[int]int{}
			}
			w.stoneBank[t]++
			v.Action = "stone"
			if w.stoneBank[t] >= w.Rule("stone_work") {
				delete(w.stoneBank, t)
				if w.stonePaths == nil {
					w.stonePaths = map[int]bool{}
				}
				w.stonePaths[t] = true
				v.workKind, v.stoneTile = "", -1
				if len(w.stonePaths) == 1 {
					w.say("The first stone path is laid.")
					w.recordFound("stone_paths", w.tick)
				}
			}
			return "stone"
		}
		if x, y, ok := w.find(i, func(u int) bool { return u == t }); ok {
			if w.walkTo(i, x, y, "") {
			} else {
			}
		} else {
			v.workKind, v.stoneTile = "", -1
		}
		return ""
	}
	if v.workKind == "stone" { // the square is paved or gone: start over
		v.workKind, v.stoneTile = "", -1
	}
	if !w.stoneWanted() {
		return "" // starting a new square is the last thing a village does
	}
	if w.stoneWorkersNow() >= w.Rule("stone_workers") {
		return ""
	}
	if v.CarryStone > 0 {
		// Stone in hand: pave the best square, or carry it back if none.
		if t := w.stoneTarget(i); t >= 0 {
			v.workKind, v.stoneTile = "stone", t
			if v.Y*w.size+v.X == t {
				return w.stoneWork(i)
			}
			if x, y, ok := w.find(i, func(u int) bool { return u == t }); ok {
				w.walkTo(i, x, y, "")
			}
			return ""
		}
		return w.haul(i)
	}
	if t := w.stoneTarget(i); t >= 0 {
		v.workKind, v.stoneTile = "stone", t
		if v.Y*w.size+v.X == t {
			return w.stoneTake(i)
		}
		if x, y, ok := w.find(i, func(u int) bool { return u == t }); ok {
			w.walkTo(i, x, y, "")
		}
		return ""
	}
	return ""
}

// stoneTake takes one stone from the store for the square being paved,
// keeping the store above the reserve. "" with a path when not beside one.
func (w *World) stoneTake(i int) string {
	v := &w.villagers[i]
	if !w.nextToStorehouse(v.Y*w.size + v.X) {
		if x, y, ok := w.find(i, w.nextToStorehouse); ok {
			w.walkTo(i, x, y, "")
		} else {
		}
		return ""
	}
	room := w.Rule("carry_cap") - v.carryTotal()
	if room <= 0 {
		return ""
	}
	if w.village.Stone <= w.Rule("stone_reserve") {
		return ""
	}
	// One stone per square: hoarding a full carry above the reserve
	// starves a building that becomes wanted while the stone is carried.
	w.village.Stone--
	v.CarryStone++
	v.Action = "take"
	return "take"
}

// clearStoneUnder removes stone paths under a building footprint.
func (w *World) clearStoneUnder(b Building) {
	if len(w.stonePaths) == 0 {
		return
	}
	fw, fh := b.Span()
	for y := b.Y; y < b.Y+fh; y++ {
		for x := b.X; x < b.X+fw; x++ {
			delete(w.stonePaths, y*w.size+x)
		}
	}
}

// hashStonePaths adds the paved squares and work in flight to the state hash,
// only with the rule on.
func (w *World) hashStonePaths(h *quickHash) {
	putInt(h, int64(len(w.stonePaths)))
	for _, t := range w.StonePaths() {
		putInt(h, int64(t))
	}
	keys := make([]int, 0, len(w.stoneBank))
	for t := range w.stoneBank {
		keys = append(keys, t)
	}
	slices.Sort(keys)
	putInt(h, int64(len(keys)))
	for _, t := range keys {
		putInt(h, int64(t))
		putInt(h, int64(w.stoneBank[t]))
	}
}
