package sim

import "fmt"

// M4a (GOAL.md "Memory"): each villager remembers up to 20 events, the
// oldest dropped first — what it ate, which villager it met and what they
// said, a bush it found empty (with the tile), rain starting, someone
// giving it food, someone taking the last berries of a bush it was walking
// to, and a death it saw. The model gets the 8 newest memories plus every
// memory about the villagers next to it; the panel shows them newest-first.

// MemoryCap is the per-villager memory size (GOAL.md: up to 20 events,
// oldest dropped first).
const MemoryCap = 20

// EmptyBushSkipTicks is the stub's empty-bush window (GOAL.md "Memory": the
// stub doesn't walk to a bush it found empty in the last 36 ticks).
const EmptyBushSkipTicks = 36

// The memory kinds (GOAL.md "Memory").
const (
	MemAte          = "ate"           // what it ate
	MemMet          = "met"           // which villager it met
	MemTalked       = "talked"        // what they said
	MemEmptyBush    = "empty-bush"    // a bush it found empty (with the tile)
	MemRain         = "rain"          // rain starting
	MemReceived     = "received"      // someone giving it food
	MemBerriesTaken = "berries-taken" // the last berries of a bush it walked to, taken
	MemDeath        = "death"         // a death it saw
)

// Memory is one remembered event. BushX/BushY carry the bush tile for the
// bush memories (-1 when none); Other names the villager the memory is
// about (met/talked/received), "" when it is not.
type Memory struct {
	Tick  int
	Kind  string
	Text  string
	Other string
	BushX int
	BushY int
}

// remember records one memory for villager i, oldest dropped past
// MemoryCap; a repeat of the previous memory in the same tick is ignored
// (the arrival look and a gather refusal can see the same empty bush).
// With memory off (--no-memory) nothing is recorded (GOAL.md "Memory").
func (w *World) remember(i int, m Memory) {
	if w.memoryOff {
		return
	}
	v := &w.villagers[i]
	if n := len(v.memories); n > 0 {
		if l := v.memories[n-1]; l.Tick == m.Tick && l.Kind == m.Kind &&
			l.Other == m.Other && l.BushX == m.BushX && l.BushY == m.BushY {
			return
		}
	}
	v.memories = append(v.memories, m)
	if len(v.memories) > MemoryCap {
		v.memories = v.memories[len(v.memories)-MemoryCap:]
	}
}

// Memories returns villager i's memories newest first (GOAL.md L9: the
// panel shows the memories newest-first, up to 20).
func (w *World) Memories(i int) []Memory {
	out := make([]Memory, len(w.villagers[i].memories))
	for k, m := range w.villagers[i].memories {
		out[len(out)-1-k] = m
	}
	return out
}

// noteFoodReceived records food received from a villager (GOAL.md:
// "someone giving it food"); the give action wires this in M4c. It also
// applies the relationship score: +15 for the receiver's score of the giver
// (M4b, GOAL.md: "Receiving food with give: +15 for the receiver's score of
// the giver" — one-sided).
func (w *World) noteFoodReceived(i int, from string) {
	w.remember(i, Memory{Tick: w.tick, Kind: MemReceived,
		Text: "received food from " + from, Other: from, BushX: -1, BushY: -1})
	for j := range w.villagers {
		if w.villagers[j].Name == from {
			w.adjustRelation(i, j, GiveRelation)
			return
		}
	}
}

// noteEmptyBush records every bush the villager stands next to that holds no
// berries, with its tile (GOAL.md: "a bush it found empty (with the tile)") —
// all of them, so the stub's 36-tick skip window can never strand a gather
// refusal loop on a bush it never remembered.
func (w *World) noteEmptyBush(i int) {
	v := &w.villagers[i]
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= MapSize || y >= MapSize {
			continue
		}
		if bi, ok := w.bushAt[y*MapSize+x]; ok && w.bushes[bi].Berries == 0 {
			w.remember(i, Memory{Tick: w.tick, Kind: MemEmptyBush,
				Text:  fmt.Sprintf("the bush at (%d,%d) is empty", x, y),
				BushX: x, BushY: y})
		}
	}
}

// noteBerriesTaken records, for every villager still walking to a tile
// next to bush bi whose berries just ran out (gathered by villager
// gatherer), that the last berries were taken (GOAL.md: "someone taking the
// last berries of a bush it was walking to"). It also applies the
// relationship score: −10 for the walker's score of the taker (M4b).
func (w *World) noteBerriesTaken(bi, gatherer int) {
	b := &w.bushes[bi]
	for j := range w.villagers {
		v := &w.villagers[j]
		if v.Dead || len(v.path) == 0 {
			continue
		}
		dst := v.path[len(v.path)-1]
		if abs(dst[0]-b.X)+abs(dst[1]-b.Y) == 1 {
			w.remember(j, Memory{Tick: w.tick, Kind: MemBerriesTaken,
				Text:  fmt.Sprintf("the last berries at (%d,%d) were taken", b.X, b.Y),
				BushX: b.X, BushY: b.Y})
			w.adjustRelation(j, gatherer, StolenRelation)
		}
	}
}

// modelMemories is what the model gets (GOAL.md "Memory"): the 8 newest
// memories plus every memory about the villagers next to it, newest first.
func (w *World) modelMemories(i int) []Memory {
	mem := w.Memories(i) // newest first
	out := make([]Memory, 0, 8)
	seen := map[Memory]bool{}
	for k, m := range mem {
		if k < 8 {
			out = append(out, m)
			seen[m] = true
		}
	}
	adj := map[string]bool{}
	for j := range w.villagers {
		if j != i && !w.villagers[j].Dead && w.adjacent(i, j) {
			adj[w.villagers[j].Name] = true
		}
	}
	for _, m := range mem {
		if adj[m.Other] && !seen[m] {
			out = append(out, m)
			seen[m] = true
		}
	}
	return out
}

// emptyBushSkip lists the tiles of the bushes villager i found empty within
// the last EmptyBushSkipTicks ticks (GOAL.md "Memory": the stub's window),
// deduplicated, oldest first.
func (w *World) emptyBushSkip(i int) [][2]int {
	var out [][2]int
	seen := map[[2]int]bool{}
	for _, m := range w.villagers[i].memories {
		if m.Kind != MemEmptyBush || w.tick-m.Tick > EmptyBushSkipTicks {
			continue
		}
		p := [2]int{m.BushX, m.BushY}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// tileIn reports whether p is in ps.
func tileIn(ps [][2]int, p [2]int) bool {
	for _, q := range ps {
		if q == p {
			return true
		}
	}
	return false
}
