package sim

// town.go — goal-7 "a village becomes a town" (GOAL.md "Quarry pit"): the rule
// `town` switches the quarry pit and, with it, what comes after (the town
// stage, the workshop and the tools). Everything new asks townOn() first; with
// town 0 nothing changes and the state hash stays the one from before this
// goal (GOAL "Conventions").

// townOn reports whether the town rule is on (a new world's rule, 0 until M5).
func (w *World) townOn() bool { return w.Rule("town") > 0 && w.evolveOn() }

// stageLimit is how many stages a village can reach: the town entry stands
// behind the town rule, so without it the stone village is the last stage a
// village can reach (2) — Stage() shows nothing missing there and nobody moves
// on. Used wherever the code looks at the length of stages.
func (w *World) stageLimit() int {
	if w.townOn() {
		return len(stages)
	}
	return 2
}

// wantsPit reports whether the village wants a quarry pit now (GOAL "Quarry
// pit": "A village without a model builds one when the rocks it can reach are
// nearly used up"): the rule on, no pit standing or opening (an open site
// counts), and the stone the loose rocks hold below pit_at. A map without any
// rock counts as 0, so it gets a pit too.
func (w *World) wantsPit() bool {
	if !w.townOn() {
		return false
	}
	for _, b := range w.buildings {
		if b.Kind == "quarry_pit" {
			return false
		}
	}
	return w.pitStone() < w.Rule("pit_at")
}

// pitStone is the stone the loose rocks on the first storehouse's land hold —
// what a quarrier can reach (lands, speed.go: nobody walks from one land to
// another).
func (w *World) pitStone() int {
	if len(w.rockAt) == 0 {
		return 0
	}
	sh := -1
	for i, b := range w.buildings {
		if b.Kind == "storehouse" {
			sh = i
			break
		}
	}
	if sh < 0 {
		return 0
	}
	land := w.lands()
	at := land[w.buildings[sh].Y*w.size+w.buildings[sh].X]
	total := 0
	for t, n := range w.rockAt {
		if land[t] == at {
			total += n
		}
	}
	return total
}

// pit is the index of the village's finished quarry pit, ok false when there
// is none.
func (w *World) pit() (bi int, ok bool) {
	for i, b := range w.buildings {
		if b.Kind == "quarry_pit" && b.Done {
			return i, true
		}
	}
	return -1, false
}

// pitDoor is the index of the finished quarry pit whose door the tile (x,y)
// stands in front of, -1 when there is none (GOAL: "Quarriers work at it from
// its door").
func (w *World) pitDoor(x, y int) int {
	for i, b := range w.buildings {
		if b.Kind == "quarry_pit" && b.Done && b.atDoor(x, y) {
			return i
		}
	}
	return -1
}
